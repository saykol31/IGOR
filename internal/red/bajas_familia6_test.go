package red

import (
	"testing"

	"igor/internal/contrato"
)

// Familia 6 (bajas, repasada 2026-12-15): la red.

// La MAC se valida: basura tras «lladdr» no entra al censo.
func TestInterpretarVecinosValidaMAC(t *testing.T) {
	salida := "192.168.1.9 dev eth0 lladdr basura REACHABLE\n" +
		"192.168.1.10 dev eth0 lladdr zz:bb:cc:dd:ee:10 REACHABLE\n" +
		"192.168.1.11 dev eth0 lladdr aa:bb:cc REACHABLE\n" +
		"192.168.1.12 dev eth0 lladdr aa:bb:cc:dd:ee:12 REACHABLE\n"
	disp := InterpretarVecinos(salida)
	if len(disp) != 1 || disp[0].IP != "192.168.1.12" {
		t.Fatalf("solo la MAC válida debió entrar: %+v", disp)
	}
}

// Una IPv4-mapped (::ffff:a.b.c.d) es el mismo dispositivo que su
// IPv4: entra normalizada y no duplica en el censo.
func TestInterpretarVecinosIPv4Mapped(t *testing.T) {
	salida := "::ffff:192.168.1.5 dev eth0 lladdr aa:bb:cc:dd:ee:05 REACHABLE\n" +
		"192.168.1.5 dev eth0 lladdr aa:bb:cc:dd:ee:05 REACHABLE\n" +
		"::ffff:192.168.1.6 dev eth0 lladdr aa:bb:cc:dd:ee:06 REACHABLE\n"
	disp := InterpretarVecinos(salida)
	if len(disp) != 2 {
		t.Fatalf("la mapped duplicó dispositivo: %+v", disp)
	}
	if disp[0].IP != "192.168.1.5" || disp[1].IP != "192.168.1.6" {
		t.Fatalf("la mapped no se normalizó a IPv4: %+v", disp)
	}
}

// Ordenar no paniquea con IP inválida o IPv6: las IPv4 válidas
// van primero en orden numérico y el resto detrás, por texto.
func TestOrdenarConIPInvalidaNoPaniquea(t *testing.T) {
	disp := []contrato.DispositivoRed{
		{IP: "basura"}, {IP: "192.168.1.9"}, {IP: ""},
		{IP: "::1"}, {IP: "192.168.1.2"}, {IP: "999.1.1.1"},
	}
	Ordenar(disp) // no debe paniquear
	quiero := []string{"192.168.1.2", "192.168.1.9", "", "999.1.1.1", "::1", "basura"}
	for i, ip := range quiero {
		if disp[i].IP != ip {
			t.Fatalf("orden[%d] = %q, quiero %q (todo: %+v)", i, disp[i].IP, ip, disp)
		}
	}
	// ArmarCenso pasa por Ordenar: tampoco paniquea.
	c := ArmarCenso("2026-12-15", "MSI", "eth0", "192.168.1.0/24",
		"192.168.1.72", []contrato.DispositivoRed{{IP: "no-es-ip"}})
	if c.Total != 1 {
		t.Fatalf("censo con IP inválida: %+v", c)
	}
}
