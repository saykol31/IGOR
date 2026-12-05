package jobs

import (
	"context"
	"errors"
	"testing"

	"igor/internal/memory"
	"igor/internal/planner"
)

// N: una tarea en espera vuelve a la cola cuando Esequiel
// la reanuda, y el trabajador la reclama como cualquier
// pendiente. Sin reanudación, la aprobación concedida
// después no movía nada.
func TestReanudarDevuelveLaTareaALaCola(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "En espera", Objetivo: "esperar el fallo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id,
		memory.TareaPendiente, memory.TareaEnEspera, "parada en la puerta"); err != nil {
		t.Fatal(err)
	}
	if err := cola.Reanudar(ctx, id); err != nil {
		t.Fatalf("reanudar: %v", err)
	}
	tr, ok, err := cola.Reclamar(ctx)
	if err != nil || !ok {
		t.Fatalf("la tarea reanudada debía reclamarse: ok=%v err=%v", ok, err)
	}
	if tr.Plan.Titulo != "En espera" {
		t.Fatalf("se reclamó otra tarea: %q", tr.Plan.Titulo)
	}
}

// N: reanudar lo que no espera, o lo que no existe, falla
// con su error con nombre.
func TestReanudarRechaza(t *testing.T) {
	cola, _ := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "Pendiente", Objetivo: "no espera"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := cola.Reanudar(ctx, id); !errors.Is(err, ErrTareaNoEnEspera) {
		t.Fatalf("una pendiente no se reanuda: %v", err)
	}
	if err := cola.Reanudar(ctx, 99999); !errors.Is(err, ErrTareaNoExiste) {
		t.Fatalf("una tarea que no existe: %v", err)
	}
}
