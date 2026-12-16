package remote

import "testing"

// Corte por servicio 5 — Immich: un servicio de cuatro piezas.
// Server, postgres y redis lo son; machine learning es la
// búsqueda inteligente y su caída se dice sin tumbar al resto.
var piezasImmich = []string{
	"immich_server|running",
	"immich_postgres|running",
	"immich_machine_learning|running",
	"immich_redis|running",
	"IMMICH|/immich_server|healthy",
	"IMMICH|/immich_postgres|healthy",
	"IMMICH|/immich_machine_learning|healthy",
	"IMMICH|/immich_redis|healthy",
	"PING|{\"res\":\"pong\"}",
}

func TestComponerImmich(t *testing.T) {
	s := componerImmich(piezasImmich)
	if s.Estado != "activo" || s.Detalle != "sus cuatro piezas en pie · la API contesta" {
		t.Fatalf("todo en pie: %+v", s)
	}
	sinPostgres := []string{
		"immich_server|running", "immich_postgres|exited", "immich_machine_learning|running", "immich_redis|running",
		"PING|{\"res\":\"pong\"}",
	}
	s = componerImmich(sinPostgres)
	if s.Estado != "caido" {
		t.Fatalf("sin postgres no hay servicio: %+v", s)
	}
	sinRedis := []string{
		"immich_server|running", "immich_postgres|running", "immich_machine_learning|running",
		"PING|{\"res\":\"pong\"}",
	}
	s = componerImmich(sinRedis)
	if s.Estado != "desconocido" {
		t.Fatalf("sin contenedor redis: desconocido: %+v", s)
	}
	sinPing := []string{
		"immich_server|running", "immich_postgres|running", "immich_machine_learning|running", "immich_redis|running",
	}
	s = componerImmich(sinPing)
	if s.Estado != "desconocido" {
		t.Fatalf("las piezas corren y la API calla: desconocido: %+v", s)
	}
	sinML := []string{
		"immich_server|running", "immich_postgres|running", "immich_machine_learning|exited", "immich_redis|running",
		"IMMICH|/immich_server|healthy", "IMMICH|/immich_postgres|healthy", "IMMICH|/immich_redis|healthy",
		"PING|{\"res\":\"pong\"}",
	}
	s = componerImmich(sinML)
	if s.Estado != "activo" || s.Detalle != "la API contesta · machine learning caído: las fotos sirven, la búsqueda inteligente no" {
		t.Fatalf("sin ML el servicio vive y lo dice: %+v", s)
	}
}

func TestInterpretarServiciosImmichCompuesto(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nimmich_server|running\nimmich_postgres|running\nimmich_machine_learning|running\nimmich_redis|running\nIMMICH|/immich_server|healthy\nIMMICH|/immich_postgres|healthy\nIMMICH|/immich_machine_learning|healthy\nIMMICH|/immich_redis|healthy\nPING|{\"res\":\"pong\"}\n"
	lista := interpretarServicios(salida)
	for _, s := range lista {
		if s.Nombre == "immich" {
			if s.Estado != "activo" {
				t.Fatalf("immich activo en la lista: %+v", s)
			}
			return
		}
	}
	t.Fatal("immich está en la lista")
}
