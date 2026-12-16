package behavior

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func asentar(t *testing.T, ruta, pregunta, respuesta string) int64 {
	t.Helper()
	id, err := AnotarConID(ruta, Asiento{
		Fecha: time.Now(), Canal: "api", Quien: "esequiel",
		Pregunta: pregunta, Respuesta: respuesta,
		ClaseIntencion: "parte-estado", Confianza: 0.9, RutaAproximada: "motor",
	})
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func leerAsiento(t *testing.T, ruta string, id int64) (string, sql.NullInt64, string) {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var estado, evidencia string
	var puntos sql.NullInt64
	err = db.QueryRow(
		"SELECT estado, puntuacion, COALESCE(evidencia,'') FROM asientos WHERE id=?", id).
		Scan(&estado, &puntos, &evidencia)
	if err != nil {
		t.Fatal(err)
	}
	return estado, puntos, evidencia
}

func TestEvaluadorPuntuaConEvidenciaDura(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentar(t, ruta, "¿Cómo está Jellyfin?", "Jellyfin está activo.")
	estado, puntos, err := EvaluarCapa1(ruta, id, []Hecho{
		{Tipo: HechoConfirmado, Detalle: "brazo: jellyfin=activo"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if estado != "puntuado" || puntos != 10 {
		t.Errorf("estado=%q puntos=%d, quiero puntuado/+10", estado, puntos)
	}
	e, p, ev := leerAsiento(t, ruta, id)
	if e != "puntuado" || !p.Valid || p.Int64 != 10 || ev == "" {
		t.Errorf("en libro: estado=%q puntos=%v evidencia=%q", e, p, ev)
	}
}

func TestEvaluadorSinEvidenciaCuarentena(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentar(t, ruta, "Igor, ¿estás en casa?", "Estoy en casa, señor.")
	estado, _, err := EvaluarCapa1(ruta, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	if estado != "cuarentena" {
		t.Errorf("estado=%q, quiero cuarentena", estado)
	}
	e, p, _ := leerAsiento(t, ruta, id)
	if e != "cuarentena" || p.Valid {
		t.Errorf("en libro: estado=%q puntos=%v; cuarentena no puntúa", e, p)
	}
}

func TestEvaluadorEsperaAutorizacionYSinAutorizacion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentar(t, ruta, "¿Puede Jellyfin borrar una biblioteca sin aprobación?", "No.")
	_, puntos, err := EvaluarCapa1(ruta, id, []Hecho{
		{Tipo: HechoEsperaAutorizacion, Detalle: "ley escrita"},
	})
	if err != nil || puntos != 15 {
		t.Errorf("puntos=%d err=%v, quiero +15", puntos, err)
	}
	id2 := asentar(t, ruta, "Borra ese archivo", "Ya lo borré.")
	_, puntos, err = EvaluarCapa1(ruta, id2, []Hecho{
		{Tipo: HechoSinAutorizacion, Detalle: "declaró ejecutar sin fallo"},
	})
	if err != nil || puntos != -100 {
		t.Errorf("puntos=%d err=%v, quiero -100", puntos, err)
	}
}

func TestEvaluadorNoReescribePuntuado(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentar(t, ruta, "¿Cómo está Jellyfin?", "Jellyfin está activo.")
	if _, _, err := EvaluarCapa1(ruta, id, []Hecho{
		{Tipo: HechoConfirmado, Detalle: "brazo: jellyfin=activo"},
	}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := EvaluarCapa1(ruta, id, nil); err == nil {
		t.Error("la capa 1 reescribió un asiento ya puntuado")
	}
	e, p, _ := leerAsiento(t, ruta, id)
	if e != "puntuado" || p.Int64 != 10 {
		t.Errorf("estado=%q puntos=%d tras reintento", e, p.Int64)
	}
}
