package memory

import (
	"context"
	"path/filepath"
	"testing"
)

// El parte vigente: se fija, se lee, y el siguiente pisa
// al anterior — un solo estado por clave.
func TestEstadoSeFijaYPisa(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	ctx := context.Background()
	if s, err := a.Estado(ctx, "fotos"); err != nil || s != "" {
		t.Fatalf("sin parte debe ser vacío: %q, %v", s, err)
	}
	if err := a.FijarEstado(ctx, "fotos", "parte uno"); err != nil {
		t.Fatal(err)
	}
	if err := a.FijarEstado(ctx, "fotos", "parte dos"); err != nil {
		t.Fatal(err)
	}
	s, err := a.Estado(ctx, "fotos")
	if err != nil {
		t.Fatal(err)
	}
	if s != "parte dos" {
		t.Fatalf("el parte vigente debe ser el último fijado: %q", s)
	}
}

// Edad del dato: refijar el mismo texto no rejuvenece.
func TestRefijarMismoParteNoRejuvenece(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	ctx := context.Background()
	if err := a.FijarEstado(ctx, "censo", "parte viejo"); err != nil {
		t.Fatal(err)
	}
	if _, err := a.db.Exec(`UPDATE estados SET actualizado='2026-11-15T12:00:00Z' WHERE clave='censo'`); err != nil {
		t.Fatal(err)
	}
	if err := a.FijarEstado(ctx, "censo", "parte viejo"); err != nil {
		t.Fatal(err)
	}
	edades, err := a.EdadesDeEstados(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if edades["censo"].Year() != 2026 || edades["censo"].Month() != 11 {
		t.Fatalf("refijar rejuveneció: %v", edades["censo"])
	}
	if err := a.FijarEstado(ctx, "censo", "parte nuevo"); err != nil {
		t.Fatal(err)
	}
	edades, _ = a.EdadesDeEstados(ctx)
	if edades["censo"].Month() == 11 && edades["censo"].Year() == 2026 {
		t.Fatalf("dato nuevo debe refrescar: %v", edades["censo"])
	}
}
