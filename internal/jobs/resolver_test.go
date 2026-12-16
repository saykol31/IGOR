package jobs

import (
	"context"
	"errors"
	"testing"

	"igor/internal/memory"
	"igor/internal/planner"
)

// Z: la palabra de Esequiel salda el paso en duda y la
// tarea continúa sin repetirlo; sin su confirmación, la
// tarea se queda aparcada; y resolver lo que no está en
// duda falla con su error.
func TestResolverSaldaYContinua(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "Dudosa", Objetivo: "hacer algo dudoso"},
	})
	if err != nil {
		t.Fatal(err)
	}
	// El paso 0 quedó iniciado y la tarea, no verificable.
	if err := almacen.IniciarPasoTarea(ctx, id, 0, "huella-0", ""); err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id,
		memory.TareaPendiente, memory.TareaNoVerificable, "no se pudo demostrar"); err != nil {
		t.Fatal(err)
	}
	if err := cola.Resolver(ctx, id, true); err != nil {
		t.Fatalf("resolver confirmando: %v", err)
	}
	pasos, err := almacen.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	// Saldado por su palabra, no verificado (bajas familia 9).
	if pasos[0].Estado != memory.PasoSaldado || pasos[0].Verificado {
		t.Fatalf("el paso debía constar saldado y no verificado: %+v", pasos[0])
	}
	tr, err := almacen.ObtenerTarea(ctx, id)
	if err != nil || tr.Estado != memory.TareaPendiente {
		t.Fatalf("la tarea debía volver a pendiente: %+v, %v", tr, err)
	}
	// Y ya no se puede resolver otra vez: ya no está en duda.
	if err := cola.Resolver(ctx, id, true); !errors.Is(err, ErrTareaNoDudosa) {
		t.Fatalf("resolver una tarea ya resuelta: %v", err)
	}
}

func TestResolverSinConfirmarAparca(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "Dudosa 2", Objetivo: "otra duda"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id,
		memory.TareaPendiente, memory.TareaNoVerificable, "sin demostrar"); err != nil {
		t.Fatal(err)
	}
	if err := cola.Resolver(ctx, id, false); err != nil {
		t.Fatalf("resolver sin confirmar: %v", err)
	}
	tr, err := almacen.ObtenerTarea(ctx, id)
	if err != nil || tr.Estado != memory.TareaNoVerificable {
		t.Fatalf("sin confirmación la tarea se queda aparcada: %+v, %v", tr, err)
	}
	if err := cola.Resolver(ctx, 9999, true); !errors.Is(err, ErrTareaNoExiste) {
		t.Fatalf("resolver lo que no existe: %v", err)
	}
}

// Z sin paso en duda: la duda era el objetivo entero, y
// la palabra de Esequiel lo cierra como verificado.
func TestResolverObjetivoEntero(t *testing.T) {
	cola, almacen := colaDePrueba(t)
	ctx := context.Background()
	id, err := cola.EncolarTrabajo(ctx, Trabajo{
		Plan: planner.TareaPlan{Titulo: "Objetivo dudoso", Objetivo: "demostrar algo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := almacen.CambiarEstadoTarea(ctx, id,
		memory.TareaPendiente, memory.TareaNoVerificable, "el objetivo no se demostró"); err != nil {
		t.Fatal(err)
	}
	if err := cola.Resolver(ctx, id, true); err != nil {
		t.Fatalf("resolver el objetivo: %v", err)
	}
	tr, err := almacen.ObtenerTarea(ctx, id)
	if err != nil || tr.Estado != memory.TareaVerificada {
		t.Fatalf("la tarea debía cerrarse verificada por su palabra: %+v, %v", tr, err)
	}
}
