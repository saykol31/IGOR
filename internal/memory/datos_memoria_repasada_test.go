package memory

import (
	"context"
	"errors"
	"testing"
	"time"
)

// Altas 10 y 11: un paso terminal no resucita, cerrar o
// saldar lo inexistente es error, y cerrar sin verificar no
// cuenta como hecho.
func TestDiarioPasosTerminalesYGuardas(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Guardas", "", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.CerrarPasoTarea(ctx, id, 9, true); err == nil {
		t.Fatal("cerrar un paso inexistente salió bien")
	}
	if err := a.SaldarPasoTarea(ctx, id, 9); err == nil {
		t.Fatal("saldar un paso inexistente salió bien")
	}
	if err := a.IniciarPasoTarea(ctx, id, 0, "huella-0", "antes"); err != nil {
		t.Fatal(err)
	}
	if err := a.CerrarPasoTarea(ctx, id, 0, false); err == nil {
		t.Fatal("cerrar sin verificar salió bien")
	}
	pasos, err := a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if pasos[0].Estado != PasoIniciado || pasos[0].Verificado {
		t.Fatalf("el paso sin verificar debía seguir iniciado: %+v", pasos[0])
	}
	if err := a.CerrarPasoTarea(ctx, id, 0, true); err != nil {
		t.Fatal(err)
	}
	if err := a.IniciarPasoTarea(ctx, id, 0, "huella-0", "otra vez"); err == nil {
		t.Fatal("re-iniciar un paso hecho salió bien")
	}
	pasos, err = a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if pasos[0].Estado != PasoHecho || !pasos[0].Verificado || pasos[0].Previo != "antes" {
		t.Fatalf("el paso hecho resucitó o cambió: %+v", pasos[0])
	}
	if err := a.SaldarPasoTarea(ctx, id, 0); err == nil {
		t.Fatal("saldar un paso ya hecho salió bien")
	}

	if err := a.IniciarPasoTarea(ctx, id, 1, "huella-1", "antes"); err != nil {
		t.Fatal(err)
	}
	if err := a.SaldarPasoTarea(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	if err := a.IniciarPasoTarea(ctx, id, 1, "huella-1", "otra vez"); err == nil {
		t.Fatal("re-iniciar un paso saldado salió bien")
	}
}

// Alta 13: una lectura concurrente no entra en la
// transacción de escritura ni ve lo no confirmado.
func TestLecturaNoEntraEnTransaccion(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	dentro := make(chan struct{})
	soltar := make(chan struct{})
	escritura := make(chan error, 1)
	go func() {
		escritura <- a.escribir(ctx, func(db ejecutorSQL) error {
			if _, err := db.ExecContext(ctx,
				`INSERT INTO estados (clave, texto, actualizado) VALUES ('fantasma', 'sin confirmar', ?)`, ahora()); err != nil {
				return err
			}
			close(dentro)
			<-soltar
			return errors.New("revertir")
		})
	}()
	<-dentro
	lectura := make(chan string, 1)
	go func() {
		valor, _ := a.Estado(ctx, "fantasma")
		lectura <- valor
	}()
	select {
	case valor := <-lectura:
		close(soltar)
		<-escritura
		t.Fatalf("la lectura entró en la transacción y vio %q", valor)
	case <-time.After(150 * time.Millisecond):
	}
	close(soltar)
	if err := <-escritura; err == nil {
		t.Fatal("la escritura debía revertir")
	}
	select {
	case valor := <-lectura:
		if valor != "" {
			t.Fatalf("tras revertir, la lectura vio %q", valor)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("la lectura no volvió tras la transacción")
	}
}

// Alta 14: cancelar un encargo encolado lo cancela de
// verdad; no se ejecuta después a espaldas del que canceló.
func TestCancelarEscrituraEncoladaNoLaEjecuta(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	dentro := make(chan struct{})
	soltar := make(chan struct{})
	primera := make(chan error, 1)
	go func() {
		primera <- a.escribir(ctx, func(db ejecutorSQL) error {
			close(dentro)
			<-soltar
			return nil
		})
	}()
	<-dentro
	ctxCancelado, cancelar := context.WithCancel(ctx)
	segunda := make(chan error, 1)
	ejecutada := make(chan struct{}, 1)
	go func() {
		segunda <- a.escribir(ctxCancelado, func(db ejecutorSQL) error {
			ejecutada <- struct{}{}
			return nil
		})
	}()
	// Dar tiempo a que el encargo entre en la cola.
	time.Sleep(100 * time.Millisecond)
	cancelar()
	if err := <-segunda; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelar devolvió %v", err)
	}
	close(soltar)
	if err := <-primera; err != nil {
		t.Fatal(err)
	}
	// Una escritura posterior demuestra que la cola ya pasó
	// por donde estaba la cancelada.
	if err := a.Aprender(ctx, "cola", "la cola siguió", "prueba"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ejecutada:
		t.Fatal("el encargo cancelado se ejecutó después")
	default:
	}
}

// Alta 14: un pánico en un encargo no mata la escritora.
func TestPanicoEnEncargoNoMataLaCola(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		panic("encargo roto")
	})
	if err == nil {
		t.Fatal("el pánico debía volver como error")
	}
	if err := a.Aprender(ctx, "cola", "tras el pánico", "prueba"); err != nil {
		t.Fatalf("la cola murió con el pánico: %v", err)
	}
	var n int
	if err := a.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM facts WHERE topic = 'cola'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("hechos tras el pánico = %d, quiero 1", n)
	}
}
