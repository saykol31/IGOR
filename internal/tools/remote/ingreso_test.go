package remote

import (
	"strings"
	"testing"

	"igor/internal/contrato"
)

func TestNombreIngresoValido(t *testing.T) {
	if !NombreIngresoValido("ingreso-20261201-190000.json") {
		t.Error("el nombre de la casa debe valer")
	}
	if NombreIngresoValido(NombreInventario("2026-12-01T19:00:00-06:00")) {
		t.Error("un inventario no es un ingreso")
	}
	for _, n := range []string{
		"ingreso-20261201-190000-detalle.txt",
		"ingreso-20261201-190000.json; rm -rf /",
		"ingreso-2026120-1190000.json",
		"",
	} {
		if NombreIngresoValido(n) {
			t.Errorf("NombreIngresoValido(%q) = true, quiero false", n)
		}
	}
	if got := NombreIngreso("2026-12-01T19:00:00-06:00"); got != "ingreso-20261201-190000.json" {
		t.Errorf("NombreIngreso = %q", got)
	}
}

func TestResumenIngresoCuenta(t *testing.T) {
	ing := contrato.IngresoFotos{
		Fecha: "2026-12-01T19:00:00-06:00", Inventario: "inventario-20261201-175451.json",
		Intentadas: 4466, Subidas: 4460, YaEstaban: 2, Fallidas: 4,
		Fallos: []contrato.FalloIngreso{{Ruta: "x.jpg", Motivo: "HTTP 500"}},
	}
	s := ResumenIngreso(ing)
	for _, pedazo := range []string{"4466", "4460", "x.jpg", "HTTP 500"} {
		if !strings.Contains(s, pedazo) {
			t.Errorf("el resumen no contiene %q:\n%s", pedazo, s)
		}
	}
}
