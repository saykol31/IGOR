// El pulso de los servicios de la Legion por el brazo.
package remote

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"igor/internal/contrato"
	"igor/internal/monitor"
)

// ServiciosRemotos toma el pulso de los servicios de la máquina
// destino: la propia máquina (omv) por su /proc, Docker como
// unidad de systemd, Samba como unidad cruzada con los
// compartidos que su configuración sirve (testparm) y poste y
// jellyfin como contenedores. Es lectura pura por SSH; si el
// brazo no llega, todos se declaran desconocidos con el motivo
// — el hueco se registra, nunca se disfraza (R-6).
func (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {
	salida, err := b.EjecutarSSH(ctx, "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format '{{.Names}}|{{.State}}'; echo \"HOST|$(cut -d' ' -f1 /proc/uptime)|$(cut -d' ' -f1 /proc/loadavg)\"; testparm -s 2>/dev/null | sed -n 's/^\\[\\(.*\\)\\]$/SHARE|\\1/p'")
	if err != nil && strings.TrimSpace(salida) == "" {
		detalle := "sin pulso por SSH: " + err.Error()
		return []contrato.Servicio{
			{Nombre: "omv", Estado: "desconocido", Detalle: detalle},
			{Nombre: "docker", Estado: "desconocido", Detalle: detalle},
			{Nombre: "samba", Estado: "desconocido", Detalle: detalle},
			{Nombre: "poste", Estado: "desconocido", Detalle: detalle},
			{Nombre: "jellyfin", Estado: "desconocido", Detalle: detalle},
		}
	}
	return interpretarServicios(salida)
}

// ServiciosConVeredicto es el pulso completo que se le cuenta a
// Esequiel: los servicios de la Legion por el brazo y, para
// Jellyfin, el veredicto cruzado de la sonda HTTP con su
// contenedor. Es la misma composición que vigila el monitor:
// Igor.Salud la consume y la herramienta remoto.servicios la
// cuenta — una sola fuente del veredicto.
func (b *Brazo) ServiciosConVeredicto(ctx context.Context) []contrato.Servicio {
	sonda := monitor.ChequeoJellyfin(ctx, b.URLJellyfin)
	return componerServicios(b.ServiciosRemotos(ctx), sonda)
}

// componerServicios separa la lectura del contenedor de jellyfin
// de la lista del brazo y anexa el veredicto cruzado como la
// única entrada de jellyfin.
func componerServicios(remotos []contrato.Servicio, sonda contrato.Servicio) []contrato.Servicio {
	var lista []contrato.Servicio
	var contenedor *contrato.Servicio
	for _, sv := range remotos {
		if sv.Nombre == "jellyfin" {
			c := sv
			contenedor = &c
			continue
		}
		lista = append(lista, sv)
	}
	return append(lista, monitor.VeredictoJellyfin(sonda, contenedor))
}

// textoServicios rinde la lista en líneas: nombre, estado y el
// detalle cuando lo hay.
func textoServicios(lista []contrato.Servicio) string {
	lineas := make([]string, 0, len(lista))
	for _, s := range lista {
		l := "- " + s.Nombre + ": " + s.Estado
		if s.Detalle != "" {
			l += " — " + s.Detalle
		}
		lineas = append(lineas, l)
	}
	return strings.Join(lineas, "\n")
}

// interpretarServicios lee la salida del pulso: las dos primeras
// líneas son las unidades (docker, samba), detrás vienen los
// contenedores como nombre|estado, la línea HOST del servidor y
// las líneas SHARE| de los compartidos de Samba.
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
	servicios := []contrato.Servicio{
		{Nombre: "docker", Estado: docker, Detalle: detDocker},
		componerSamba(samba, detSamba, lineas),
		estadoContenedor(lineas, "poste"),
		estadoContenedor(lineas, "jellyfin"),
	}
	if omv, ok := estadoServidor(lineas); ok {
		servicios = append([]contrato.Servicio{omv}, servicios...)
	}
	return servicios
}

// estadoContenedor lee el estado de un contenedor del listado
// nombre|estado: corriendo es activo; parado es caído; ausente
// del listado es desconocido con el hueco dicho.
func estadoContenedor(lineas []string, buscado string) contrato.Servicio {
	s := contrato.Servicio{Nombre: buscado, Estado: "desconocido", Detalle: "sin contenedor " + buscado}
	for _, l := range lineas {
		nombre, estado, ok := strings.Cut(l, "|")
		if !ok || nombre != buscado {
			continue
		}
		switch estado {
		case "running":
			s.Estado, s.Detalle = "activo", ""
		case "exited", "dead", "paused":
			s.Estado, s.Detalle = "caido", "el contenedor está "+estado
		default:
			s.Detalle = "el contenedor está " + estado
		}
	}
	return s
}

// estadoServidor lee la línea HOST|segundos|carga que el pulso
// trae del /proc de la Legion: si el comando corrió allí, la
// máquina está encendida; el detalle dice desde cuándo y con
// qué carga. Sin línea HOST no hay lectura del servidor y no se
// inventa: la lista sale sin omv.
func estadoServidor(lineas []string) (contrato.Servicio, bool) {
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "HOST|")
		if !ok {
			continue
		}
		seg, carga, ok := strings.Cut(resto, "|")
		if !ok {
			return contrato.Servicio{}, false
		}
		segundos, err := strconv.ParseFloat(seg, 64)
		if err != nil {
			return contrato.Servicio{}, false
		}
		return contrato.Servicio{
			Nombre:  "omv",
			Estado:  "activo",
			Detalle: "encendida desde hace " + duracionEncendida(segundos) + " · carga " + carga,
		}, true
	}
	return contrato.Servicio{}, false
}

// duracionEncendida dice el tiempo encendida en la medida que
// se lee de un vistazo: días y horas, horas y minutos, o solo
// minutos.
func duracionEncendida(segundos float64) string {
	total := int(segundos)
	dias := total / 86400
	horas := (total % 86400) / 3600
	minutos := (total % 3600) / 60
	switch {
	case dias > 0:
		if dias == 1 {
			return fmt.Sprintf("1 día %d h", horas)
		}
		return fmt.Sprintf("%d días %d h", dias, horas)
	case horas > 0:
		return fmt.Sprintf("%d h %d min", horas, minutos)
	default:
		return fmt.Sprintf("%d min", minutos)
	}
}

// componerSamba cruza la unidad smbd con los compartidos que
// Samba sirve según su configuración efectiva (las líneas
// SHARE| del pulso, salidas de testparm): que el demonio corra
// no basta — el servicio de la casa es compartir. Unidad caída
// es caído; unidad activa sin lista verificada es desconocido;
// unidad activa sirviendo cero compartidos es caído, porque el
// hecho está verificado: no comparte nada.
func componerSamba(estadoUnidad, detUnidad string, lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "samba", Estado: estadoUnidad, Detalle: detUnidad}
	if estadoUnidad != "activo" {
		return s
	}
	compartidos, contesto := compartidosSamba(lineas)
	if !contesto {
		s.Estado, s.Detalle = "desconocido", "la unidad corre pero no se verificó la lista de compartidos"
		return s
	}
	if len(compartidos) == 0 {
		s.Estado, s.Detalle = "caido", "la unidad corre pero no sirve ningún compartido"
		return s
	}
	s.Detalle = "compartidos: " + strings.Join(compartidos, ", ")
	return s
}

// compartidosSamba lee las líneas SHARE|nombre del pulso: la
// configuración efectiva contestó si trae al menos la sección
// global; los compartidos son las demás secciones, salvo las
// reservadas de impresión.
func compartidosSamba(lineas []string) (nombres []string, contesto bool) {
	for _, l := range lineas {
		nombre, ok := strings.CutPrefix(l, "SHARE|")
		if !ok {
			continue
		}
		if nombre == "global" {
			contesto = true
			continue
		}
		if nombre == "printers" || nombre == "print$" {
			continue
		}
		nombres = append(nombres, nombre)
	}
	return nombres, contesto
}
