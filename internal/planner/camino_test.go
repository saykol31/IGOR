package planner

import (
	"context"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
	"igor/internal/tools"
)

// registroConEsquema: una herramienta que escribe y una que
// lee, ambas con un argumento de texto obligatorio.
func registroConEsquema() *tools.Registro {
	r := tools.NuevoRegistro()
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:     "prueba.escribir",
		PermisoH:    tools.PermisoEscritura,
		ArgumentosH: []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:     "prueba.leer",
		PermisoH:    tools.PermisoLectura,
		ArgumentosH: []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "el archivo existe"}, nil
		},
	})
	return r
}

func peticionAprobada() contrato.Peticion {
	return contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
}

// P1: la validación de esquemas se impone en el camino real
// del ejecutor, no solo cuando alguien llama al registro en
// directo: un paso sin su argumento obligatorio falla
// nombrándolo, antes de tocar la herramienta.
func TestEjecutorValidaArgumentosDelPaso(t *testing.T) {
	ej := NuevoEjecutor(registroConEsquema(), security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	plan := TareaPlan{Titulo: "sin ruta", Pasos: []Paso{{
		Herramienta:     "prueba.escribir",
		Argumentos:      tools.Argumentos{},
		VerificarCon:    "prueba.leer",
		VerificarArgs:   tools.Argumentos{"ruta": "/tmp/x"},
		VerificarEspera: "el archivo existe",
	}}}
	inf := ej.Ejecutar(context.Background(), peticionAprobada(), plan)
	if inf.Completo {
		t.Fatal("el plan sin el argumento obligatorio se dio por completo")
	}
	// Desde O la validación se impone en la evaluación
	// previa: el plan se detiene antes de correr ningún
	// paso, y el motivo nombra el argumento que falta.
	if len(inf.Pasos) != 0 {
		t.Fatalf("ningún paso debía correr: %d corrieron", len(inf.Pasos))
	}
	if !strings.Contains(inf.Motivo, "ruta") {
		t.Errorf("el motivo no nombra el argumento que falta: %s", inf.Motivo)
	}
}

// P1: la misma imposición alcanza a la verificación — unos
// verificar_args mal formados no llegan a la herramienta
// verificadora: la comprobación queda incierta.
func TestEjecutorValidaArgumentosDeLaVerificacion(t *testing.T) {
	ej := NuevoEjecutor(registroConEsquema(), security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	plan := TareaPlan{Titulo: "verificación sin ruta", Pasos: []Paso{{
		Herramienta:     "prueba.escribir",
		Argumentos:      tools.Argumentos{"ruta": "/tmp/x"},
		VerificarCon:    "prueba.leer",
		VerificarArgs:   tools.Argumentos{},
		VerificarEspera: "el archivo existe",
	}}}
	inf := ej.Ejecutar(context.Background(), peticionAprobada(), plan)
	if inf.Completo {
		t.Fatal("el plan con la verificación mal formada se dio por completo")
	}
	if inf.Detencion != DetencionVerificacion {
		t.Errorf("la detención no es de verificación: %q (%s)", inf.Detencion, inf.Motivo)
	}
}
