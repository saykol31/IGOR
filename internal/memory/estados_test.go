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
