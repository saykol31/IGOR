package remote

import "testing"

// Corte por servicio 3 — Docker: el veredicto cruza la unidad
// dockerd con el motor mismo (docker info). La unidad corriendo
// no basta: el servicio es que el motor conteste.
func TestComponerDocker(t *testing.T) {
	conMotor := []string{"active", "ENGINE|29.10.1|10|10|0"}
	s := componerDocker("activo", "", conMotor)
	if s.Estado != "activo" || s.Detalle != "motor 29.10.1 · 10 contenedores: 10 corriendo" {
		t.Fatalf("motor contestando: %+v", s)
	}
	conParados := []string{"active", "ENGINE|29.10.1|10|9|1"}
	s = componerDocker("activo", "", conParados)
	if s.Estado != "activo" || s.Detalle != "motor 29.10.1 · 10 contenedores: 9 corriendo, 1 parados" {
		t.Fatalf("un parado se cuenta, no tumba al motor: %+v", s)
	}
	s = componerDocker("activo", "", []string{"active", "active"})
	if s.Estado != "desconocido" {
		t.Fatalf("sin respuesta del motor: desconocido: %+v", s)
	}
	s = componerDocker("caido", "la unidad no está activa", conMotor)
	if s.Estado != "caido" || s.Detalle != "la unidad no está activa" {
		t.Fatalf("la unidad manda cuando está caída: %+v", s)
	}
}

func TestInterpretarServiciosDockerCruzado(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nENGINE|29.10.1|10|10|0\n"
	lista := interpretarServicios(salida)
	if lista[0].Nombre != "docker" || lista[0].Estado != "activo" || lista[0].Detalle != "motor 29.10.1 · 10 contenedores: 10 corriendo" {
		t.Fatalf("docker cruzado en el pulso: %+v", lista[0])
	}
}
