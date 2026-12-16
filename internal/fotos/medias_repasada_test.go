package fotos

import "testing"

// Medias repasada: una huérfana sin hash no es única demostrada:
// no entra en la lista que el ingreso sube.
func TestArmarSinHashNoEsUnica(t *testing.T) {
	inv, listas := Armar("2026-12-15T12:00:00Z", "prueba", "detalle.txt", nil,
		[]Archivo{{Ruta: "sin_hash.jpg", Bytes: 10}, {Ruta: "unica.jpg", Bytes: 20}},
		map[string]string{"unica.jpg": "abc"})
	if inv.Unicas != 1 || len(listas.Unicas) != 1 || listas.Unicas[0] != "unica.jpg" {
		t.Fatalf("sin hash no debió contar única: inv=%+v listas=%+v", inv, listas)
	}
	if inv.SinHash != 1 || inv.SinHashBytes != 10 || len(listas.SinHash) != 1 {
		t.Fatalf("sin hash debió contar en su clase: inv=%+v listas=%+v", inv, listas)
	}
	if err := inv.Validar(); err != nil {
		t.Fatalf("inventario con sin-hash debió validar: %v", err)
	}
}
