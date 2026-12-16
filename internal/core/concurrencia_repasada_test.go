package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"sync"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/monitor"
)

// La época es de la respuesta que la produjo, no una global que
// cualquier camino mueve: una respuesta medular no deja de
// anotarse porque el arrendamiento de un cerebro anterior caducó.
func TestEpocaGlobalNoBloqueaRespuestaMedular(t *testing.T) {
	brazo := &brazoMentira{}
	c, _ := coordinadorConMentira(t, brazo)
	arrend := NuevoArrendamiento()
	epoca, ok := arrend.Reclamar("legion", time.Minute)
	if !ok {
		t.Fatal("reclamar arrendamiento")
	}
	c.arrend = arrend
	c.epoca.Store(epoca)
	c.memoria.FijarEpocaMinima(epoca)
	arrend.Liberar("legion", epoca) // caducó/relevado: época global muerta

	resp, err := c.Atender(context.Background(), Peticion{Canal: "api", Quien: QuienEsequiel}, "¿cuántas fotos hay?")
	if err != nil {
		t.Fatal(err)
	}
	conv := c.conversaciones["api|"+QuienEsequiel]
	msgs, err := c.memoria.UltimosMensajes(context.Background(), conv, 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range msgs {
		if m.Papel == "igor" && m.Contenido == resp {
			return
		}
	}
	t.Fatalf("la respuesta medular no se anotó por la época global caducada: %+v", msgs)
}

type brazoGancho struct {
	*brazoMentira
	alComprobar func()
	alLanzar    func() error
	unaVez      sync.Once
}

func (b *brazoGancho) RecolectorCorriendo(ctx context.Context, ingresar bool) (bool, error) {
	if b.alComprobar != nil {
		b.unaVez.Do(b.alComprobar)
	}
	return b.brazoMentira.RecolectorCorriendo(ctx, ingresar)
}

func (b *brazoGancho) LanzarIngreso(ctx context.Context) error {
	if b.alLanzar != nil {
		if err := b.alLanzar(); err != nil {
			_ = b.anotar("LanzarIngreso")
			return err
		}
	}
	return b.brazoMentira.LanzarIngreso(ctx)
}

// Cancelar antes de lanzar impide lanzar: ni con el contexto de
// la orden ya cancelado, ni cancelando la corrida mientras se
// comprueba si la mano ya corre.
func TestCancelarAntesDeLanzarNoLanza(t *testing.T) {
	brazo := &brazoMentira{}
	c, _ := coordinadorConMentira(t, brazo)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if err := c.EjecutarIngreso(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, quiero context.Canceled", err)
	}
	if brazo.llamo("LanzarIngreso") {
		t.Fatal("lanzó con la orden ya cancelada")
	}

	brazo2 := &brazoMentira{}
	gancho := &brazoGancho{brazoMentira: brazo2}
	c2, _ := coordinadorConMentira(t, brazo2)
	c2.brazo = gancho
	gancho.alComprobar = func() { c2.CancelarIngreso() }
	if err := c2.EjecutarIngreso(context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, quiero context.Canceled tras cancelar la corrida", err)
	}
	if brazo2.llamo("LanzarIngreso") {
		t.Fatal("lanzó pese a cancelar la corrida antes del lanzamiento")
	}
	if c2.corridaFotos {
		t.Fatal("la corrida cancelada quedó marcada")
	}
}

// Cerrar espera la corrida de ingreso: la cancela y no cierra la
// memoria con el ciclo aún vivo; también espera si el cierre
// llega mientras la mano se está lanzando.
func TestCerrarEsperaLaCorridaDeIngreso(t *testing.T) {
	brazo := &brazoMentira{recolector: []bool{false, true, true, true}}
	c, _ := coordinadorConMentira(t, brazo)
	if err := c.EjecutarIngreso(context.Background()); err != nil {
		t.Fatal(err)
	}
	// Dar tiempo a que el ciclo entre en la vigilia.
	deadline := time.Now().Add(2 * time.Second)
	for !brazo.llamo("RecolectorCorriendo") && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)
	ig := &Igor{Log: BitacoraEnMemoria(io.Discard), Memoria: c.memoria, Coordinador: c, cancelar: func() {}}
	ig.Cerrar()
	if c.corridaFotos {
		t.Fatal("Cerrar volvió con la corrida de ingreso aún viva")
	}
}

func TestCerrarEsperaElLanzamientoEnCurso(t *testing.T) {
	brazo := &brazoMentira{recolector: []bool{false, true, true}}
	gancho := &brazoGancho{brazoMentira: brazo}
	c, _ := coordinadorConMentira(t, brazo)
	c.brazo = gancho
	entro := make(chan struct{})
	soltar := make(chan struct{})
	gancho.alLanzar = func() error {
		close(entro)
		<-soltar
		return nil
	}
	orden := make(chan error, 1)
	go func() { orden <- c.EjecutarIngreso(context.Background()) }()
	<-entro
	ig := &Igor{Log: BitacoraEnMemoria(io.Discard), Memoria: c.memoria, Coordinador: c, cancelar: func() {}}
	cerrado := make(chan struct{})
	go func() { ig.Cerrar(); close(cerrado) }()
	select {
	case <-cerrado:
		t.Fatal("Cerrar volvió mientras el lanzamiento seguía en curso")
	case <-time.After(150 * time.Millisecond):
	}
	close(soltar)
	if err := <-orden; err != nil {
		t.Fatal(err)
	}
	select {
	case <-cerrado:
	case <-time.After(3 * time.Second):
		t.Fatal("Cerrar no volvió tras soltar el lanzamiento")
	}
	if c.corridaFotos {
		t.Fatal("la corrida quedó viva tras Cerrar")
	}
}

// FijarAvisador contra ProcesarCensos: la lectura del avisador
// en los censos va bajo la misma llave que lo fija.
func TestFijarAvisadorContraProcesarCensos(t *testing.T) {
	brazo := &brazoMentira{censoPor: map[string]contrato.CensoRed{}}
	for i := 0; i < 120; i++ {
		nombre := fmt.Sprintf("censo-%03d.json", i)
		brazo.censos = append(brazo.censos, nombre)
		brazo.censoPor[nombre] = contrato.CensoRed{Fecha: "2026-12-15", Red: "casa", Total: 1}
	}
	c, avisador := coordinadorConMentira(t, brazo)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 300; i++ {
			c.FijarAvisador(avisador)
			c.FijarAvisador(nil)
		}
	}()
	if _, err := c.ProcesarCensos(context.Background()); err != nil {
		t.Fatal(err)
	}
	wg.Wait()
	var _ monitor.Avisador = avisador
}
