package planner

import "testing"

// El plan de servicios es cerrado y de un solo paso: la
// herramienta que lee los servicios de la Legion por el brazo.
func TestPlanServiciosUnPaso(t *testing.T) {
	plan := PlanServicios()
	if len(plan.Pasos) != 1 {
		t.Fatalf("un solo paso: %d", len(plan.Pasos))
	}
	if plan.Pasos[0].Herramienta != "remoto.servicios" {
		t.Fatalf("el paso es remoto.servicios: %s", plan.Pasos[0].Herramienta)
	}
}
