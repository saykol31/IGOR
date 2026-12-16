package planner

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools"
)

// Bajas familia 5: si RegistrarOperacion falla, el error no se
// traga. Un paso que corrió pero no quedó registrado no cierra
// el plan como completo: ejecutar no es éxito sin constancia.
func TestRegistrarOperacionFallidoNoCierraCompleto(t *testing.T) {
	memoria, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir memoria: %v", err)
	}
	if err := memoria.Cerrar(); err != nil {
		t.Fatalf("cerrar memoria: %v", err)
	}

	llamadas := 0
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			llamadas++
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), memoria, nil)
	inf := ej.Ejecutar(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema},
		TareaPlan{Titulo: "Leer", Pasos: []Paso{{Herramienta: "prueba.leer"}}})
	if llamadas != 1 {
		t.Fatalf("la herramienta debió correr una vez: %d", llamadas)
	}
	if inf.Completo {
		t.Fatalf("sin registro de la operación el plan no puede cerrar completo: %+v", inf)
	}
	if !strings.Contains(inf.Motivo, "no se pudo registrar") {
		t.Fatalf("el motivo debe nombrar el registro fallido: %q", inf.Motivo)
	}
}

// Bajas familia 5: en el camino de fallo tampoco se traga: el
// motivo conserva el fallo de la herramienta Y el del registro.
func TestRegistrarOperacionFallidoSeSumaAlFallo(t *testing.T) {
	memoria, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir memoria: %v", err)
	}
	if err := memoria.Cerrar(); err != nil {
		t.Fatalf("cerrar memoria: %v", err)
	}

	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{}, errors.New("sensor caído")
		},
	})
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), memoria, nil)
	inf := ej.Ejecutar(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema},
		TareaPlan{Titulo: "Leer", Pasos: []Paso{{Herramienta: "prueba.leer"}}})
	if inf.Completo {
		t.Fatalf("con la herramienta caída el plan no completa: %+v", inf)
	}
	if !strings.Contains(inf.Motivo, "sensor caído") {
		t.Fatalf("el motivo debe conservar el fallo de la herramienta: %q", inf.Motivo)
	}
	if !strings.Contains(inf.Motivo, "no se pudo registrar") {
		t.Fatalf("el motivo debe nombrar también el registro fallido: %q", inf.Motivo)
	}
}
