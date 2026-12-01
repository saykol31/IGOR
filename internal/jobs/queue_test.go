package jobs

import (
	"context"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
)

func colaDePrueba(t *testing.T) (*Cola, *memory.Almacen) {
	t.Helper()
	a, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir memoria: %v", err)
	}
	t.Cleanup(func() { a.Cerrar() })
	return NuevaCola(a), a
}

// R-5: un trabajo encolado en un proceso se reclama en otro con
// su plan y su diario; la aprobación no sobrevive al proceso.
func TestRecuperarTrabajoDeOtroProceso(t *testing.T) {
	ctx := context.Background()
	cola1, a := colaDePrueba(t)
	plan := planner.TareaPlan{Titulo: "Revisión", Objetivo: "mirar la casa", Pasos: []planner.Paso{{Herramienta: "sistema.salud"}}}
	id, err := cola1.EncolarTrabajo(ctx, Trabajo{
		Plan:     plan,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.RegistrarPasoTarea(ctx, id, 1); err != nil {
		t.Fatal(err)
	}
	// Segundo proceso: cola nueva, mapa vacío, la misma memoria.
	cola2 := NuevaCola(a)
	trabajo, ok, err := cola2.Reclamar(ctx)
	if err != nil || !ok {
		t.Fatalf("reclamar lo recuperado: %v %v", ok, err)
	}
	if trabajo.Plan.Titulo != "Revisión" || len(trabajo.Plan.Pasos) != 1 {
		t.Fatalf("el plan no viajó: %+v", trabajo.Plan)
	}
	if trabajo.PasosHechos != 1 {
		t.Fatalf("el diario no viajó: %d", trabajo.PasosHechos)
	}
	if trabajo.Peticion.ConAprobacion {
		t.Fatal("la aprobación no sobrevive al proceso")
	}
	if trabajo.Peticion.Quien != contrato.QuienEsequiel {
		t.Fatalf("quién pidió sí viaja: %+v", trabajo.Peticion)
	}
}

// R-5: la tarea vieja sin plan persistido sigue yendo a
// en_espera, a fallo de Esequiel (la barrida se conserva).
func TestHuerfanaSinPlanAEspera(t *testing.T) {
	ctx := context.Background()
	cola, a := colaDePrueba(t)
	if _, err := a.CrearTarea(ctx, "Vieja sin plan", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cola.Reclamar(ctx); err != nil || ok {
		t.Fatalf("la huérfana no se reclama: %v %v", ok, err)
	}
	enEspera, err := cola.PorEstado(ctx, memory.TareaEnEspera)
	if err != nil || len(enEspera) != 1 {
		t.Fatalf("la huérfana debe quedar en espera: %v %+v", err, enEspera)
	}
}
