package core

import (
	"context"
	"errors"
	"testing"

	"igor/internal/tools/remote"
)

// Con una corrida ya en marcha, la segunda orden se rechaza
// sin tocar el brazo: dos corridas pisarían la biblioteca.
func TestEjecutarIngresoRechazaLaSegunda(t *testing.T) {
	c := &Coordinador{brazo: &remote.Brazo{}, corridaFotos: true}
	err := c.EjecutarIngreso(context.Background())
	if !errors.Is(err, ErrCorridaEnCurso) {
		t.Fatalf("err = %v, quiero ErrCorridaEnCurso", err)
	}
}

// Sin brazo no hay orden posible.
func TestEjecutarIngresoSinBrazo(t *testing.T) {
	c := &Coordinador{}
	if err := c.EjecutarIngreso(context.Background()); err == nil {
		t.Fatal("sin brazo debía fallar")
	}
}

// C-03: sin corrida en curso no hay nada que cancelar.
func TestCancelarIngresoSinCorrida(t *testing.T) {
	c := &Coordinador{}
	if c.CancelarIngreso() {
		t.Fatal("sin corrida, cancelar debe decir que no")
	}
}
