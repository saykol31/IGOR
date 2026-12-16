package memory

import (
	"context"
	"path/filepath"
	"testing"
)

// Bajas familia 9: borrar las últimas líneas del diario
// (truncar la cola) rompe la verificación — la cadena que
// queda no puede pasar por intacta.
func TestDiarioDetectaTruncamientoDeCola(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	for _, op := range []string{"uno", "dos", "tres"} {
		if err := a.RegistrarOperacion(ctx, "herramienta", op, true, "bien"); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.VerificarDiario(ctx)
	if err != nil || !v.Intacto || v.Encadenadas != 3 {
		t.Fatalf("antes de truncar debía estar intacto con 3: %+v, %v", v, err)
	}
	if _, err := a.db.ExecContext(ctx,
		`DELETE FROM operations WHERE id = (SELECT MAX(id) FROM operations WHERE huella != '')`); err != nil {
		t.Fatal(err)
	}
	v, err = a.VerificarDiario(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if v.Intacto {
		t.Fatalf("el truncamiento de cola pasó por intacto: %+v", v)
	}
}

// Bajas familia 9: saldar no es verificar — el paso saldado
// por la palabra de Esequiel consta saldado y NO verificado,
// como manda su definición.
func TestSaldarNoMarcaVerificado(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Tarea en duda", "", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.IniciarPasoTarea(ctx, id, 0, "huella-0", "antes"); err != nil {
		t.Fatal(err)
	}
	if err := a.SaldarPasoTarea(ctx, id, 0); err != nil {
		t.Fatal(err)
	}
	pasos, err := a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	p := pasos[0]
	if p.Estado != PasoSaldado {
		t.Fatalf("el paso debía constar saldado: %+v", p)
	}
	if p.Verificado {
		t.Fatalf("saldar marcó verificado=1 contra su definición: %+v", p)
	}
	// Y el contador lo sigue contando: saldado no se repite.
	tarea, err := a.ObtenerTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if tarea.PasosHechos != 1 {
		t.Fatalf("el contador debía contar el saldado: %d", tarea.PasosHechos)
	}
}

// Bajas familia 9: el mismo intercambio con contexto
// distinto es otro ejemplo — la deduplicación no puede
// tirar el contexto (ni el sistema que lo gobernó).
func TestDatasetDedupConservaContexto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	base := Ejemplo{Quien: "esequiel", Canal: "api", Origen: "marcada",
		Sistema: "eres Igor", Peticion: "¿cómo está la casa?",
		Contexto: "de mañana", Respuesta: "Todo en orden."}
	if ok, err := d.Agregar(base); err != nil || !ok {
		t.Fatalf("primer ejemplo: ok=%v err=%v", ok, err)
	}
	otroContexto := base
	otroContexto.Contexto = "tras el apagón"
	if ok, err := d.Agregar(otroContexto); err != nil || !ok {
		t.Fatalf("mismo texto con otro contexto se descartó: ok=%v err=%v", ok, err)
	}
	otroSistema := base
	otroSistema.Sistema = "eres Igor, mayordomo"
	if ok, err := d.Agregar(otroSistema); err != nil || !ok {
		t.Fatalf("mismo texto con otro sistema se descartó: ok=%v err=%v", ok, err)
	}
	// El duplicado exacto sigue fuera, también tras reabrir.
	if ok, err := d.Agregar(base); err != nil || ok {
		t.Fatalf("duplicado exacto: ok=%v err=%v", ok, err)
	}
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if d2.Total() != 3 {
		t.Fatalf("tras reabrir, total %d, se esperaban 3", d2.Total())
	}
	if ok, err := d2.Agregar(otroContexto); err != nil || ok {
		t.Fatalf("duplicado con su contexto tras reabrir: ok=%v err=%v", ok, err)
	}
}

// El sello nace de la cadena existente al migrar: un diario
// anterior al sello verifica intacto tras reabrir, y desde
// ahí el truncamiento ya se detecta.
func TestDiarioSelloNaceDeCadenaExistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "mem.db")
	ctx := context.Background()
	a, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"uno", "dos"} {
		if err := a.RegistrarOperacion(ctx, "herramienta", op, true, "bien"); err != nil {
			t.Fatal(err)
		}
	}
	// Se simula el diario anterior al sello.
	if _, err := a.db.ExecContext(ctx, `DROP TRIGGER diario_sello_al_insertar`); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.ExecContext(ctx, `DROP TABLE diario_sello`); err != nil {
		t.Fatal(err)
	}
	if err := a.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	v, err := b.VerificarDiario(ctx)
	if err != nil || !v.Intacto || v.Encadenadas != 2 {
		t.Fatalf("el diario migrado debía verificar intacto: %+v, %v", v, err)
	}
	if _, err := b.db.ExecContext(ctx,
		`DELETE FROM operations WHERE id = (SELECT MAX(id) FROM operations WHERE huella != '')`); err != nil {
		t.Fatal(err)
	}
	v, err = b.VerificarDiario(ctx)
	if err != nil || v.Intacto {
		t.Fatalf("tras migrar, el truncamiento debía detectarse: %+v, %v", v, err)
	}
}

// Una fila saldada anterior al arreglo guarda verificado=1:
// al leerla manda la definición, no el dato viejo.
func TestSaldadoViejoSeLeeNoVerificado(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	id, err := a.CrearTareaConPlan(ctx, "Tarea vieja", "", "{}")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.IniciarPasoTarea(ctx, id, 0, "huella-0", "antes"); err != nil {
		t.Fatal(err)
	}
	if err := a.SaldarPasoTarea(ctx, id, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.ExecContext(ctx,
		`UPDATE task_steps SET verificado = 1 WHERE task_id = ? AND idx = 0`, id); err != nil {
		t.Fatal(err)
	}
	pasos, err := a.PasosDeTarea(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if pasos[0].Verificado {
		t.Fatalf("saldado viejo se leyó verificado: %+v", pasos[0])
	}
}
