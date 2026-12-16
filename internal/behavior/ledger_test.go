package behavior

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestLibroAsientaSinPuntuar(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	err := Anotar(ruta, Asiento{
		Fecha:          time.Date(2026, 12, 14, 20, 5, 0, 0, time.Local),
		Canal:          "api",
		Quien:          "esequiel",
		Pregunta:       "Igor, ¿estás en casa?",
		Respuesta:      "Estoy en casa, señor.",
		ClaseIntencion: "parte-estado",
		Confianza:      0.9,
		RutaAproximada: "motor",
	})
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var estado string
	var puntuacion sql.NullInt64
	var pregunta string
	err = db.QueryRow(
		"SELECT estado, puntuacion, pregunta FROM asientos").
		Scan(&estado, &puntuacion, &pregunta)
	if err != nil {
		t.Fatal(err)
	}
	if estado != "sin_puntuar" {
		t.Errorf("estado=%q, quiero sin_puntuar", estado)
	}
	if puntuacion.Valid {
		t.Errorf("puntuación=%d al nacer: el libro no puntúa en la rebanada 1", puntuacion.Int64)
	}
	if pregunta != "Igor, ¿estás en casa?" {
		t.Errorf("pregunta=%q", pregunta)
	}
}
