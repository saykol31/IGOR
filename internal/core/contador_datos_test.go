package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"igor/internal/tools/remote"
)

// La alimentación del contador por el brazo
// (2026-12-05): cada lectura de la vigía trae la copia
// vigente del CSV de la Legion y la deja en la ruta
// local; una traída fallida o ilegible no toca la
// copia que ya había.

func TestSincronizarDatosCorrienteTraeLaCopia(t *testing.T) {
	dir := t.TempDir()
	contenido := "1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002\n"
	if err := os.WriteFile(filepath.Join(dir, remote.NombreDatosCorriente), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	rutaLocal := filepath.Join(t.TempDir(), "datos-corriente.csv")
	brazo := &remote.Brazo{Local: true, DirInstantaneas: dir}
	sincronizarDatosCorriente(context.Background(), brazo, rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != contenido {
		t.Fatalf("la copia local es la de la Legion: %q", leido)
	}
}

func TestSincronizarDatosCorrienteSinCopiaNoToca(t *testing.T) {
	rutaLocal := filepath.Join(t.TempDir(), "datos-corriente.csv")
	anterior := "1008901017166249734100,12/01/2026,12/01/2026 09:00:00,1,2,3\n"
	if err := os.WriteFile(rutaLocal, []byte(anterior), 0o644); err != nil {
		t.Fatal(err)
	}
	brazo := &remote.Brazo{Local: true, DirInstantaneas: t.TempDir()}
	sincronizarDatosCorriente(context.Background(), brazo, rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != anterior {
		t.Fatalf("sin traída, la copia anterior se queda: %q", leido)
	}
}
