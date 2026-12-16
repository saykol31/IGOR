package remote

import (
	"strings"
	"testing"
)

// Corte por servicio 1 — el servidor mismo: la línea HOST del
// pulso abre la lista con omv activo y su tiempo encendida; sin
// línea HOST, la lista sale como antes, sin inventar al servidor.
func TestInterpretarServiciosConServidor(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nHOST|165461.55|1.08\n"
	lista := interpretarServicios(salida)
	if len(lista) != 10 || lista[0].Nombre != "omv" {
		t.Fatalf("omv abre la lista: %+v", lista)
	}
	if lista[0].Estado != "activo" {
		t.Fatalf("omv activo: %+v", lista[0])
	}
	if !strings.Contains(lista[0].Detalle, "1 día 21 h") || !strings.Contains(lista[0].Detalle, "carga 1.08") {
		t.Fatalf("el detalle dice el tiempo y la carga: %q", lista[0].Detalle)
	}
	sinHost := interpretarServicios("UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\n")
	if len(sinHost) != 9 || sinHost[0].Nombre != "docker" {
		t.Fatalf("sin línea HOST no hay omv: %+v", sinHost)
	}
}

func TestDuracionEncendida(t *testing.T) {
	casos := map[float64]string{
		165461: "1 día 21 h",
		200000: "2 días 7 h",
		9000:   "2 h 30 min",
		1500:   "25 min",
	}
	for segundos, quiere := range casos {
		if got := duracionEncendida(segundos); got != quiere {
			t.Fatalf("%v segundos: %q, quiero %q", segundos, got, quiere)
		}
	}
}
