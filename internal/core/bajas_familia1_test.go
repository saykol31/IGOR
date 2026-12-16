package core

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigLocalFlojaSeAprieta(t *testing.T) {
	t.Setenv("IGOR_API_KEY_ESEQUIEL", "")
	t.Setenv("IGOR_API_KEY_CLAUDE", "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	local := filepath.Join(dir, "config.local.json")
	if err := os.WriteFile(local, []byte(`{"api_key_esequiel":"llave-falsa-uno","api_key_claude":"llave-falsa-dos"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(local, 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Cargar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKeyEsequiel == "" || cfg.APIKeyClaude == "" {
		t.Fatal("las llaves debían cargar")
	}
	info, err := os.Stat(local)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("config.local.json quedó %o (%v), quiero 600", info.Mode().Perm(), err)
	}
}

func TestBitacoraNoForjaLineasYAprieta(t *testing.T) {
	dir := t.TempDir()
	logs := filepath.Join(dir, "logs")
	if err := os.MkdirAll(logs, 0o755); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(logs, "igor.log")
	if err := os.WriteFile(ruta, []byte("viejo\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(ruta, 0o666); err != nil {
		t.Fatal(err)
	}
	b, err := AbrirBitacora(dir)
	if err != nil {
		t.Fatal(err)
	}
	b.Evento("trabajo", "empieza «titulo\n2026-01-01 [info] forjado\x1b[31m»")
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSuffix(string(crudo), "\n"), "\n")
	if len(lineas) != 2 {
		t.Fatalf("la forja creó líneas: %q", crudo)
	}
	if strings.Contains(string(crudo), "\x1b") {
		t.Fatalf("ANSI crudo en la bitácora: %q", crudo)
	}
	info, _ := os.Stat(ruta)
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("igor.log quedó %o, quiero 640", info.Mode().Perm())
	}
	info, _ = os.Stat(logs)
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("logs quedó %o, quiero 750", info.Mode().Perm())
	}
}

func TestBitacoraRotaAlPasarElTecho(t *testing.T) {
	dir := t.TempDir()
	b, err := AbrirBitacora(dir)
	if err != nil {
		t.Fatal(err)
	}
	b.limiteRotacion = 200
	for i := 0; i < 20; i++ {
		b.Info("línea de relleno número %d para pasar el techo", i)
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", "igor.log.1")); err != nil {
		t.Fatalf("sin rotación: %v", err)
	}
	info, err := os.Stat(filepath.Join(dir, "logs", "igor.log"))
	if err != nil || info.Size() > 400 {
		t.Fatalf("igor.log sin techo: %v %v", info, err)
	}
}
