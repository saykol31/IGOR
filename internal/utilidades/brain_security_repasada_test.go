package utilidades

import (
	"os"
	"path/filepath"
	"testing"
)

// Rebanada 4 de medias de la repasada (2026-12-15):
// AgregarDurable sincroniza el directorio, no solo el
// archivo — la creación también sobrevive a un corte.
func TestAgregarDurableSincronizaDirectorio(t *testing.T) {
	original := sincronizarDirectorio
	var dirs []string
	sincronizarDirectorio = func(dir string) error {
		dirs = append(dirs, dir)
		return original(dir)
	}
	defer func() { sincronizarDirectorio = original }()
	dir := t.TempDir()
	ruta := filepath.Join(dir, "diario.jsonl")
	if err := AgregarDurable(ruta, []byte("{\"a\":1}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 1 || dirs[0] != dir {
		t.Fatalf("sincronizaciones de directorio: %v, esperaba [%s]", dirs, dir)
	}
	if _, err := os.Stat(ruta); err != nil {
		t.Fatal(err)
	}
}
