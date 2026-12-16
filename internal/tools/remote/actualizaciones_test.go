package remote

import "testing"

// El reporte de actualizaciones: solo lectura. Igor dice las
// pendientes; aplicarlas es otra pieza, con aprobación.
func TestComponerActualizaciones(t *testing.T) {
	s := componerActualizaciones([]string{"APT|0|0"})
	if s.Estado != "activo" || s.Detalle != "al día" {
		t.Fatalf("sin pendientes: al día: %+v", s)
	}
	s = componerActualizaciones([]string{"APT|7|2"})
	if s.Estado != "activo" || s.Detalle != "7 pendientes · 2 de seguridad" {
		t.Fatalf("con pendientes y de seguridad: %+v", s)
	}
	s = componerActualizaciones([]string{"APT|1|0"})
	if s.Detalle != "1 pendiente" {
		t.Fatalf("una sola, en singular: %+v", s)
	}
	s = componerActualizaciones([]string{"APT|3|3"})
	if s.Detalle != "3 pendientes · 3 de seguridad" {
		t.Fatalf("todas de seguridad: %+v", s)
	}
	s = componerActualizaciones([]string{"HOST|1|1"})
	if s.Estado != "desconocido" {
		t.Fatalf("sin línea APT: desconocido: %+v", s)
	}
	s = componerActualizaciones([]string{"APT|muchas"})
	if s.Estado != "desconocido" {
		t.Fatalf("línea APT ilegible: desconocido: %+v", s)
	}
}

func TestInterpretarServiciosActualizacionesCompuestas(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nAPT|7|2\n"
	lista := interpretarServicios(salida)
	for _, s := range lista {
		if s.Nombre == "actualizaciones" {
			if s.Estado != "activo" || s.Detalle != "7 pendientes · 2 de seguridad" {
				t.Fatalf("el reporte compuesto en el pulso: %+v", s)
			}
			return
		}
	}
	t.Fatal("actualizaciones está en la lista")
}
