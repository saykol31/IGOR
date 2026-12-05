package planner

import "testing"

// L: la revisión de la casa no lee el Docker de la máquina
// donde Igor corre (la MSI): los contenedores de la casa
// son los de la Legion, y llegan dentro de
// remoto.servicios. El informe no confunde una casa con
// la otra.
func TestPlanRevisionCasaSinDockerLocal(t *testing.T) {
	plan := PlanRevisionCasa()
	var servicios bool
	for _, p := range plan.Pasos {
		if p.Herramienta == "servicios.docker" {
			t.Fatal("la revisión no debe leer el docker local")
		}
		if p.Herramienta == "remoto.servicios" {
			servicios = true
		}
	}
	if !servicios {
		t.Fatal("los servicios de la Legion deben seguir en la revisión")
	}
}
