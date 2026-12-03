package files

import (
	"os"
	"path/filepath"
	"testing"
)

// S-07: un enlace simbólico plantado dentro de la raíz y
// apuntando fuera NO pasa la jaula, ni él ni lo que cuelga de
// él; lo real de dentro sí pasa, y una ruta aún no creada se
// juzga por su ancestro real.
func TestJaulaContraEnlaces(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	fuera := filepath.Join(base, "fuera")
	if err := os.MkdirAll(raiz, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(fuera, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "real.txt"), []byte("dentro"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fuera, "secreto.txt"), []byte("fuera"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(raiz, "enlace")); err != nil {
		t.Fatal(err)
	}
	raices := Raices{raiz}
	if !raices.Permitida(filepath.Join(raiz, "real.txt")) {
		t.Fatal("lo real de dentro debe pasar")
	}
	if raices.Permitida(filepath.Join(raiz, "enlace")) {
		t.Fatal("el enlace que apunta fuera no debe pasar")
	}
	if raices.Permitida(filepath.Join(raiz, "enlace", "secreto.txt")) {
		t.Fatal("lo que cuelga del enlace tampoco debe pasar")
	}
	if !raices.Permitida(filepath.Join(raiz, "nuevo.txt")) {
		t.Fatal("una ruta nueva bajo la raíz debe pasar: se juzga por su ancestro")
	}
	if raices.Permitida(filepath.Join(fuera, "secreto.txt")) {
		t.Fatal("lo de fuera no debe pasar")
	}
}
