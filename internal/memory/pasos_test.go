package memory

import (
	"context"
	"testing"
)

// S-05: el diario por paso guarda inicio, huella y cierre; el
// contador de la tarea se deriva de los cierres.
func TestDiarioPorPaso(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Tarea con diario", "", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.IniciarPasoTarea(ctx, id, 0, "huella-0", "el mundo antes"); err != nil {
		t.Fatal(err)
	}
	pasos, err := a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := pasos[0]
	if !ok || p.Estado != PasoIniciado || p.Huella != "huella-0" || p.Verificado {
		t.Fatalf("el paso debía constar iniciado con su huella: %+v", pasos)
	}
	if p.Previo != "el mundo antes" {
		t.Fatalf("el diario debía guardar el estado inicial (P): %q", p.Previo)
	}
	if err := a.CerrarPasoTarea(ctx, id, 0, true); err != nil {
		t.Fatal(err)
	}
	pasos, err = a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	p = pasos[0]
	if p.Estado != PasoHecho || !p.Verificado {
		t.Fatalf("el paso debía constar hecho y verificado: %+v", p)
	}
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.PasosHechos != 1 {
		t.Fatalf("el contador se deriva de los cierres: %d", tarea.PasosHechos)
	}
}
