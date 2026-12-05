package planner

import (
	"context"
	"testing"

	"igor/internal/contrato"
	"igor/internal/security"
)

// La detención del plan se clasifica para los acuses de estado:
// la puerta frenando por falta de permiso es «puerta»; una
// verificación incierta (sin comprobación declarada) es
// «verificacion»; una verificación que desmiente el efecto es
// un fallo sin clase.
func TestDetencionClasificada(t *testing.T) {
	registro, ap := bancoFrente1("el archivo existe")
	ej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)

	puerta := ej.Ejecutar(context.Background(), contrato.Peticion{Quien: contrato.QuienEsequiel},
		TareaPlan{Titulo: "puerta", Pasos: []Paso{{Herramienta: "prueba.escribir",
			VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}}})
	if puerta.Completo || puerta.Detencion != DetencionPuerta {
		t.Fatalf("sin aprobación, la detención debe ser de puerta: %+v", puerta)
	}

	incierta := ej.Ejecutar(context.Background(), petAprobada,
		TareaPlan{Titulo: "incierta", Pasos: []Paso{{Herramienta: "prueba.escribir"}}})
	if incierta.Completo || incierta.Detencion != DetencionVerificacion {
		t.Fatalf("escribir sin verificación declarada debe ser no verificable: %+v", incierta)
	}

	ausente := ej.Ejecutar(context.Background(), petAprobada,
		TareaPlan{Titulo: "ausente", Pasos: []Paso{{Herramienta: "prueba.leer"},
			{Herramienta: "prueba.escribir",
				VerificarCon: "prueba.leer", VerificarEspera: "el archivo NO existe"}}})
	if ausente.Completo || ausente.Detencion != "" {
		t.Fatalf("una verificación que desmiente el efecto es un fallo sin clase: %+v", ausente)
	}
}
