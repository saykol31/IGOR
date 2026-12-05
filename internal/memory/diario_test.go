package memory

import (
	"context"
	"path/filepath"
	"testing"
)

// X: el diario nace encadenado, la verificación lo
// encuentra intacto, y una edición posterior — del
// contenido o de un eslabón — rompe la cadena en la fila
// exacta. Las filas anteriores a la cadena no la estorban.
func TestDiarioEncadenado(t *testing.T) {
	a, err := Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer a.Cerrar()
	ctx := context.Background()

	// Una fila vieja, sin huella: fuera de la cadena.
	if _, err := a.DB().ExecContext(ctx,
		`INSERT INTO operations (tool, action, authorized, result, created_at) VALUES ('vieja', 'antes de X', 0, 'ok', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	for _, op := range [][3]string{
		{"remoto.servicios", "leer", "bien"},
		{"archivos.buscar", "buscar", "3 hallados"},
		{"remoto.servicios", "leer", "bien"},
	} {
		if err := a.RegistrarOperacion(ctx, op[0], op[1], true, op[2]); err != nil {
			t.Fatal(err)
		}
	}
	v, err := a.VerificarDiario(ctx)
	if err != nil || !v.Intacto || v.Encadenadas != 3 {
		t.Fatalf("la cadena debía estar intacta con 3 asientos: %+v, %v", v, err)
	}

	// Editar el contenido de la segunda encadenada rompe en ella.
	var idSegunda int64
	if err := a.DB().QueryRowContext(ctx,
		`SELECT id FROM operations WHERE huella != '' ORDER BY id LIMIT 1 OFFSET 1`).Scan(&idSegunda); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB().ExecContext(ctx,
		`UPDATE operations SET result = 'editado a mano' WHERE id = ?`, idSegunda); err != nil {
		t.Fatal(err)
	}
	v, err = a.VerificarDiario(ctx)
	if err != nil || v.Intacto || v.RotaEn != idSegunda {
		t.Fatalf("la edición debía romper en la fila %d: %+v, %v", idSegunda, v, err)
	}
}
