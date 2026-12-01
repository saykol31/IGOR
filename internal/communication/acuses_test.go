package communication

import (
	"os"
	"path/filepath"
	"testing"
)

const bancoPrueba = `# comentario del banco
[recibo]
¡Sí, amo! [L — Igor 2008]
Enseguida, mi señor. [R]
A sus órdenes, mi señor. [R]

[peligro]
¡No, amo! ¡El cohete va a...! [L — Igor 2008, solo ante peligro]
`

func escribirBanco(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "acuses_igor.txt")
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// El banco se lee por secciones y las marcas de procedencia se
// cortan: lo que Igor dice nunca lleva el [L ...] detrás.
func TestBancoAcusesLeeYCortaMarcas(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, bancoPrueba))
	if b == nil {
		t.Fatal("el banco de prueba debe cargar")
	}
	if b.Total() != 4 {
		t.Fatalf("4 frases en total: %d", b.Total())
	}
	if frase := b.Decir("peligro"); frase != "¡No, amo! ¡El cohete va a...!" {
		t.Fatalf("la frase sale sin marca: %q", frase)
	}
	if frase := b.Decir("no-existe"); frase != "" {
		t.Fatalf("sección desconocida, cadena vacía: %q", frase)
	}
}

// La rotación nunca repite la última frase dicha de la sección.
func TestBancoAcusesNoRepiteLaUltima(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, bancoPrueba))
	anterior := ""
	for i := 0; i < 100; i++ {
		frase := b.Decir("recibo")
		if frase == "" {
			t.Fatal("recibo no puede salir vacío")
		}
		if frase == anterior {
			t.Fatalf("repitió la última: %q", frase)
		}
		anterior = frase
	}
}

// Sin archivo no hay banco, y el banco nil se comporta: Decir
// devuelve vacío y Total cero, para que el enrutador siga sin
// acuse como si el patrón no existiera.
func TestBancoAcusesAusente(t *testing.T) {
	if b := CargarBancoAcuses(filepath.Join(t.TempDir(), "no-esta.txt")); b != nil {
		t.Fatal("sin archivo, banco nil")
	}
	var b *BancoAcuses
	if b.Decir("recibo") != "" || b.Total() != 0 {
		t.Fatal("el banco nil calla y cuenta cero")
	}
}
