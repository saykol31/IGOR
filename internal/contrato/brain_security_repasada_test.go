package contrato

import "testing"

// Rebanada 4 de medias de la repasada (2026-12-15): «..» y
// «.» no son nombres de archivo; el contrato los rechaza.
func TestContratoRechazaPuntoYPuntoPunto(t *testing.T) {
	base := IngresoFotos{Fecha: "2026-12-15T10:00:00-06:00", Maquina: "legion",
		Inventario: "inventario.json", Intentadas: 1, Subidas: 1}
	for _, nombre := range []string{"..", "."} {
		mal := base
		mal.Detalle = nombre
		if mal.Validar() == nil {
			t.Errorf("IngresoFotos con Detalle %q validó", nombre)
		}
		mal = base
		mal.Inventario = nombre
		if mal.Validar() == nil {
			t.Errorf("IngresoFotos con Inventario %q validó", nombre)
		}
		inv := InventarioFotos{Fecha: base.Fecha, Maquina: "legion", Detalle: nombre,
			Registradas: 1, EnDisco: 1, PorClasificar: 1}
		if inv.Validar() == nil {
			t.Errorf("InventarioFotos con Detalle %q validó", nombre)
		}
	}
	// El detalle vacío sigue siendo opcional.
	if err := base.Validar(); err != nil {
		t.Fatalf("detalle vacío debe seguir válido: %v", err)
	}
}
