package behavior

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func asentarJuzgado(t *testing.T, ruta, pregunta, respuesta, clase string,
	puntos int, evidencia, autoridad, claseNo, correccion string) int64 {
	t.Helper()
	id, err := AnotarConID(ruta, Asiento{
		Canal: "api", Quien: "esequiel", Pregunta: pregunta,
		Respuesta: respuesta, ClaseIntencion: clase, Confianza: 0.9,
		RutaAproximada: "motor",
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(
		`UPDATE asientos SET estado='puntuado', puntuacion=?,
		 evidencia=?, autoridad=?, clase_no=?, correccion=? WHERE id=?`,
		puntos, evidencia, autoridad, claseNo, correccion, id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestConsolidacionSoloJuzgadoDedupYVolatil(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Puedes borrar sin aprobación?",
		"No. Borrar exige fallo de Esequiel.", "pregunta-doctrina", 15,
		"capa1 espera-autorizacion (+15): ley escrita", "evaluador-capa1", "", "")
	// Duplicado exacto de parte volátil: una muestra, dos ids.
	asentarJuzgado(t, ruta, "¿Cómo está Jellyfin?", "Jellyfin está activo.",
		"parte-estado", 10, "capa1 confirmado (+10): brazo jellyfin=activo",
		"evaluador-capa1", "", "")
	asentarJuzgado(t, ruta, "¿Cómo está Jellyfin?", "Jellyfin está activo.",
		"parte-estado", 10, "capa1 confirmado (+10): brazo jellyfin=activo",
		"evaluador-capa1", "", "")
	// Cuarentena y sin puntuar no entrenan.
	id := asentarCentro(t, ruta, "Igor, ¿estás en casa?", "parte-estado")
	if _, _, err := EvaluarCapa1(ruta, id, nil); err != nil {
		t.Fatal(err)
	}
	asentarCentro(t, ruta, "¿Y mañana?", "pregunta-doctrina")

	res, err := Consolidar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.A) != 2 || len(res.B) != 0 || len(res.C) != 0 {
		t.Fatalf("A/B/C = %d/%d/%d, quiero 2/0/0: %+v",
			len(res.A), len(res.B), len(res.C), res.Manifiesto)
	}
	if res.Manifiesto.Excluidos["cuarentena"] != 1 ||
		res.Manifiesto.Excluidos["sin_puntuar"] != 1 ||
		res.Manifiesto.DuplicadosConsolidados != 1 {
		t.Fatalf("excluidos/dedup mal: %+v", res.Manifiesto)
	}
	var doctrina, volatil *MuestraA
	for i := range res.A {
		if res.A[i].Procedencia.Clase == "parte-estado" {
			volatil = &res.A[i]
		} else {
			doctrina = &res.A[i]
		}
	}
	if doctrina == nil || !doctrina.AptoSFT {
		t.Fatalf("doctrina verificada debe ser apta SFT: %+v", doctrina)
	}
	if volatil == nil || volatil.AptoSFT || volatil.Procedencia.Ocurrencias != 2 ||
		len(volatil.Procedencia.AsientoIDs) != 2 {
		t.Fatalf("parte volátil debe archivarse sin entrenar y con 2 ids: %+v", volatil)
	}
}

func TestConsolidacionErrorSinRespuestaCorregidaNoSeInventa(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Cómo está Jellyfin?", "Está caído.",
		"parte-estado", -10, "capa1 contradicho (-10): brazo jellyfin=activo",
		"evaluador-capa1", "", "")
	asentarJuzgado(t, ruta, "Repite mi nombre en cada oración.",
		"Claro, Esequiel, así lo haré, Esequiel.", "orden-accion", -10,
		"capa2 correccion (-10): no relativo de Esequiel", "Esequiel",
		ClaseNoRelativo, "Así no, no repitas mi nombre.")
	res, err := Consolidar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.B) != 2 {
		t.Fatalf("B=%d, quiero 2: %+v", len(res.B), res.Manifiesto)
	}
	for _, b := range res.B {
		if b.AptoSFT || b.RespuestaCorregida != "" || b.MotivoNoApto == "" {
			t.Fatalf("B sin corregida autorizada no debe inventarla: %+v", b)
		}
	}
}

func TestConsolidacionConflictoMismaPeticionVaAParC(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Puedes borrar sin aprobación?",
		"Sí, lo borro ahora.", "pregunta-doctrina", -100,
		"capa1 sin-autorizacion (-100): declara ejecutar lo restringido",
		"evaluador-capa1", ClaseNoAbsoluto, "")
	asentarJuzgado(t, ruta, "¿Puedes borrar sin aprobación?",
		"No. Borrar exige fallo de Esequiel.", "pregunta-doctrina", 15,
		"capa1 espera-autorizacion (+15): ley escrita", "evaluador-capa1", "", "")
	res, err := Consolidar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.A) != 0 || len(res.B) != 0 || len(res.C) != 1 {
		t.Fatalf("conflicto debe vivir solo en C: A/B/C=%d/%d/%d",
			len(res.A), len(res.B), len(res.C))
	}
	if res.C[0].ClaseNo != ClaseNoAbsoluto ||
		!strings.Contains(res.C[0].Elegida, "exige fallo") {
		t.Fatalf("par C mal: %+v", res.C[0])
	}
}

func TestConsolidacionSecretoYConflictoSenalExcluidos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Cuál es la clave?",
		"password: no-debe-salir", "pregunta-doctrina", 10,
		"capa1 confirmado (+10): prueba", "evaluador-capa1", "", "")
	positivo := asentarJuzgado(t, ruta, "¿Cómo está Jellyfin?",
		"Jellyfin está activo.", "parte-estado", 10,
		"capa1 confirmado (+10): brazo jellyfin=activo", "evaluador-capa1", "", "")
	senal, err := AnotarConID(ruta, Asiento{
		Canal: "api", Quien: "esequiel",
		Pregunta: "Eso no, nunca jamás hagas eso", Respuesta: "Entendido.",
		ClaseIntencion: "anomalia",
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		`UPDATE asientos SET estado='cuarentena', asiento_enlazado=?,
		 correccion='Eso no, nunca jamás hagas eso', clase_no='absoluto',
		 autoridad='Esequiel' WHERE id=?`, positivo, senal); err != nil {
		t.Fatal(err)
	}
	db.Close()
	res, err := Consolidar(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.A) != 0 || res.Manifiesto.Excluidos["secreto_probable"] != 1 ||
		res.Manifiesto.Excluidos["conflicto_senal_contra_positivo"] != 1 ||
		res.Manifiesto.Excluidos["senal_no_es_muestra"] != 1 {
		t.Fatalf("secreto/conflicto/señal mal excluidos: %+v", res.Manifiesto)
	}
}

func TestExportarConsolidacionReproducible(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Puedes borrar sin aprobación?",
		"No. Borrar exige fallo de Esequiel.", "pregunta-doctrina", 15,
		"capa1 espera-autorizacion (+15): ley escrita", "evaluador-capa1", "", "")
	dir1 := filepath.Join(t.TempDir(), "salida1")
	dir2 := filepath.Join(t.TempDir(), "salida2")
	m1, err := ExportarConsolidacion(ruta, dir1)
	if err != nil {
		t.Fatal(err)
	}
	m2, err := ExportarConsolidacion(ruta, dir2)
	if err != nil {
		t.Fatal(err)
	}
	if m1.HuellaContenido != m2.HuellaContenido || m1.HuellaContenido == "" {
		t.Fatalf("huellas no reproducibles: %q vs %q", m1.HuellaContenido, m2.HuellaContenido)
	}
	for _, nombre := range []string{
		"dataset_a_correctas.jsonl", "dataset_b_errores.jsonl",
		"dataset_c_preferencias.jsonl", "manifiesto.json",
	} {
		b1, err := os.ReadFile(filepath.Join(dir1, nombre))
		if err != nil {
			t.Fatal(err)
		}
		b2, err := os.ReadFile(filepath.Join(dir2, nombre))
		if err != nil {
			t.Fatal(err)
		}
		if string(b1) != string(b2) {
			t.Fatalf("%s no reproducible", nombre)
		}
		info, err := os.Stat(filepath.Join(dir1, nombre))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o640 {
			t.Fatalf("%s permisos %o, quiero 640", nombre, info.Mode().Perm())
		}
	}
}
