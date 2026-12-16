package core

import (
	"context"
	"errors"
	"strings"
	"testing"

	"igor/internal/contrato"
)

// Rebanada 4 medias (2026-12-15): cero inventado. «No sé»
// antes que cero, silencio o afirmación sin dato.

func TestIngresoSondaCorriendoFallaNoLanza(t *testing.T) {
	brazo := &brazoMentira{errPor: map[string]error{"RecolectorCorriendo": errors.New("ssh caído")}}
	c, _ := coordinadorConMentira(t, brazo)
	err := c.EjecutarIngreso(context.Background())
	if err == nil || !strings.Contains(err.Error(), "ssh caído") {
		t.Fatalf("err = %v, quiero el de la sonda", err)
	}
	if brazo.llamo("LanzarIngreso") {
		t.Fatal("lanzó sin saber si la mano ya corría")
	}
	if c.corridaFotos {
		t.Fatal("corrida marcada tras rechazo")
	}
}

func TestPresentarCicloSinIngresoAvisa(t *testing.T) {
	brazo := &brazoMentira{errPor: map[string]error{"ListarIngresos": errors.New("ssh caído")}}
	c, avisador := coordinadorConMentira(t, brazo)
	c.presentarCiclo(context.Background(), "", true)
	avisador.mu.Lock()
	defer avisador.mu.Unlock()
	if len(avisador.alertas) == 0 {
		t.Fatal("presentar sin ingreso calló: silencio inventado")
	}
}

func TestTunelCaidoNoAfirmaProton(t *testing.T) {
	brazo := &brazoMentira{servicios: []contrato.Servicio{
		{Nombre: "qbittorrent", Estado: "caido", Detalle: "gluetun caído: sin túnel no hay descargas"},
	}}
	c, _ := coordinadorConMentira(t, brazo)
	r := c.respuestaDeTunel(context.Background())
	if strings.Contains(r, "sale por el túnel Proton") {
		t.Fatalf("afirmó salida con gluetun caído: %q", r)
	}
	if !strings.Contains(r, "gluetun caído") {
		t.Fatalf("debe decir el detalle medido: %q", r)
	}
}

func TestEstadoIlegibleNoCaeAlCerebro(t *testing.T) {
	c, _ := coordinadorConMentira(t, &brazoMentira{})
	_ = c.memoria.Cerrar()
	r, err := c.responder(context.Background(), Peticion{Quien: QuienEsequiel}, 0, "¿cuántas fotos hay?")
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !strings.Contains(r, "No pude leer el parte vigente de fotos") {
		t.Fatalf("respuesta = %q, quiero el hueco dicho", r)
	}
}
