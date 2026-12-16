package utilidades

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEscribirAtomicoReemplazaSinTemporal(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "parte.json")
	if err := os.WriteFile(ruta, []byte("viejo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := EscribirAtomico(ruta, []byte("nuevo"), 0o640); err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(ruta)
	if err != nil || string(crudo) != "nuevo" {
		t.Fatalf("contenido: %q %v", crudo, err)
	}
	info, err := os.Stat(ruta)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("permiso: %v %v", info, err)
	}
	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 1 {
		t.Fatalf("quedan temporales: %v", entradas)
	}
}

func TestEscribirAtomicoErrorConservaOriginal(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "no-existe", "parte.json")
	if err := EscribirAtomico(ruta, []byte("x"), 0o644); err == nil {
		t.Fatal("directorio ausente debe dar error")
	}
	if _, err := os.Stat(filepath.Join(dir, "no-existe")); !os.IsNotExist(err) {
		t.Fatalf("no debe crear directorios a ciegas: %v", err)
	}
}

func TestAgregarDurableSeparaLineaRasgada(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	// Corte a media escritura: última línea sin \n.
	if err := os.WriteFile(ruta, []byte("{\"a\":1}\n{\"rasgad"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AgregarDurable(ruta, []byte("{\"b\":2}"), 0o644); err != nil {
		t.Fatal(err)
	}
	crudo, _ := os.ReadFile(ruta)
	lineas := strings.Split(strings.TrimSuffix(string(crudo), "\n"), "\n")
	if len(lineas) != 3 || lineas[2] != "{\"b\":2}" {
		t.Fatalf("la línea nueva no debe pegarse a la rasgada: %q", crudo)
	}
}

func TestAgregarDurableCreaYNoDuplicaSalto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "x.jsonl")
	if err := AgregarDurable(ruta, []byte("uno\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := AgregarDurable(ruta, []byte("dos"), 0o640); err != nil {
		t.Fatal(err)
	}
	crudo, _ := os.ReadFile(ruta)
	if string(crudo) != "uno\ndos\n" {
		t.Fatalf("contenido: %q", crudo)
	}
}
