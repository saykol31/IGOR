package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// Bajas familia 7 (zona C): LeerDatosCorriente local leía el
// CSV con io.ReadAll sin tope; el camino remoto ya topa a
// 16 MiB (topeSalidaRemota) y los partes locales también.
// Pasado el techo, error declarado; en el techo exacto, pasa.
func TestBajasFamilia7CorrienteLocalConTecho(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, NombreDatosCorriente)
	if err := os.WriteFile(ruta, []byte(strings.Repeat("x", (16<<20)+1)), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{Local: true, DirInstantaneas: dir}
	datos, err := b.LeerDatosCorriente(context.Background())
	if err == nil || !strings.Contains(err.Error(), "techo") {
		t.Fatalf("CSV pasado de techo: %d bytes, err=%v; quiero error de techo", len(datos), err)
	}
	if len(datos) != 0 {
		t.Fatalf("pasado el techo no se entrega CSV parcial: %d bytes", len(datos))
	}

	if err := os.WriteFile(ruta, []byte(strings.Repeat("x", 16<<20)), 0o644); err != nil {
		t.Fatal(err)
	}
	datos, err = b.LeerDatosCorriente(context.Background())
	if err != nil || len(datos) != 16<<20 {
		t.Fatalf("CSV en el techo exacto: %d bytes, err=%v", len(datos), err)
	}
}

// Un FIFO en el lugar del CSV no debe bloquear la lectura:
// lo no regular es error declarado, sin abrir bloqueando.
func TestBajasFamilia7CorrienteLocalFIFORechazado(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(filepath.Join(dir, NombreDatosCorriente), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{Local: true, DirInstantaneas: dir}
	hecho := make(chan error, 1)
	go func() {
		_, err := b.LeerDatosCorriente(context.Background())
		hecho <- err
	}()
	select {
	case err := <-hecho:
		if err == nil {
			t.Fatal("un FIFO como CSV debe dar error declarado")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("LeerDatosCorriente se bloqueó abriendo el FIFO")
	}
}
