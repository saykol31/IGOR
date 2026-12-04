package remote

import (
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// La lista del brazo tal como llega de la Legion: el contenedor
// de jellyfin dentro, en el orden [docker, samba, poste,
// jellyfin].
func listaBrazo(contenedor contrato.Servicio) []contrato.Servicio {
	return []contrato.Servicio{
		{Nombre: "docker", Estado: "activo"},
		{Nombre: "samba", Estado: "activo"},
		{Nombre: "poste", Estado: "activo"},
		contenedor,
	}
}

func buscar(lista []contrato.Servicio, nombre string) *contrato.Servicio {
	for i := range lista {
		if lista[i].Nombre == nombre {
			return &lista[i]
		}
	}
	return nil
}

func TestComponerServiciosSondaSana(t *testing.T) {
	sonda := contrato.Servicio{Nombre: "jellyfin", Estado: "activo", Detalle: "responde"}
	lista := componerServicios(listaBrazo(contrato.Servicio{Nombre: "jellyfin", Estado: "activo"}), sonda)
	if len(lista) != 4 {
		t.Fatalf("la lista debe tener 4 servicios: %d", len(lista))
	}
	j := buscar(lista, "jellyfin")
	if j == nil || j.Estado != "activo" || j.Detalle != "responde" {
		t.Fatalf("con la sonda sana manda la sonda: %+v", j)
	}
}

func TestComponerServiciosSondaCaidaContenedorCorre(t *testing.T) {
	sonda := contrato.Servicio{Nombre: "jellyfin", Estado: "caido", Detalle: "sin respuesta"}
	lista := componerServicios(listaBrazo(contrato.Servicio{Nombre: "jellyfin", Estado: "activo"}), sonda)
	j := buscar(lista, "jellyfin")
	if j == nil || j.Estado != "desconocido" {
		t.Fatalf("sonda caída con contenedor corriendo no es caído: %+v", j)
	}
	if !strings.Contains(j.Detalle, "el contenedor corre en la Legion") {
		t.Fatalf("el detalle debe decir la verdad del cruce: %q", j.Detalle)
	}
}

func TestComponerServiciosSondaCaidaContenedorCaido(t *testing.T) {
	sonda := contrato.Servicio{Nombre: "jellyfin", Estado: "caido"}
	cont := contrato.Servicio{Nombre: "jellyfin", Estado: "caido", Detalle: "el contenedor está exited"}
	lista := componerServicios(listaBrazo(cont), sonda)
	j := buscar(lista, "jellyfin")
	if j == nil || j.Estado != "caido" {
		t.Fatalf("dos vías caídas sí es caído: %+v", j)
	}
	if !strings.Contains(j.Detalle, "verificado por dos vías") {
		t.Fatalf("el detalle debe nombrar la doble verificación: %q", j.Detalle)
	}
}

func TestComponerServiciosSinLecturaDelBrazo(t *testing.T) {
	sonda := contrato.Servicio{Nombre: "jellyfin", Estado: "caido"}
	sinJellyfin := []contrato.Servicio{{Nombre: "docker", Estado: "activo"}}
	lista := componerServicios(sinJellyfin, sonda)
	j := buscar(lista, "jellyfin")
	if j == nil || j.Estado != "desconocido" {
		t.Fatalf("sin lectura del brazo el veredicto es desconocido: %+v", j)
	}
}

func TestTextoServicios(t *testing.T) {
	texto := textoServicios([]contrato.Servicio{
		{Nombre: "docker", Estado: "activo"},
		{Nombre: "jellyfin", Estado: "desconocido", Detalle: "la sonda HTTP no responde, pero el contenedor corre en la Legion"},
	})
	if !strings.Contains(texto, "- docker: activo") {
		t.Fatalf("falta la línea de docker: %q", texto)
	}
	if !strings.Contains(texto, "- jellyfin: desconocido — la sonda HTTP no responde") {
		t.Fatalf("falta la línea de jellyfin con su detalle: %q", texto)
	}
}

func TestRemotoServiciosRegistrada(t *testing.T) {
	r := tools.NuevoRegistro()
	(&Brazo{}).Registrar(r)
	h, ok := r.Obtener("remoto.servicios")
	if !ok {
		t.Fatal("remoto.servicios debe estar registrada: es el camino de las preguntas")
	}
	if h.Permiso() != tools.PermisoLectura {
		t.Fatalf("remoto.servicios es lectura pura: %v", h.Permiso())
	}
}
