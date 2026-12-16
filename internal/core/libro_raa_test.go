package core

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestLibroRAAAsientaLaInteraccion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	t.Setenv("IGOR_LIBRO_RAA", ruta)
	c := &Coordinador{}
	c.anotarLibroRAA(context.Background(),
		Peticion{Canal: "api", Quien: QuienEsequiel},
		"¿Cómo está Jellyfin?", "Jellyfin está activo.")
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	var estado string
	if err := db.QueryRow(
		"SELECT COUNT(*), MIN(estado) FROM asientos").Scan(&n, &estado); err != nil {
		t.Fatal(err)
	}
	if n != 1 || estado != "cuarentena" {
		t.Errorf("asientos=%d estado=%q", n, estado)
	}
}
