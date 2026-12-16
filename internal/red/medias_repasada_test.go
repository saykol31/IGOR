package red

import "testing"

// Medias repasada: STALE/DELAY/PROBE no prueban respuesta al
// barrido; solo REACHABLE (o PERMANENT) entra al censo.
func TestInterpretarVecinosSoloConfirmados(t *testing.T) {
	salida := "192.168.1.9 dev eth0 lladdr aa:bb:cc:dd:ee:09 STALE\n" +
		"192.168.1.10 dev eth0 lladdr aa:bb:cc:dd:ee:10 DELAY\n" +
		"192.168.1.11 dev eth0 lladdr aa:bb:cc:dd:ee:11 PROBE\n" +
		"192.168.1.12 dev eth0 lladdr aa:bb:cc:dd:ee:12 REACHABLE\n"
	disp := InterpretarVecinos(salida)
	if len(disp) != 1 || disp[0].IP != "192.168.1.12" {
		t.Fatalf("solo el confirmado debió entrar: %+v", disp)
	}
}
