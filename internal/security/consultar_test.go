package security

import (
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// O: Consultar mira la aprobación destructiva sin
// consumirla; Autorizar la gasta una sola vez. Sin esta
// distinción, la evaluación previa de un plan quemaría la
// aprobación que la ejecución necesita.
func TestConsultarNoConsume(t *testing.T) {
	ap := NuevasAprobaciones()
	p := NuevaPuerta(PoliticaDeLaCasa(), ap)
	h := herramientaDePrueba(tools.PermisoDestructivo)
	ap.Conceder(h.Nombre(), "", "prueba de consulta")
	pet := contrato.Peticion{Quien: contrato.QuienEsequiel}
	for i := 0; i < 2; i++ {
		if v := p.Consultar(pet, h, ""); !v.Permitido {
			t.Fatalf("la consulta %d debía permitir: %s", i+1, v.Motivo)
		}
	}
	if v := p.Autorizar(pet, h, ""); !v.Permitido {
		t.Fatalf("tras consultar, autorizar debía permitir: %s", v.Motivo)
	}
	if v := p.Autorizar(pet, h, ""); v.Permitido {
		t.Fatal("la aprobación era de un solo uso: la segunda autorización no debía pasar")
	}
	if v := p.Consultar(pet, h, ""); v.Permitido {
		t.Fatal("consumida la aprobación, la consulta tampoco debía permitir")
	}
}
