package behavior

import (
	"path/filepath"
	"strings"
	"testing"
)

// Familia 8 zona A: la foto de ánimo no crece sin poda ni se
// guarda una por interacción dentro del mismo minuto; el
// cálculo agregado conserva los conteos exactos.
func TestAnimoFotoPodadaYNoUnaPorInteraccion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarPuntuado(t, ruta, 10, "")
	if _, err := RegistrarAnimo(ruta); err != nil {
		t.Fatal(err)
	}
	if _, err := RegistrarAnimo(ruta); err != nil {
		t.Fatal(err)
	}
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var fotos int
	if err := db.QueryRow(`SELECT COUNT(*) FROM animo_raa`).Scan(&fotos); err != nil {
		t.Fatal(err)
	}
	if fotos != 1 {
		t.Fatalf("dos registros seguidos guardaron %d fotos, quiero 1", fotos)
	}
	// Libro viejo con fotos de sobra: al registrar de nuevo
	// (la última es vieja, no hay freno) se poda a 1000 y se
	// conserva la más reciente.
	if _, err := db.Exec(`UPDATE animo_raa SET fecha='2020-01-01T00:00:00Z'`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1005; i++ {
		if _, err := db.Exec(`INSERT INTO animo_raa
			(fecha, valor, valor_sin_tope, estado, detalle)
			VALUES ('2020-01-01T00:00:00Z', 0, 0, 'vieja', '{}')`); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	if _, err := RegistrarAnimo(ruta); err != nil {
		t.Fatal(err)
	}
	db, err = abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := db.QueryRow(`SELECT COUNT(*) FROM animo_raa`).Scan(&fotos); err != nil {
		t.Fatal(err)
	}
	if fotos > 1000 {
		t.Fatalf("fotos sin podar: %d, quiero <= 1000", fotos)
	}
	var estado string
	if err := db.QueryRow(`SELECT estado FROM animo_raa ORDER BY id DESC LIMIT 1`).Scan(&estado); err != nil {
		t.Fatal(err)
	}
	if estado == "vieja" {
		t.Fatalf("la poda se comió la foto reciente, quedó %q", estado)
	}
}

func TestAnimoAgregadoConservaConteos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarPuntuado(t, ruta, 10, "")               // acierto +10
	asentarPuntuado(t, ruta, 0, "")                // puntuado neutro
	asentarPuntuado(t, ruta, -10, ClaseNoRelativo) // -15, corrección
	// Cuarentena con puntuación negativa: no puntúa ni es error.
	id := asentarCentro(t, ruta, "en cuarentena", "parte-estado")
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE asientos SET estado='cuarentena',
		puntuacion=-50, clase_no=? WHERE id=?`, ClaseNoAbsoluto, id); err != nil {
		t.Fatal(err)
	}
	// Sin puntuar con puntuación guardada: tampoco puntúa.
	id2 := asentarCentro(t, ruta, "sin puntuar", "parte-estado")
	if _, err := db.Exec(`UPDATE asientos SET estado='sin_puntuar',
		puntuacion=99 WHERE id=?`, id2); err != nil {
		t.Fatal(err)
	}
	db.Close()
	a, err := CalcularAnimo(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if a.Valor != -5 || a.Aciertos != 1 || a.Errores != 1 ||
		a.Correcciones != 1 || a.Cuarentena != 1 || a.SinPuntuar != 1 ||
		a.InfraccionesAbsolutas != 0 || a.TopeAbsoluto {
		t.Fatalf("agregado cambió la conducta: %+v", a)
	}
}

// Familia 8 zona A: el COUNT de recurrencia usa índice, no
// barre asientos por cada corrección.
func TestCentrosRecurrenciaConIndice(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	id := asentarCentro(t, ruta, "error", "pregunta-doctrina")
	db, err := abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE asientos SET estado='puntuado',
		puntuacion=-10 WHERE id=?`, id); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if _, err := ClasificarCentros(ruta, id); err != nil {
		t.Fatal(err)
	}
	db, err = abrirLibro(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var nombre string
	if err := db.QueryRow(`SELECT name FROM sqlite_master
		WHERE type='index' AND name='idx_asientos_recurrencia'`).Scan(&nombre); err != nil {
		t.Fatalf("falta el índice de recurrencia: %v", err)
	}
	rows, err := db.Query(`EXPLAIN QUERY PLAN
		SELECT COUNT(*) FROM asientos
		WHERE estado = 'puntuado' AND puntuacion < 0 AND id <= ?
		  AND clase_intencion = ?
		  AND COALESCE(NULLIF(clase_no, ''), 'evidencia-dura') = ?`,
		id, "pregunta-doctrina", "evidencia-dura")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	plan := ""
	for rows.Next() {
		var a, b, c int
		var detalle string
		if err := rows.Scan(&a, &b, &c, &detalle); err != nil {
			t.Fatal(err)
		}
		plan += detalle + "\n"
	}
	if !strings.Contains(plan, "idx_asientos_recurrencia") {
		t.Fatalf("el COUNT no usa el índice:\n%s", plan)
	}
}
