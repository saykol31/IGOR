package jobs

import (
	"context"
	"testing"

	"igor/internal/memory"
	"igor/internal/planner"
)

// avisadorFalso graba la secuencia de estados anunciados.
type avisadorFalso struct {
	avisos []string
}

func (a *avisadorFalso) AvisarTrabajo(id int64, titulo, estado string) {
	a.avisos = append(a.avisos, estado+":"+titulo)
}

// Los acuses de estado acompañan la vida entera de la tarea, en
// orden: aceptado y en cola al nacer, ejecutando al reclamar, y
// al cerrar, verificando con su desenlace (cumplido, fallido,
// no verificable o esperando autorización).
func TestAvisosDeEstadoAcompanLaVida(t *testing.T) {
	ctx := context.Background()
	cola, _ := colaDePrueba(t)
	falso := &avisadorFalso{}
	cola.FijarAvisador(falso)
	plan := planner.TareaPlan{Titulo: "Revisión", Objetivo: "mirar", Pasos: []planner.Paso{{Herramienta: "sistema.salud"}}}

	id, err := cola.EncolarTrabajo(ctx, Trabajo{Plan: plan})
	if err != nil {
		t.Fatalf("encolar: %v", err)
	}
	if _, ok, err := cola.Reclamar(ctx); err != nil || !ok {
		t.Fatalf("reclamar: ok = %v, err = %v", ok, err)
	}
	if _, err := cola.MarcarCompleta(ctx, id, "hecho"); err != nil {
		t.Fatalf("marcar completa: %v", err)
	}
	esperados := []string{
		"aceptado:Revisión", "en-cola:Revisión", "ejecutando:Revisión",
		"verificando:Revisión", "cumplido:Revisión",
	}
	if len(falso.avisos) != len(esperados) {
		t.Fatalf("avisos = %v; quiero %v", falso.avisos, esperados)
	}
	for i, e := range esperados {
		if falso.avisos[i] != e {
			t.Fatalf("aviso %d = %q; quiero %q (todos: %v)", i, falso.avisos[i], e, falso.avisos)
		}
	}

	// Los otros desenlaces, cada uno con su tarea.
	desenlaces := []struct {
		marcar func(id int64) (bool, error)
		estado string
	}{
		{func(id int64) (bool, error) { return cola.MarcarFallida(ctx, id, "motivo") }, EstadoFallido},
		{func(id int64) (bool, error) { return cola.MarcarEnEspera(ctx, id, "motivo") }, EstadoEsperandoAutorizacion},
		{func(id int64) (bool, error) { return cola.MarcarNoVerificable(ctx, id, "motivo") }, EstadoNoVerificable},
	}
	for _, d := range desenlaces {
		falso.avisos = nil
		id, err := cola.EncolarTrabajo(ctx, Trabajo{Plan: plan})
		if err != nil {
			t.Fatalf("encolar: %v", err)
		}
		if _, ok, err := cola.Reclamar(ctx); err != nil || !ok {
			t.Fatalf("reclamar: ok = %v, err = %v", ok, err)
		}
		falso.avisos = nil
		ok, err := d.marcar(id)
		if err != nil || !ok {
			t.Fatalf("marcar %s: ok = %v, err = %v", d.estado, ok, err)
		}
		ultimo := falso.avisos[len(falso.avisos)-1]
		if ultimo != d.estado+":Revisión" {
			t.Fatalf("el último aviso = %q; quiero el estado %q (todos: %v)", ultimo, d.estado, falso.avisos)
		}
	}

	// El estado nuevo quedó en la memoria con su nombre.
	noVerificables, err := cola.PorEstado(ctx, memory.TareaNoVerificable)
	if err != nil || len(noVerificables) != 1 {
		t.Fatalf("tareas no verificables = %d, err = %v; quiero 1", len(noVerificables), err)
	}
	enEspera, err := cola.PorEstado(ctx, memory.TareaEnEspera)
	if err != nil || len(enEspera) != 1 {
		t.Fatalf("tareas en espera = %d, err = %v; quiero 1", len(enEspera), err)
	}
}
