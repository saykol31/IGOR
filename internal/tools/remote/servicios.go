// El pulso de los servicios de la Legion por el brazo.
package remote

import (
	"context"
	"strings"

	"igor/internal/contrato"
)

// ServiciosRemotos toma el pulso de los servicios de la máquina
// destino: Docker y Samba como unidades de systemd y poste como
// contenedor. Es lectura pura por SSH; si el brazo no llega, los
// tres se declaran desconocidos con el motivo — el hueco se
// registra, nunca se disfraza (R-6).
func (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {
	salida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format '{{.Names}}|{{.State}}'")
	if err != nil && strings.TrimSpace(salida) == "" {
		detalle := "sin pulso por SSH: " + err.Error()
		return []contrato.Servicio{
			{Nombre: "docker", Estado: "desconocido", Detalle: detalle},
			{Nombre: "samba", Estado: "desconocido", Detalle: detalle},
			{Nombre: "poste", Estado: "desconocido", Detalle: detalle},
		}
	}
	return interpretarServicios(salida)
}

// interpretarServicios lee la salida del pulso: las dos primeras
// líneas son las unidades (docker, samba) y detrás vienen los
// contenedores como nombre|estado.
func interpretarServicios(salida string) []contrato.Servicio {
	var lineas []string
	for _, l := range strings.Split(salida, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lineas = append(lineas, l)
		}
	}
	estadoUnidad := func(i int) (string, string) {
		if i >= len(lineas) {
			return "desconocido", ""
		}
		switch lineas[i] {
		case "active":
			return "activo", ""
		case "inactive", "failed":
			return "caido", "la unidad no está activa"
		default:
			return "desconocido", "systemd dice " + lineas[i]
		}
	}
	docker, detDocker := estadoUnidad(0)
	samba, detSamba := estadoUnidad(1)
	poste := contrato.Servicio{Nombre: "poste", Estado: "desconocido", Detalle: "sin contenedor poste"}
	for _, l := range lineas {
		nombre, estado, ok := strings.Cut(l, "|")
		if !ok || nombre != "poste" {
			continue
		}
		switch estado {
		case "running":
			poste.Estado, poste.Detalle = "activo", ""
		case "exited", "dead", "paused":
			poste.Estado, poste.Detalle = "caido", "el contenedor está "+estado
		default:
			poste.Detalle = "el contenedor está " + estado
		}
	}
	return []contrato.Servicio{
		{Nombre: "docker", Estado: docker, Detalle: detDocker},
		{Nombre: "samba", Estado: samba, Detalle: detSamba},
		poste,
	}
}
