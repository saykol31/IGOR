package communication

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOutboxRutaRaraYPermisos(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "salida ?#%")
	ruta := filepath.Join(dir, "outbox.db")
	o, err := AbrirOutbox(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Cerrar()
	info, err := os.Stat(dir)
	if err != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("directorio de la outbox: %v %v", info, err)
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
}
