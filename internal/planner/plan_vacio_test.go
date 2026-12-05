package planner

import (
	"testing"

	"igor/internal/brain"
	"igor/internal/tools"
)

// B04-1: interpretarPlan rechaza el plan sin pasos y sin
// declaración de cumplimiento; con «final», el vacío es un
// cierre declarado y pasa.
func TestInterpretarPlanVacio(t *testing.T) {
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
	})
	p := NuevoPlanificador(nil, registro, brain.Presupuesto{}, "")
	if _, err := p.interpretarPlan(`{"titulo": "nada", "pasos": []}`, "mirar"); err == nil {
		t.Fatal("el plan vacío sin declaración debió ser rechazado")
	}
	plan, err := p.interpretarPlan(`{"titulo": "cierre", "final": "todo mirado", "pasos": []}`, "mirar")
	if err != nil {
		t.Fatalf("el vacío con declaración debió pasar: %v", err)
	}
	if plan.Final != "todo mirado" {
		t.Errorf("la declaración no llegó: %q", plan.Final)
	}
}
