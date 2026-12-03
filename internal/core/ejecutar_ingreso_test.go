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

// C-02: la ausencia de evidencia es NO VERIFICABLE, nunca
// un «cuadra» prestado; el «cuadra» y el «NO cuadra» solo
// salen con la comprobación delante.
func TestResolverCuenta(t *testing.T) {
	casos := []struct {
		nombre    string
		enlace    string
		listados  bool
		anterior  bool
		posterior bool
		lineas    []string
		esperado  veredictoCuenta
	}{
		{"sin enlace con la corrida", "la corrida no dejó un ingreso nuevo", true, true, true, nil, cuentaNoVerificable},
		{"inventarios no listados", "", false, false, false, nil, cuentaNoVerificable},
		{"faltan los dos inventarios", "", true, false, false, nil, cuentaNoVerificable},
		{"falta el anterior", "", true, false, true, nil, cuentaNoVerificable},
		{"falta el posterior", "", true, true, false, nil, cuentaNoVerificable},
		{"comprobación limpia", "", true, true, true, []string{"registradas: cuadra"}, cuentaCuadra},
		{"comprobación con un NO", "", true, true, true, []string{"registradas: NO cuadra"}, cuentaNoCuadra},
	}
	for _, c := range casos {
		v, motivo := resolverCuenta(c.enlace, c.listados, c.anterior, c.posterior, c.lineas)
		if v != c.esperado {
			t.Fatalf("%s: veredicto %d, se esperaba %d", c.nombre, v, c.esperado)
		}
		if c.esperado == cuentaNoVerificable && motivo == "" {
			t.Fatalf("%s: NO VERIFICABLE sin motivo", c.nombre)
		}
	}
}
