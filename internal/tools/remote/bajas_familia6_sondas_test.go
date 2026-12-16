package remote

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Bajas familia 6: las sondas shell corridas de verdad contra
// buzones de mentira, no solo leídas como texto.

func correrSonda(t *testing.T, sonda string) string {
	t.Helper()
	salida, err := exec.Command("sh", "-c", sonda).Output()
	if err != nil {
		t.Fatalf("la sonda no corrió: %v", err)
	}
	return string(salida)
}

func TestF6SondaRemitentesNoLeeElCuerpo(t *testing.T) {
	dir := t.TempDir()
	cur := filepath.Join(dir, "cur")
	if err := os.MkdirAll(cur, 0o755); err != nil {
		t.Fatal(err)
	}
	correos := map[string]string{
		"a": "From: Alguien <a@ejemplo.com>\nSubject: Hola\n\nFrom: Falso <falso@cuerpo.example>\n",
		"b": "Subject: Sin remitente\n\nFrom: Falso <falso@cuerpo.example>\n",
		"c": "From: Largo\n <c@doblado.example>\nSubject: Hola\n\ncuerpo\n",
	}
	for nombre, contenido := range correos {
		if err := os.WriteFile(filepath.Join(cur, nombre), []byte(contenido), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sonda := strings.Replace(SondaRemitentes,
		"/appdata/poste/domains/penabarro.com/*/Maildir/cur", cur, 1)
	sonda = strings.Replace(sonda,
		"/appdata/poste/domains/penabarro.com/*/Maildir/new", filepath.Join(dir, "new"), 1)
	salida := correrSonda(t, sonda)
	cuentas := interpretarRemitentes(salida)
	if cuentas["ejemplo.com"] != 1 || cuentas["doblado.example"] != 1 ||
		cuentas["cuerpo.example"] != 0 || len(cuentas) != 2 {
		t.Fatalf("remitentes desde el cuerpo o cabecera perdida: salida %q cuentas %v", salida, cuentas)
	}
}

func TestF6SondaCorreoSinBuzonesNoInventaFantasma(t *testing.T) {
	dir := t.TempDir()
	sonda := strings.Replace(SondaCorreo,
		"/appdata/poste/domains/penabarro.com/*/Maildir", filepath.Join(dir, "*", "Maildir"), 1)
	if salida := correrSonda(t, sonda); strings.Contains(salida, "BUZON|") {
		t.Fatalf("glob sin casar inventó un buzón: %q", salida)
	}
	// Con un buzón real cuenta ese y solo ese.
	for _, sub := range []string{"cur", "new"} {
		if err := os.MkdirAll(filepath.Join(dir, "ezekiel", "Maildir", sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "ezekiel", "Maildir", "new", "1"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	salida := correrSonda(t, sonda)
	lista, err := interpretarCorreo(salida)
	if err != nil || len(lista) != 1 || lista[0].Usuario != "ezekiel" ||
		lista[0].Total != 1 || lista[0].SinLeer != 1 {
		t.Fatalf("cuenta real: %q %v %v", salida, lista, err)
	}
}
