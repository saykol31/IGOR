package planner

import "testing"

// R-6: la revisión de la casa incluye las instantáneas de la
// Legion y un paso SMART por disco descubierto, cada uno con su
// disco nombrado.
func TestPlanRevisionCasaCrece(t *testing.T) {
	plan := PlanRevisionCasa()
	var instantaneas bool
	for _, p := range plan.Pasos {
		if p.Herramienta == "remoto.instantaneas" {
			instantaneas = true
		}
		if p.Herramienta == "discos.smart" && p.Argumentos.Texto("disco") == "" {
			t.Fatal("todo paso SMART nombra su disco")
		}
	}
	if !instantaneas {
		t.Fatal("la revisión debe mirar las instantáneas de la Legion")
	}
}
