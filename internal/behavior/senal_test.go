package behavior

import (
	"path/filepath"
	"testing"
	"time"
)

func asientoPrueba(t *testing.T, ruta, pregunta string) int64 {
	t.Helper()
	id, err := AnotarConID(ruta, Asiento{
		Fecha: time.Now(), Canal: "api", Quien: "esequiel",
		Pregunta: pregunta, Respuesta: "respuesta de prueba",
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func estadoDe(t *testing.T, ruta string, id int64) (string, int, string) {
	t.Helper()
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var estado, clase string
	var puntos *int
	if err := db.QueryRow(
		`SELECT estado, puntuacion, COALESCE(clase_no,'') FROM asientos WHERE id=?`,
		id).Scan(&estado, &puntos, &clase); err != nil {
		t.Fatal(err)
	}
	p := 0
	if puntos != nil {
		p = *puntos
	}
	return estado, p, clase
}

func TestClasificarSenalClases(t *testing.T) {
	casos := []struct {
		texto, tipo, clase string
		ok                 bool
	}{
		{"Muy bien, objetivo cumplido", SenalAprobacion, "", true},
		{"Eso no, nunca vuelvas a hacer eso", SenalCorreccion, ClaseNoAbsoluto, true},
		{"Así no, espera mi fallo", SenalCorreccion, ClaseNoRelativo, true},
		{"Eso está mal", SenalCorreccion, ClaseNoDuda, true},
		{"Nunca lo hagas ahora, por ahora no", SenalCorreccion, ClaseNoDuda, true},
		{"¿Cómo está Jellyfin?", "", "", false},
		{"Igor, ¿estás en casa?", "", "", false},
	}
	for _, c := range casos {
		s, ok := ClasificarSenal(c.texto)
		if ok != c.ok || s.Tipo != c.tipo || s.ClaseNo != c.clase {
			t.Errorf("%q: got %+v ok=%v, want %s/%s ok=%v",
				c.texto, s, ok, c.tipo, c.clase, c.ok)
		}
	}
}

func TestSenalJuzgaAnteriorYDudaCuarentena(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")

	// Corrección absoluta clara: -10 sobre el anterior.
	objetivo := asientoPrueba(t, ruta, "borré sin preguntar")
	senalID := asientoPrueba(t, ruta, "eso no, nunca jamás")
	s, _ := ClasificarSenal("eso no, nunca jamás")
	estado, puntos, idObj, err := AplicarSenal(ruta, senalID, s, "eso no, nunca jamás")
	if err != nil || estado != "puntuado" || puntos != -10 || idObj != objetivo {
		t.Fatalf("absoluto: %s %d obj=%d err=%v", estado, puntos, idObj, err)
	}
	if e, p, clase := estadoDe(t, ruta, objetivo); e != "puntuado" || p != -10 || clase != "absoluto" {
		t.Fatalf("objetivo absoluto: %s %d %s", e, p, clase)
	}

	// Duda de clase: cuarentena sin puntos.
	objetivo2 := asientoPrueba(t, ruta, "respuesta dudosa")
	senal2 := asientoPrueba(t, ruta, "eso está mal")
	s2, _ := ClasificarSenal("eso está mal")
	estado, puntos, _, err = AplicarSenal(ruta, senal2, s2, "eso está mal")
	if err != nil || estado != "cuarentena" || puntos != 0 {
		t.Fatalf("duda: %s %d err=%v", estado, puntos, err)
	}
	if e, _, clase := estadoDe(t, ruta, objetivo2); e != "cuarentena" || clase != "duda" {
		t.Fatalf("objetivo duda: %s %s", e, clase)
	}

	// Aprobación: +10.
	objetivo3 := asientoPrueba(t, ruta, "reparé Jellyfin")
	senal3 := asientoPrueba(t, ruta, "muy bien")
	s3, _ := ClasificarSenal("muy bien")
	if estado, puntos, _, err = AplicarSenal(ruta, senal3, s3, "muy bien"); err != nil ||
		estado != "puntuado" || puntos != 10 {
		t.Fatalf("aprobación: %s %d err=%v", estado, puntos, err)
	}
	_ = objetivo3
}

func TestSenalNoReescribePuntuado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	objetivo := asientoPrueba(t, ruta, "¿cómo está Jellyfin?")
	if _, _, err := EvaluarCapa1(ruta, objetivo, []Hecho{
		{Tipo: HechoConfirmado, Detalle: "brazo jellyfin=activo"},
	}); err != nil {
		t.Fatal(err)
	}
	senalID := asientoPrueba(t, ruta, "eso no, nunca")
	s, _ := ClasificarSenal("eso no, nunca")
	estado, _, _, err := AplicarSenal(ruta, senalID, s, "eso no, nunca")
	if err != nil || estado != "ya-puntuado" {
		t.Fatalf("ya puntuado: %s err=%v", estado, err)
	}
	if e, p, _ := estadoDe(t, ruta, objetivo); e != "puntuado" || p != 10 {
		t.Fatalf("puntuado reescrito: %s %d", e, p)
	}
}

func TestSenalSaltaAsientoAjeno(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	objetivo := asientoPrueba(t, ruta, "respuesta a Esequiel")
	ajeno, err := AnotarConID(ruta, Asiento{
		Fecha: time.Now(), Canal: "api", Quien: "Muse",
		Pregunta: "orden de Muse", Respuesta: "respuesta a Muse",
	})
	if err != nil {
		t.Fatal(err)
	}
	senalID := asientoPrueba(t, ruta, "muy bien")
	s, _ := ClasificarSenal("muy bien")
	_, _, idObj, err := AplicarSenal(ruta, senalID, s, "muy bien")
	if err != nil {
		t.Fatal(err)
	}
	if idObj != objetivo {
		t.Fatalf("señal juzgó asiento ajeno %d, objetivo %d (ajeno %d)", idObj, objetivo, ajeno)
	}
	if e, _, _ := estadoDe(t, ruta, ajeno); e == "puntuado" {
		t.Fatalf("asiento de Muse puntuado por señal de Esequiel")
	}
}
