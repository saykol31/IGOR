package remote

import "testing"

// Medias de la repasada (2026-12-15): TUNEL| con basura
// punteada no es una IP medida; sin IP válida el servicio
// queda desconocido, no activo «por Proton».
func TestTunelBasuraPunteadaNoEsIP(t *testing.T) {
	for _, linea := range []string{"TUNEL|error.404", "TUNEL|999.1.1.1", "TUNEL|sin.salida"} {
		s := componerQbittorrent([]string{
			"qbittorrent|running", "gluetun|running", "VPN|healthy", linea, "PANEL|200",
		})
		if s.Estado == "activo" {
			t.Errorf("%s pasó como IP medida: %+v", linea, s)
		}
	}
	s := componerQbittorrent([]string{
		"qbittorrent|running", "gluetun|running", "VPN|healthy",
		"TUNEL|95.173.217.40", "PANEL|200",
	})
	if s.Estado != "activo" {
		t.Errorf("IP válida debe seguir activa: %+v", s)
	}
}
