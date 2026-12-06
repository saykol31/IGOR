package remote

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Los datos de la corriente por el brazo (2026-12-05):
// el brazo lee la copia que el recolector deja en la
// carpeta de instantáneas, con sus bytes intactos.
func TestLeerDatosCorriente(t *testing.T) {
	dir := t.TempDir()
	contenido := "1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002\n"
	if err := os.WriteFile(filepath.Join(dir, NombreDatosCorriente), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{Local: true, DirInstantaneas: dir}
	datos, err := b.LeerDatosCorriente(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if string(datos) != contenido {
		t.Fatalf("los bytes del CSV, tal cual: %q", datos)
	}
}

func TestLeerDatosCorrienteSinCopia(t *testing.T) {
	b := &Brazo{Local: true, DirInstantaneas: t.TempDir()}
	if _, err := b.LeerDatosCorriente(context.Background()); err == nil {
		t.Fatal("sin copia, la lectura debe fallar")
	}
}
