package jobs

import (
	"context"
	"testing"

	"igor/internal/memory"
	"igor/internal/planner"
)

// Medias repasada: confirmar la duda del objetivo no cierra
// como verificada una tarea cuyo plan aún tiene pasos sin
// correr: vuelve a pendiente y continúa.
func TestResolverNoCierraPlanSinTerminar(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "A medias", Objetivo: "dos pasos", Pasos: []planner.Paso{
			{Herramienta: "prueba.leer"},
			{Herramienta: "prueba.leer"},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id,
		memory.TareaPendiente, memory.TareaNoVerificable, "duda del objetivo"); err != nil {
		t.Fatal(err)
	}
	if err := cola.Resolver(ctx, id, true); err != nil {
		t.Fatalf("resolver: %v", err)
	}
	tr, err := almacen.ObtenerTarea(ctx, id)
	if err != nil || tr.Estado != memory.TareaPendiente {
		t.Fatalf("con pasos sin correr debió volver a pendiente: %+v, %v", tr, err)
	}
}
