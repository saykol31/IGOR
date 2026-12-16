package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSQLiteRutaRaraYPermisos(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "datos ?#%")
	ruta := filepath.Join(dir, "igor.db")
	db, err := abrirSQLite(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE t (x TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO t VALUES ('hola')"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("directorio de la base: %v %v", info, err)
	}
	for _, sufijo := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(ruta + sufijo)
		if err != nil {
			continue
		}
		if info.Mode().Perm()&0o027 != 0 {
			t.Errorf("%s flojo: %o", ruta+sufijo, info.Mode().Perm())
		}
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDatasetYDiarioPermisosYForja(t *testing.T) {
	dir := t.TempDir()
	rutaDataset := filepath.Join(dir, "dataset.jsonl")
	ds, err := AbrirDataset(rutaDataset)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ds.Agregar(Ejemplo{Peticion: "p", Respuesta: "r"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(rutaDataset)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("dataset quedó %o (%v), quiero 640", info.Mode().Perm(), err)
	}

	diario := filepath.Join(dir, "DAILY")
	a := &Almacen{dirDiario: diario}
	a.anotarEnDiario("tema\n- viñeta forjada", "hecho\n- otra forjada", "fuente")
	entradas, err := os.ReadDir(diario)
	if err != nil || len(entradas) != 1 {
		t.Fatalf("diario: %v %v", entradas, err)
	}
	crudo, err := os.ReadFile(filepath.Join(diario, entradas[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSuffix(string(crudo), "\n"), "\n")
	if len(lineas) != 1 || !strings.HasPrefix(lineas[0], "- ") {
		t.Fatalf("el diario se forjó: %q", crudo)
	}
	info, _ = os.Stat(diario)
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("DAILY quedó %o, quiero 750", info.Mode().Perm())
	}
	info, _ = os.Stat(filepath.Join(diario, entradas[0].Name()))
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("archivo del diario quedó %o, quiero 640", info.Mode().Perm())
	}
}
