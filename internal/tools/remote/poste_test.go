package remote

import (
	"testing"

	"igor/internal/contrato"
)

// Corte por servicio 4 — poste: el veredicto cruza el contenedor
// con su chequeo interno de salud y con su saludo SMTP. Correr
// no es servir.
func TestComponerPoste(t *testing.T) {
	corre := contrato.Servicio{Nombre: "poste", Estado: "activo"}
	sano := []string{"HEALTH|healthy", "MAIL|220 mail.penabarro.com ESMTP Haraka ready"}
	s := componerPoste(corre, sano)
	if s.Estado != "activo" || s.Detalle != "sano por dentro · SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {
		t.Fatalf("sano y contestando: %+v", s)
	}
	s = componerPoste(corre, []string{"HEALTH|unhealthy"})
	if s.Estado != "caido" {
		t.Fatalf("su chequeo dice no sano: caído por su propia boca: %+v", s)
	}
	s = componerPoste(corre, []string{"HEALTH|starting"})
	if s.Estado != "desconocido" {
		t.Fatalf("arrancando su chequeo: desconocido: %+v", s)
	}
	s = componerPoste(corre, []string{"MAIL|220 mail.penabarro.com ESMTP Haraka ready"})
	if s.Estado != "activo" || s.Detalle != "SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {
		t.Fatalf("sin chequeo, manda el saludo: %+v", s)
	}
	s = componerPoste(corre, []string{"poste|running"})
	if s.Estado != "desconocido" {
		t.Fatalf("corre y nadie contesta: desconocido: %+v", s)
	}
	caido := contrato.Servicio{Nombre: "poste", Estado: "caido", Detalle: "el contenedor está exited"}
	s = componerPoste(caido, sano)
	if s.Estado != "caido" || s.Detalle != "el contenedor está exited" {
		t.Fatalf("el contenedor caído manda: %+v", s)
	}
}

func TestInterpretarServiciosPosteCruzado(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nHEALTH|healthy\nMAIL|220 mail.penabarro.com ESMTP Haraka ready\n"
	lista := interpretarServicios(salida)
	if lista[2].Nombre != "poste" || lista[2].Estado != "activo" || lista[2].Detalle != "sano por dentro · SMTP: 220 mail.penabarro.com ESMTP Haraka ready" {
		t.Fatalf("poste cruzado en el pulso: %+v", lista[2])
	}
}
