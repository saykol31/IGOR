package remote

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rebanada 4 medias (2026-12-15): cero inventado.

func TestAptFallidoNoEsCero(t *testing.T) {
	if _, err := interpretarActualizaciones("APT_FALLO|apt-get update salió 100\n"); err == nil {
		t.Fatal("apt fallido se leyó como cero pendientes")
	}
	lista, err := interpretarActualizaciones("PKG|openssl\n")
	if err != nil || len(lista) != 1 {
		t.Fatalf("lista = %v err = %v", lista, err)
	}
	if !strings.Contains(SondaActualizaciones, "APT_FALLO") {
		t.Fatal("la sonda no marca el fallo de apt")
	}
}

func TestSnapshotFechaIlegibleOFuturaDesconocido(t *testing.T) {
	for _, fecha := range []string{"ayer", time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)} {
		dir := t.TempDir()
		contenido := `{"fecha":"` + fecha + `","salida":"UNIDAD|docker|active\nUNIDAD|smbd|active\nAPT|0|0\n"}`
		if err := os.WriteFile(filepath.Join(dir, NombreServiciosVigente), []byte(contenido), 0o600); err != nil {
			t.Fatal(err)
		}
		b := &Brazo{Local: true, DirInstantaneas: dir}
		for _, s := range b.ServiciosRemotos(t.Context()) {
			if s.Estado != "desconocido" {
				t.Fatalf("fecha %q: %s = %s, quiero desconocido", fecha, s.Nombre, s.Estado)
			}
		}
	}
}
