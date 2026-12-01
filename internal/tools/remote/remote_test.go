package remote

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R-3: el nombre válido es el que genera la casa, ni uno más.
func TestNombreInstantaneaValido(t *testing.T) {
	generado := NombreInstantanea("2026-11-30T19:15:00Z")
	if generado != "instantanea-20261130-191500.json" {
		t.Fatalf("el generador cambió de forma: %s", generado)
	}
	if !NombreInstantaneaValido(generado) {
		t.Fatal("el nombre que genera la casa debe ser válido")
	}
	// La inyección muere en la lista blanca: metacaracteres,
	// espacios, rutas y formas casi buenas no pasan.
	malos := []string{
		"instantanea-20261130-191500;id.json",
		"instantanea-20261130-191500 $(id).json",
		"instantanea-20261130-191500`.json",
		"../instantanea-20261130-191500.json",
		"instantanea-2026-11-30-191500.json",
		"instantanea-20261130-19150.json",
		"instantanea-2026113O-191500.json",
		"instantanea-20261130-191500.json.bak",
		"otra-20261130-191500.json",
	}
	for _, m := range malos {
		if NombreInstantaneaValido(m) {
			t.Fatalf("nombre que no debía pasar: %q", m)
		}
	}
}

// R-3: la huella manda — sin fijar no hay salida; con otra llave
// en el archivo, tampoco.
func TestVerificarHuella(t *testing.T) {
	llave := []byte("llave-publica-de-prueba")
	suma := sha256.Sum256(llave)
	huella := "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(suma[:]), "=")
	dir := t.TempDir()
	archivo := filepath.Join(dir, "known_hosts")
	linea := "omv ssh-ed25519 " + base64.StdEncoding.EncodeToString(llave) + "\n"
	if err := os.WriteFile(archivo, []byte(linea), 0o600); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{DestinoSSH: "igor@omv", HuellaSSH: huella, ArchivoHosts: archivo}
	if err := b.verificarHuella(); err != nil {
		t.Fatalf("la huella correcta debe pasar: %v", err)
	}
	b.HuellaSSH = "SHA256:otrahuella"
	if err := b.verificarHuella(); err == nil {
		t.Fatal("una huella distinta debe rechazar la conexión")
	}
	b.HuellaSSH = ""
	if err := b.verificarHuella(); err == nil {
		t.Fatal("sin huella fijada no hay SSH")
	}
}
