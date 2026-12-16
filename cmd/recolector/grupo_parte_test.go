package main

import (
	"context"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"igor/internal/tools/remote"
)

// La instantánea de servicios nace para que el brazo la
// lea: grupo del directorio de salida y 640. Con grupo
// root y 640 el brazo igor@omv queda fuera y /salud
// declara todo desconocido (campo 2026-12-15).
func TestCorrerServiciosParteConGrupoDeSalida(t *testing.T) {
	original := sondaServicios
	sondaServicios = func(ctx context.Context) (string, error) {
		return "UNIDAD|docker|active\nUNIDAD|smbd|active\n", nil
	}
	defer func() { sondaServicios = original }()

	dir := t.TempDir()
	if err := os.Chown(dir, -1, 100); err != nil {
		t.Skipf("sin grupo users asignable: %v", err)
	}
	if err := correrServicios(dir); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, remote.NombreServiciosVigente))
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
}
