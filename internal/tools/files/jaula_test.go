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

// U: el acceso va por el asa — un enlace relativo que
// intenta escapar de la raíz abierta no se puede abrir por
// ella, y el paseo no ve lo de fuera. Sin el asa, un
// os.Open de la ruta escrita habría servido el secreto.
func TestJaulaSinCarreras(t *testing.T) {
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
	if err := os.Symlink("../fuera/secreto.txt", filepath.Join(raiz, "fuga.txt")); err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	if _, err := acc.Root.Open("fuga.txt"); err == nil {
		t.Fatal("el asa no debe abrir un enlace que escapa de la raíz")
	}
	hallados, err := acc.Buscar("secreto", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(hallados.Rutas) != 0 {
		t.Fatalf("el paseo no debe ver lo de fuera: %v", hallados)
	}
	hallados, err = acc.Buscar("real", 10)
	if err != nil || len(hallados.Rutas) != 1 {
		t.Fatalf("lo real de dentro se encuentra por el asa: %v, %v", hallados, err)
	}
	info, err := acc.Stat()
	if err != nil || !info.IsDir() {
		t.Fatalf("la ficha de la raíz sale por el asa: %v, %v", info, err)
	}
}
