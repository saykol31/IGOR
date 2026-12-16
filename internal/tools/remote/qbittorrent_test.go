package remote

import "testing"

// Corte por servicio 6 — las descargas: qbittorrent vive en la
// red de gluetun; el servicio es los dos en pie, el túnel
// saliendo por Proton y el panel contestando.
var piezasDescargas = []string{
	"qbittorrent|running",
	"gluetun|running",
	"VPN|healthy",
	"TUNEL|95.173.217.40",
	"PANEL|200",
}

func TestComponerQbittorrent(t *testing.T) {
	s := componerQbittorrent(piezasDescargas)
	if s.Estado != "activo" || s.Detalle != "túnel en pie · sale por 95.173.217.40 · panel en el 8085" {
		t.Fatalf("todo en pie: %+v", s)
	}
	sinQbit := []string{"qbittorrent|exited", "gluetun|running", "VPN|healthy", "TUNEL|95.173.217.40", "PANEL|200"}
	s = componerQbittorrent(sinQbit)
	if s.Estado != "caido" {
		t.Fatalf("qbittorrent parado: caído: %+v", s)
	}
	sinGluetun := []string{"qbittorrent|running", "TUNEL|95.173.217.40", "PANEL|200"}
	s = componerQbittorrent(sinGluetun)
	if s.Estado != "desconocido" {
		t.Fatalf("sin contenedor gluetun: desconocido: %+v", s)
	}
	gluetunCaido := []string{"qbittorrent|running", "gluetun|exited", "PANEL|000"}
	s = componerQbittorrent(gluetunCaido)
	if s.Estado != "caido" || s.Detalle != "gluetun caído: sin túnel no hay descargas" {
		t.Fatalf("sin túnel no hay descargas: %+v", s)
	}
	sinTunel := []string{"qbittorrent|running", "gluetun|running", "VPN|healthy", "PANEL|200"}
	s = componerQbittorrent(sinTunel)
	if s.Estado != "desconocido" {
		t.Fatalf("el túnel no contesta: desconocido: %+v", s)
	}
	sinPanel := []string{"qbittorrent|running", "gluetun|running", "VPN|healthy", "TUNEL|95.173.217.40", "PANEL|000"}
	s = componerQbittorrent(sinPanel)
	if s.Estado != "desconocido" {
		t.Fatalf("el panel no contesta: desconocido: %+v", s)
	}
}

func TestInterpretarServiciosDescargasCompuestas(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nqbittorrent|running\ngluetun|running\nVPN|healthy\nTUNEL|95.173.217.40\nPANEL|200\n"
	lista := interpretarServicios(salida)
	for _, s := range lista {
		if s.Nombre == "qbittorrent" {
			if s.Estado != "activo" {
				t.Fatalf("las descargas activas en la lista: %+v", s)
			}
			return
		}
	}
	t.Fatal("qbittorrent está en la lista")
}
