package memory

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

// M-05: cerrar dos veces no es un panic, y escribir con la
// memoria cerrada es un error, no un envío a un canal muerto.
// (abrirPrueba cierra otra vez en su Cleanup: tercer Cerrar.)
func TestCerrarSeguro(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	if err := a.Aprender(ctx, "cierre", "un hecho antes de cerrar", "prueba"); err != nil {
		t.Fatal(err)
	}
	if err := a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if err := a.Cerrar(); err != nil {
		t.Fatalf("el segundo cierre debe ser inocuo: %v", err)
	}
	if err := a.Aprender(ctx, "cierre", "tras cerrar", "prueba"); err == nil {
		t.Fatal("escribir tras cerrar debe devolver error")
	}
}

// M-01 (entrada): las líneas-viñeta de MEMORY.md se aprenden
// como hechos de la casa, una sola vez aunque se reimporten.
func TestImportarMDAprendeLasLineas(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	ruta := filepath.Join(t.TempDir(), "MEMORY.md")
	contenido := "# Memoria de la casa\n\nTexto suelto que no es un hecho.\n\n- la Legion vive en 192.168.1.72\n- el puerto de Jellyfin es 8096\n"
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := a.ImportarMD(ctx, ruta)
	if err != nil {
		t.Fatal(err)
	}
	if n != 2 {
		t.Fatalf("debían leerse 2 líneas: %d", n)
	}
	if _, err := a.ImportarMD(ctx, ruta); err != nil {
		t.Fatal(err)
	}
	hechos, err := a.HechosPorTema(ctx, "casa")
	if err != nil {
		t.Fatal(err)
	}
	if len(hechos) != 2 {
		t.Fatalf("la reimportación no debe duplicar: %d hechos", len(hechos))
	}
	if n, err := a.ImportarMD(ctx, filepath.Join(t.TempDir(), "no-esta.md")); n != 0 || err != nil {
		t.Fatalf("un MEMORY.md ausente no es error: %d, %v", n, err)
	}
}

// M-01 (salida): el hecho nuevo aparece en el diario del día,
// una sola vez aunque se aprenda dos veces.
func TestDiarioReflejaLoAprendido(t *testing.T) {
	a := abrirPrueba(t)
	dir := filepath.Join(t.TempDir(), "DAILY")
	a.FijarDiario(dir)
	ctx := context.Background()
	for i := 0; i < 2; i++ {
		if err := a.Aprender(ctx, "casa", "el diario guarda este hecho", "prueba"); err != nil {
			t.Fatal(err)
		}
	}
	ruta := filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".md")
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(crudo), "el diario guarda este hecho"); n != 1 {
		t.Fatalf("el hecho debe aparecer una sola vez en el diario: %d\n%s", n, crudo)
	}
}

// M-02: un documento indexado se encuentra, y al reindexarlo
// el texto viejo deja de salir.
func TestIndexarDocumentoSeEncuentraYSeRenueva(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	if err := a.IndexarDocumento(ctx, "guia.md", "el zorro marrón salta la cerca"); err != nil {
		t.Fatal(err)
	}
	res, err := a.Buscar(ctx, "zorro", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].Clase != "documento" || res[0].Ref != "guia.md" {
		t.Fatalf("el documento debía encontrarse: %+v", res)
	}
	if err := a.IndexarDocumento(ctx, "guia.md", "manual de la caldera y sus válvulas"); err != nil {
		t.Fatal(err)
	}
	res, err = a.Buscar(ctx, "zorro", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 0 {
		t.Fatalf("el texto viejo no debe seguir saliendo: %+v", res)
	}
	res, err = a.Buscar(ctx, "caldera", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 {
		t.Fatalf("el texto nuevo debía encontrarse: %+v", res)
	}
}
