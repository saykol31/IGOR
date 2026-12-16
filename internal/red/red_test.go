package red

import (
	"testing"
)

// La muestra es la forma real de «ip neigh» en la Legion
// la noche del primer censo (2026-12-01): vecinos vivos,
// uno en PROBE, un fallido y la línea IPv6 del propio
// gateway, que no es de este censo.
const muestraVecinos = `192.168.1.64 dev enp8s0 lladdr ce:ec:dc:2a:67:a5 REACHABLE
192.168.1.68 dev enp8s0 lladdr e0:22:02:29:84:1b REACHABLE
192.168.1.69 dev enp8s0 lladdr 40:53:8c:36:0e:fb PROBE
192.168.1.77 dev enp8s0 lladdr d8:bb:c1:ac:7a:cb REACHABLE
192.168.1.99 dev enp8s0 FAILED
192.168.1.100 dev enp8s0 INCOMPLETE
fe80::e222:2ff:fe29:8411 dev enp8s0 lladdr e0:22:02:29:84:11 router STALE
192.168.1.254 dev enp8s0 lladdr e0:22:02:29:84:11 REACHABLE
192.168.1.9 dev enp8s0 lladdr 28:24:c9:d4:e1:69 STALE
`

func TestInterpretarVecinos(t *testing.T) {
	disp := InterpretarVecinos(muestraVecinos)
	// Entran solo los REACHABLE: 64, 68, 77 y 254. Fuera
	// PROBE, STALE, FAILED, INCOMPLETE y la línea IPv6: no
	// prueban respuesta (medias repasada 2026-12-15).
	if len(disp) != 4 {
		t.Fatalf("dispositivos = %d, quiero 4: %+v", len(disp), disp)
	}
	if disp[0].IP != "192.168.1.64" || disp[3].IP != "192.168.1.254" {
		t.Errorf("orden mal: primero %s, último %s", disp[0].IP, disp[3].IP)
	}
	if disp[3].MAC != "e0:22:02:29:84:11" || disp[3].Estado != "REACHABLE" {
		t.Errorf("el gateway salió mal: %+v", disp[3])
	}
}

func TestInterpretarVecinosDuplicadaMejorEstado(t *testing.T) {
	salida := "192.168.1.5 dev eth0 lladdr aa:bb:cc:dd:ee:ff STALE\n" +
		"192.168.1.5 dev eth0 lladdr aa:bb:cc:dd:ee:ff REACHABLE\n"
	disp := InterpretarVecinos(salida)
	if len(disp) != 1 || disp[0].Estado != "REACHABLE" {
		t.Errorf("duplicada mal resuelta: %+v", disp)
	}
}

func TestArmarCenso(t *testing.T) {
	c := ArmarCenso("2026-12-01T23:50:00-06:00", "OMV", "enp8s0",
		"192.168.1.0/24", "192.168.1.72", nil)
	if c.Total != 0 || c.Dispositivos == nil {
		t.Errorf("censo vacío mal armado: %+v", c)
	}
	if c.Red != "192.168.1.0/24" || c.Propia != "192.168.1.72" {
		t.Errorf("cabecera mal: %+v", c)
	}
}
