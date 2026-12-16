package remote

import "testing"

// Corte por servicio 2 — Samba nativo: el veredicto cruza la
// unidad smbd con los compartidos que la configuración sirve
// (testparm). El demonio corriendo no basta: el servicio es
// compartir.
func TestComponerSamba(t *testing.T) {
	conCompartidos := []string{"active", "SHARE|global", "SHARE|G-DRIVE"}
	s := componerSamba("activo", "", conCompartidos)
	if s.Estado != "activo" || s.Detalle != "compartidos: G-DRIVE" {
		t.Fatalf("sirviendo G-DRIVE: %+v", s)
	}
	sinLista := []string{"active", "active"}
	s = componerSamba("activo", "", sinLista)
	if s.Estado != "desconocido" {
		t.Fatalf("sin lista verificada: desconocido: %+v", s)
	}
	soloGlobal := []string{"SHARE|global"}
	s = componerSamba("activo", "", soloGlobal)
	if s.Estado != "caido" {
		t.Fatalf("sirviendo cero compartidos: caído verificado: %+v", s)
	}
	s = componerSamba("caido", "la unidad no está activa", conCompartidos)
	if s.Estado != "caido" || s.Detalle != "la unidad no está activa" {
		t.Fatalf("la unidad manda cuando está caída: %+v", s)
	}
}

func TestInterpretarServiciosSambaCruzada(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nSHARE|global\nSHARE|G-DRIVE\n"
	lista := interpretarServicios(salida)
	if lista[1].Nombre != "samba" || lista[1].Estado != "activo" || lista[1].Detalle != "compartidos: G-DRIVE" {
		t.Fatalf("samba cruzada en el pulso: %+v", lista[1])
	}
}
