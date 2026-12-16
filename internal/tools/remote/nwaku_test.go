package remote

import "testing"

// Corte por servicio 8 — nwaku: el nodo de la isla. El
// contenedor cruzado con su API local: listo y escuchando.
var piezasNodo = []string{
	"nwaku-casa|running",
	"WAKU|{\"nodeHealth\":\"Ready\",\"protocolsHealth\":[]}",
	"INFO|tcp/60000",
}

func TestComponerNwaku(t *testing.T) {
	s := componerNwaku(piezasNodo)
	if s.Estado != "activo" || s.Detalle != "el nodo de la isla está listo y escuchando en el 60000" {
		t.Fatalf("nodo listo y escuchando: %+v", s)
	}
	s = componerNwaku([]string{"nwaku-casa|exited", "WAKU|{\"nodeHealth\":\"Ready\"}"})
	if s.Estado != "caido" {
		t.Fatalf("contenedor parado: caído: %+v", s)
	}
	s = componerNwaku([]string{"WAKU|{\"nodeHealth\":\"Ready\"}", "INFO|tcp/60000"})
	if s.Estado != "desconocido" {
		t.Fatalf("sin contenedor: desconocido: %+v", s)
	}
	s = componerNwaku([]string{"nwaku-casa|running", "WAKU|{\"nodeHealth\":\"NotReady\"}"})
	if s.Estado != "desconocido" {
		t.Fatalf("contesta pero no está listo: desconocido: %+v", s)
	}
	s = componerNwaku([]string{"nwaku-casa|running"})
	if s.Estado != "desconocido" {
		t.Fatalf("corre y su API calla: desconocido: %+v", s)
	}
	sinEscucha := []string{"nwaku-casa|running", "WAKU|{\"nodeHealth\":\"Ready\",\"protocolsHealth\":[]}"}
	s = componerNwaku(sinEscucha)
	if s.Estado != "activo" || s.Detalle != "el nodo de la isla está listo" {
		t.Fatalf("listo sin escucha confirmada: activo sin la coletilla: %+v", s)
	}
}

func TestInterpretarServiciosNodoCompuesto(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nnwaku-casa|running\nWAKU|{\"nodeHealth\":\"Ready\",\"protocolsHealth\":[]}\nINFO|tcp/60000\n"
	lista := interpretarServicios(salida)
	for _, s := range lista {
		if s.Nombre == "nwaku" {
			if s.Estado != "activo" {
				t.Fatalf("el nodo compuesto en el pulso: %+v", s)
			}
			return
		}
	}
	t.Fatal("nwaku está en la lista")
}
