package utilidades

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestAgregarDurableAprietaPreexistente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "x.jsonl")
	if err := os.WriteFile(ruta, []byte("viejo\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o666); err != nil {
		t.Fatal(err)
	}
	if err := AgregarDurable(ruta, []byte("nuevo"), 0o640); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(ruta)
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("quedó %o, quiero 640", info.Mode().Perm())
	}
}

func TestEscribirAtomicoConservaPermisoEstrechoYAtributos(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "parte.json")
	if err := os.WriteFile(ruta, []byte("viejo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o600); err != nil {
		t.Fatal(err)
	}
	conAtributo := unix.Setxattr(ruta, "user.igor_prueba", []byte("casa"), 0) == nil
	if err := EscribirAtomico(ruta, []byte("nuevo"), 0o640); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(ruta)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("ensanchó el permiso: %o, quiero 600", info.Mode().Perm())
	}
	if conAtributo {
		buf := make([]byte, 16)
		n, err := unix.Getxattr(ruta, "user.igor_prueba", buf)
		if err != nil || string(buf[:n]) != "casa" {
			t.Fatalf("atributo extendido perdido: %q %v", buf[:n], err)
		}
	}
}

func TestAsegurarDirectorioPrivado(t *testing.T) {
	base := t.TempDir()
	nuevo := filepath.Join(base, "nuevo")
	if err := AsegurarDirectorioPrivado(nuevo); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(nuevo); info.Mode().Perm() != 0o750 {
		t.Fatalf("nuevo quedó %o, quiero 750", info.Mode().Perm())
	}
	viejo := filepath.Join(base, "viejo")
	if err := os.Mkdir(viejo, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(viejo, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := AsegurarDirectorioPrivado(viejo); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(viejo); info.Mode().Perm() != 0o750 {
		t.Fatalf("viejo quedó %o, quiero 750", info.Mode().Perm())
	}
	enlace := filepath.Join(base, "enlace")
	if err := os.Symlink(nuevo, enlace); err != nil {
		t.Fatal(err)
	}
	if err := AsegurarDirectorioPrivado(enlace); err == nil {
		t.Fatal("un enlace simbólico no es directorio privado")
	}
}

func TestDSNSQLiteEscapaLaRuta(t *testing.T) {
	dsn := DSNSQLite("/tmp/datos ?#%/igor.db?mode=ro", nil)
	if strings.Contains(dsn, "?mode=ro") || strings.Contains(dsn, " ") || strings.Contains(dsn, "#") {
		t.Fatalf("DSN sin escapar: %q", dsn)
	}
	dsn = DSNSQLite("/tmp/igor.db", url.Values{"mode": {"ro"}})
	if !strings.HasSuffix(dsn, "?mode=ro") {
		t.Fatalf("DSN de solo lectura: %q", dsn)
	}
}

func TestSanearUnaLinea(t *testing.T) {
	got := SanearUnaLinea("uno\ndos\rtres\x1b[31mrojo\x1b[0m\x07")
	if strings.ContainsAny(got, "\n\r\x1b\x07") {
		t.Fatalf("quedan controles: %q", got)
	}
	if !strings.Contains(got, `\n`) || !strings.Contains(got, "rojo") {
		t.Fatalf("saneo ilegible: %q", got)
	}
}

func TestUnirURLBase(t *testing.T) {
	got, err := UnirURLBase("http://127.0.0.1:8096/jellyfin/", "/Items?ParentId=a%26b")
	if err != nil || got != "http://127.0.0.1:8096/jellyfin/Items?ParentId=a%26b" {
		t.Fatalf("unión: %q %v", got, err)
	}
	for _, base := range []string{
		"http://usuario:clave@127.0.0.1:8096",
		"http://127.0.0.1:8096/?x=1",
		"http://127.0.0.1:8096/#frag",
		"ftp://127.0.0.1",
		"127.0.0.1:8096",
	} {
		if _, err := UnirURLBase(base, "/health"); err == nil {
			t.Errorf("base aceptada debiendo fallar: %q", base)
		}
	}
	if _, err := UnirURLBase("http://127.0.0.1", "health"); err == nil {
		t.Error("ruta sin barra inicial aceptada")
	}
}

func TestValidarValorCabecera(t *testing.T) {
	if err := ValidarValorCabecera("llave-normal_123"); err != nil {
		t.Fatal(err)
	}
	for _, mala := range []string{"", "a\r\nX-Inyectada: 1", "a\nb", "a\x00b", " con-espacio"} {
		if err := ValidarValorCabecera(mala); err == nil {
			t.Errorf("cabecera aceptada debiendo fallar: %q", mala)
		}
	}
}
