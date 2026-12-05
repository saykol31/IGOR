package planner

import (
	"context"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
	"igor/internal/tools"
)

// registroTrampa: la verificación de una unidad de systemd
// que rinde su estado como dato — «inactive» de verdad,
// con el texto que lo contiene como letras.
func registroTrampa() *tools.Registro {
	r := tools.NuevoRegistro()
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.escribir",
		PermisoH: tools.PermisoEscritura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "escrito"}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.unidad",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{
				Texto: "Unidad prueba: inactive",
				Datos: map[string]any{"unidad": "prueba", "estado": "inactive"},
			}, nil
		},
	})
	return r
}

func pasoUnidad(espera string) TareaPlan {
	return TareaPlan{Titulo: "arrancar la unidad", Pasos: []Paso{
		{Herramienta: "prueba.unidad"},
		{
			Herramienta:     "prueba.escribir",
			VerificarCon:    "prueba.unidad",
			VerificarEspera: espera,
		},
	}}
}

// P0: la trampa de la tercera pasada — esperar «active» ante
// un estado «inactive» NO verifica el paso, aunque la salida
// contenga la palabra como subcadena.
func TestVerificacionNoCaeEnLaTrampaDelContiene(t *testing.T) {
	ej := NuevoEjecutor(registroTrampa(), security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	inf := ej.Ejecutar(context.Background(), pet, pasoUnidad("active"))
	if inf.Completo {
		t.Fatal("el plan se dio por completo con la unidad inactive: la trampa del contiene sigue viva")
	}
	if inf.Pasos[1].Verificado {
		t.Error("el paso quedó verificado contra un estado que no era el esperado")
	}
}

// P0: el mismo paso, esperando el valor que la verificación
// de verdad rinde, sí se verifica: la comparación por valor
// no rompe el camino bueno.
func TestVerificacionPorValorConfirma(t *testing.T) {
	ej := NuevoEjecutor(registroTrampa(), security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
	inf := ej.Ejecutar(context.Background(), pet, pasoUnidad("inactive"))
	if !inf.Completo || !inf.Pasos[1].Verificado {
		t.Fatalf("esperando el valor rendido, el paso no se verificó: %+v", inf)
	}
}
