package remote

import (
	"strings"
	"testing"

	"igor/internal/contrato"
)

func TestNombreCensoValido(t *testing.T) {
	buenos := []string{
		"censo-20261201-235500.json",
		"censo-20270115-090000.json",
	}
	for _, n := range buenos {
		if !NombreCensoValido(n) {
			t.Errorf("debía valer: %s", n)
		}
	}
	malos := []string{
		"censo-20261201-235500-detalle.txt", // el detalle no es censo
		"inventario-20261201-235500.json",   // otro prefijo
		"censo-2026120-235500.json",         // cuerpo corto
		"censo-20261201_235500.json",        // sin el guion
		"censo-2026120a-235500.json",        // letra en la fecha
		"censo-20261201-235500.json ",       // espacio final
		"../censo-20261201-235500.json",     // con camino
	}
	for _, n := range malos {
		if NombreCensoValido(n) {
			t.Errorf("no debía valer: %s", n)
		}
	}
}

func TestNombreCensoDesdeFecha(t *testing.T) {
	n := NombreCenso("2026-12-01T23:55:00-06:00")
	if n != "censo-20261201-235500.json" {
		t.Errorf("nombre = %s", n)
	}
	if !NombreCensoValido(n) {
		t.Errorf("el nombre generado no pasa su propia lista blanca: %s", n)
	}
}

func TestResumenCenso(t *testing.T) {
	censo := contrato.CensoRed{
		Fecha:    "2026-12-01T23:55:00-06:00",
		Maquina:  "OMV",
		Interfaz: "enp8s0",
		Red:      "192.168.1.0/24",
		Propia:   "192.168.1.72",
		Total:    2,
		Dispositivos: []contrato.DispositivoRed{
			{IP: "192.168.1.77", MAC: "d8:bb:c1:ac:7a:cb", Nombre: "mx", Estado: "REACHABLE"},
			{IP: "192.168.1.254", MAC: "e0:22:02:29:84:11", Estado: "REACHABLE"},
		},
	}
	r := ResumenCenso(censo)
	for _, pedazo := range []string{
		"Dispositivos que respondieron: 2",
		"192.168.1.254 — MAC e0:22:02:29:84:11",
		"192.168.1.77 — MAC d8:bb:c1:ac:7a:cb — mx",
	} {
		if !strings.Contains(r, pedazo) {
			t.Errorf("el resumen no contiene %q:\n%s", pedazo, r)
		}
	}
}
