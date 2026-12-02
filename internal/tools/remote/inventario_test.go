package remote

import (
	"strings"
	"testing"

	"igor/internal/contrato"
)

func TestNombreInventarioValido(t *testing.T) {
	buenos := []string{
		"inventario-20261201-180000.json",
		NombreInventario("2026-12-01T18:00:00-06:00"),
	}
	for _, n := range buenos {
		if !NombreInventarioValido(n) {
			t.Errorf("NombreInventarioValido(%q) = false, quiero true", n)
		}
	}
	malos := []string{
		"inventario-20261201-180000-detalle.txt", // el detalle no es del brazo
		"instantanea-20261201-180000.json",       // otro prefijo
		"inventario-2026120-1180000.json",        // el guion fuera de sitio
		"inventario-20261201-180000.json; rm -rf /",
		"inventario-20261201-18000a.json",
		"../inventario-20261201-180000.json",
		"",
	}
	for _, n := range malos {
		if NombreInventarioValido(n) {
			t.Errorf("NombreInventarioValido(%q) = true, quiero false", n)
		}
	}
}

func TestResumenInventarioNombraLoQueQuedo(t *testing.T) {
	inv := contrato.InventarioFotos{
		Fecha: "2026-12-01T18:00:00-06:00", Maquina: "OMV",
		Registradas: 6200, EnDisco: 10905, Huerfanas: 4705,
		Duplicadas: 3000, Unicas: 1690, Raras: 15, PorClasificar: 800,
		Clases:  []contrato.ConteoClase{{Clase: "familia", Cantidad: 4913}},
		Detalle: "inventario-20261201-180000-detalle.txt",
	}
	s := ResumenInventario(inv)
	for _, pedazo := range []string{"6200", "4705", "Únicas", "trash, solo con tu orden", "familia"} {
		if !strings.Contains(s, pedazo) {
			t.Errorf("el resumen no contiene %q:\n%s", pedazo, s)
		}
	}
}
