package main

import (
	"os"
	"path/filepath"
	"testing"

	"igor/internal/tools/remote"
)

// El modo contador del recolector: copia fiel del CSV
// de la corriente a la carpeta de instantáneas, con el
// nombre que el brazo busca (2026-12-05).
func TestCorrerContadorCopiaElCSV(t *testing.T) {
	dir := t.TempDir()
	fuente := filepath.Join(dir, "DailyData.csv")
	contenido := "1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002\n"
	if err := os.WriteFile(fuente, []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
	salida := filepath.Join(dir, "instantaneas")
	if err := correrContador(salida, fuente); err != nil {
		t.Fatal(err)
	}
	copia, err := os.ReadFile(filepath.Join(salida, remote.NombreDatosCorriente))
	if err != nil {
		t.Fatal(err)
	}
	if string(copia) != contenido {
		t.Fatalf("copia fiel, byte a byte: %q", copia)
	}
}

func TestCorrerContadorSinFuente(t *testing.T) {
	if err := correrContador(t.TempDir(), filepath.Join(t.TempDir(), "no-esta.csv")); err == nil {
		t.Fatal("sin fuente, la corrida debe fallar")
	}
}
