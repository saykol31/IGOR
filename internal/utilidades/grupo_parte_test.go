package utilidades

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// El recolector corre como root en la Legion y deja el
// parte 640 para que el brazo (cuenta igor) lo lea: el
// grupo del archivo tiene que ser el del directorio de
// salida, no el del escritor ni el del archivo viejo.
func TestEscribirAtomicoConGrupo(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "parte.json")
	if err := os.WriteFile(ruta, []byte("viejo"), 0o644); err != nil {
		t.Fatal(err)
	}
	// 100 = users: hatch pertenece; en la Legion el grupo
	// de salida es igor y root puede asignarlo.
	if err := EscribirAtomicoConGrupo(ruta, []byte("nuevo"), 0o640, 100); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	st := info.Sys().(*syscall.Stat_t)
	if st.Gid != 100 {
		t.Fatalf("grupo %d, quiero 100 (el de salida)", st.Gid)
	}
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("permiso %o, quiero 640", info.Mode().Perm())
	}
	crudo, _ := os.ReadFile(ruta)
	if string(crudo) != "nuevo" {
		t.Fatalf("contenido %q", crudo)
	}
}

func TestEscribirAtomicoConGrupoImposibleNoTocaElViejo(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root puede asignar cualquier grupo")
	}
	dir := t.TempDir()
	ruta := filepath.Join(dir, "parte.json")
	if err := os.WriteFile(ruta, []byte("viejo"), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := EscribirAtomicoConGrupo(ruta, []byte("nuevo"), 0o640, 0); err == nil {
		t.Fatal("grupo imposible sin error")
	}
	crudo, _ := os.ReadFile(ruta)
	if string(crudo) != "viejo" {
		t.Fatalf("el viejo se tocó: %q", crudo)
	}
}
