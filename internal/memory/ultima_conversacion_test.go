package memory

import (
	"context"
	"path/filepath"
	"testing"
)

// UltimaConversacion: con dos hilos de la misma clave (el
// caso de cada reinicio), manda el más reciente; con una
// clave desconocida, dice que no hay sin error.
func TestUltimaConversacion(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	defer a.Cerrar()
	ctx := context.Background()
	if _, hay, err := a.UltimaConversacion(ctx, "api|esequiel"); err != nil || hay {
		t.Fatalf("sin conversaciones: hay=%v err=%v", hay, err)
	}
	primera, err := a.NuevaConversacion(ctx, "api|esequiel")
	if err != nil {
		t.Fatalf("primera: %v", err)
	}
	segunda, err := a.NuevaConversacion(ctx, "api|esequiel")
	if err != nil {
		t.Fatalf("segunda: %v", err)
	}
	id, hay, err := a.UltimaConversacion(ctx, "api|esequiel")
	if err != nil || !hay || id != segunda || id == primera {
		t.Fatalf("última = %d (hay %v, err %v); se esperaba %d", id, hay, err, segunda)
	}
}
