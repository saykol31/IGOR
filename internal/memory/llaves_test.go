package memory

import (
	"context"
	"path/filepath"
	"testing"
)

// W: una llave con nombre nace, autentica por su huella,
// se lista y se revoca sin tocar a las demás.
func TestLlavesConNombre(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	ctx := context.Background()
	if err := a.CrearLlave(ctx, "telefono", "esequiel", HuellaLlave("secreta-1")); err != nil {
		t.Fatal(err)
	}
	if err := a.CrearLlave(ctx, "puente", "esequiel", HuellaLlave("secreta-2")); err != nil {
		t.Fatal(err)
	}
	if err := a.CrearLlave(ctx, "telefono", "esequiel", HuellaLlave("otra")); err == nil {
		t.Fatal("dos llaves no comparten nombre")
	}
	l, ok, err := a.LlavePorHuella(ctx, HuellaLlave("secreta-1"))
	if err != nil || !ok || l.Revocada || l.Quien != "esequiel" {
		t.Fatalf("la llave del teléfono debía estar viva: %+v, %v, %v", l, ok, err)
	}
	if _, ok, _ := a.LlavePorHuella(ctx, HuellaLlave("nadie")); ok {
		t.Fatal("una huella desconocida no es una llave")
	}
	existe, err := a.RevocarLlave(ctx, "telefono")
	if err != nil || !existe {
		t.Fatalf("revocar la del teléfono: %v, %v", existe, err)
	}
	l, _, _ = a.LlavePorHuella(ctx, HuellaLlave("secreta-1"))
	if !l.Revocada {
		t.Fatal("la del teléfono debía constar revocada")
	}
	l, _, _ = a.LlavePorHuella(ctx, HuellaLlave("secreta-2"))
	if l.Revocada {
		t.Fatal("la del puente no se entera de la revocación ajena")
	}
	lista, err := a.ListarLlaves(ctx)
	if err != nil || len(lista) != 2 {
		t.Fatalf("la lista cuenta las dos: %v, %v", lista, err)
	}
}
