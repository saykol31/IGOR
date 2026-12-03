package memory

import (
	"context"
	"path/filepath"
	"testing"
)

func abrirPrueba(t *testing.T) *Almacen {
	t.Helper()
	a, err := Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	t.Cleanup(func() { a.Cerrar() })
	return a
}

func TestConversacionYBusqueda(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.NuevaConversacion(ctx, "consola")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.AnotarMensaje(ctx, id, "usuario", "el disco de la Legion hace ruido"); err != nil {
		t.Fatal(err)
	}
	msgs, err := a.UltimosMensajes(ctx, id, 5)
	if err != nil || len(msgs) != 1 || msgs[0].Papel != "usuario" {
		t.Fatalf("mensajes: %v %+v", err, msgs)
	}
	hallazgos, err := a.Buscar(ctx, "disco Legion", 5)
	if err != nil || len(hallazgos) == 0 {
		t.Fatalf("el índice FTS5 debe encontrar el mensaje: %v %+v", err, hallazgos)
	}
}

func TestHechosSinDuplicar(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := a.Aprender(ctx, "discos", "El G-DRIVE está al 78%", "recolector"); err != nil {
			t.Fatal(err)
		}
	}
	hechos, err := a.HechosPorTema(ctx, "discos")
	if err != nil || len(hechos) != 1 {
		t.Fatalf("un hecho repetido se guarda una vez: %v %+v", err, hechos)
	}
}

func TestReclamoAtomico(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTarea(ctx, "Probar reclamo", "")
	if err != nil {
		t.Fatal(err)
	}
	ok1, _ := a.ReclamarTarea(ctx, id)
	ok2, _ := a.ReclamarTarea(ctx, id)
	if !ok1 || ok2 {
		t.Fatalf("el reclamo debe ganar una sola vez: %v %v", ok1, ok2)
	}
}

func TestCercadoDeEpoca(t *testing.T) {
	a := abrirPrueba(t)
	a.FijarEpocaMinima(3)
	if err := a.ComprobarEpoca(2); err == nil {
		t.Fatal("una época vieja debe ser rechazada")
	}
	if err := a.ComprobarEpoca(3); err != nil {
		t.Fatalf("la época vigente debe pasar: %v", err)
	}
	// C-06: con el cercado levantado, «sin época» no es un pase.
	if err := a.ComprobarEpoca(0); err == nil {
		t.Fatal("con cercado, la época 0 debe ser rechazada")
	}
}

// C-08: una tarea que un corte dejó en «ejecutada» no se queda
// sin salida: la recuperación la pasa a en_espera, a fallo de
// Esequiel, sin devolverla a la cola (sus efectos pueden haber
// ocurrido ya).
func TestRecuperarEjecutadaNoQuedaHuerfana(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Cortada", "objetivo", `{"titulo":"Cortada"}`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := a.ReclamarTarea(ctx, id); err != nil {
		t.Fatal(err)
	}
	if _, err := a.CambiarEstadoTarea(ctx, id, TareaReclamada, TareaEjecutada, "hecha, sin verificar"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.RecuperarReclamadas(ctx); err != nil {
		t.Fatal(err)
	}
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.Estado != TareaEnEspera {
		t.Fatalf("la ejecutada huérfana debe quedar en espera, no en %q", tarea.Estado)
	}
}
