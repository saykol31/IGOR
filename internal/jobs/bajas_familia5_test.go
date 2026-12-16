package jobs

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/memory"
)

// Bajas familia 5: si mover la huérfana a en_espera falla, el
// error sale por Reclamar y NO se anuncia esperando autorización:
// anunciar un estado que no aterrizó es mentir el estado.
func TestHuerfanaQueNoLlegaAEsperaDevuelveErrorSinAvisar(t *testing.T) {
	ctx := context.Background()
	ruta := filepath.Join(t.TempDir(), "igor-test.db")
	a, err := memory.Abrir(ruta)
	if err != nil {
		t.Fatalf("abrir memoria: %v", err)
	}
	defer a.Cerrar()
	cola := NuevaCola(a)
	falso := &avisadorFalso{}
	cola.FijarAvisador(falso)

	id, err := a.CrearTarea(ctx, "Vieja sin plan", "")
	if err != nil {
		t.Fatal(err)
	}
	// Romper solo la llegada a en_espera: reclamar (pendiente ->
	// reclamada) sigue funcionando, el paso a en_espera aborta.
	db, err := sql.Open("sqlite", ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`CREATE TRIGGER romper_en_espera
		BEFORE UPDATE OF status ON tasks WHEN NEW.status='en_espera'
		BEGIN SELECT RAISE(ABORT, 'roto a propósito'); END`); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	if _, ok, err := cola.Reclamar(ctx); err == nil || ok {
		t.Fatalf("la huérfana que no llegó a en_espera debe devolver error: ok=%v err=%v", ok, err)
	} else if !strings.Contains(err.Error(), "en_espera") {
		t.Fatalf("el error debe nombrar el destino que falló: %v", err)
	}
	for _, aviso := range falso.avisos {
		if strings.HasPrefix(aviso, EstadoEsperandoAutorizacion+":") {
			t.Fatalf("se anunció esperando autorización sin aterrizar en en_espera: %v", falso.avisos)
		}
	}
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.Estado != memory.TareaReclamada {
		t.Fatalf("la tarea quedó %q; sin el cambio debió seguir reclamada", tarea.Estado)
	}
}

// Bajas familia 5 (guarda): la huérfana que sí llega a en_espera
// se anuncia esperando autorización, como ya hacía.
func TestHuerfanaEnEsperaSeAnuncia(t *testing.T) {
	ctx := context.Background()
	cola, a := colaDePrueba(t)
	falso := &avisadorFalso{}
	cola.FijarAvisador(falso)
	if _, err := a.CrearTarea(ctx, "Vieja sin plan", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cola.Reclamar(ctx); err != nil || ok {
		t.Fatalf("la huérfana no se reclama: ok=%v err=%v", ok, err)
	}
	esperado := EstadoEsperandoAutorizacion + ":Vieja sin plan"
	if len(falso.avisos) != 1 || falso.avisos[0] != esperado {
		t.Fatalf("avisos = %v; quiero [%q]", falso.avisos, esperado)
	}
}
