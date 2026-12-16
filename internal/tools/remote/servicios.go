// El pulso de los servicios de la Legion por el brazo.
package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"strconv"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/monitor"
)

// SondaServicios es el pulso de los servicios de la
// Legion como un solo comando compuesto de solo
// lectura: unidades systemd, contenedores y su salud,
// sondas HTTP locales y las actualizaciones de apt. Lo
// ejecuta el RECOLECTOR en la propia Legion, como root,
// cada minuto (sellado del grupo docker, 2026-12-05):
// la cuenta SSH del brazo ya no toca el socket de
// Docker — lee la instantánea que la sonda deja.
const SondaServicios = "echo \"UNIDAD|docker|$(systemctl is-active docker 2>/dev/null)\"; echo \"UNIDAD|smbd|$(systemctl is-active smbd 2>/dev/null)\"; docker ps -a --format '{{.Names}}|{{.State}}'; echo \"HOST|$(cut -d' ' -f1 /proc/uptime)|$(cut -d' ' -f1 /proc/loadavg)\"; testparm -s 2>/dev/null | sed -n 's/^\\[\\(.*\\)\\]$/SHARE|\\1/p'; docker info --format 'ENGINE|{{.ServerVersion}}|{{.Containers}}|{{.ContainersRunning}}|{{.ContainersStopped}}' 2>/dev/null; docker inspect --format 'HEALTH|{{if .State.Health}}{{.State.Health.Status}}{{end}}' poste 2>/dev/null; timeout 3 bash -c 'exec 3<>/dev/tcp/127.0.0.1/25; IFS= read -r l <&3; echo \"MAIL|$l\"' 2>/dev/null; docker inspect --format 'IMMICH|{{.Name}}|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' immich_server immich_postgres immich_machine_learning immich_redis 2>/dev/null; echo \"PING|$(curl -s --max-time 3 http://127.0.0.1:2283/api/server/ping)\"; docker inspect --format 'VPN|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' gluetun 2>/dev/null; echo \"TUNEL|$(docker exec gluetun wget -q -O- -T 5 https://ipinfo.io/ip 2>/dev/null)\"; echo \"PANEL|$(curl -s --max-time 3 -o /dev/null -w '%{http_code}' http://127.0.0.1:8085/)\"; docker inspect --format 'LLAMA|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' llama 2>/dev/null; echo \"CEREBRO|$(curl -s --max-time 3 http://127.0.0.1:8081/health)\"; echo \"MODELO|$(curl -s --max-time 3 http://127.0.0.1:8081/props | jq -r '.model_path // empty' 2>/dev/null | sed 's/.*\\///')\"; echo \"WAKU|$(curl -s --max-time 3 http://127.0.0.1:8646/health)\"; echo \"INFO|$(curl -s --max-time 3 http://127.0.0.1:8646/debug/v1/info | grep -o 'tcp/60000' | head -1)\"; " + sondaAptServicios

// serviciosDesconocidos declara los diez servicios sin
// pulso, con el motivo a la vista: el hueco se
// registra, nunca se disfraza (R-6).
func serviciosDesconocidos(detalle string) []contrato.Servicio {
	nombres := []string{"omv", "docker", "samba", "poste", "jellyfin",
		"immich", "qbittorrent", "llama", "nwaku", "actualizaciones"}
	lista := make([]contrato.Servicio, 0, len(nombres))
	for _, n := range nombres {
		lista = append(lista, contrato.Servicio{Nombre: n, Estado: "desconocido", Detalle: detalle})
	}
	return lista
}

// ServiciosRemotos toma el pulso de los servicios de la
// Legion desde la instantánea vigente que el
// recolector deja en su carpeta (la sonda corre allí,
// como root, cada minuto): la propia máquina (omv) por
// su /proc, Docker como unidad cruzada con su motor,
// Samba cruzada con sus compartidos, poste con su
// salud y su saludo SMTP, Immich con su ping,
// qBittorrent con su túnel, llama con su salud y el
// conteo de actualizaciones de apt. El brazo solo LEE
// el archivo: sin instantánea, o con una atrasada más
// de diez minutos, todos se declaran desconocidos con
// el motivo — el hueco se registra, nunca se disfraza
// (R-6).
func (b *Brazo) ServiciosRemotos(ctx context.Context) []contrato.Servicio {
	inst, err := b.LeerServiciosVigente(ctx)
	if err != nil {
		return serviciosDesconocidos("sin instantánea de servicios: " + err.Error())
	}
	fecha, errFecha := time.Parse(time.RFC3339, inst.Fecha)
	if errFecha != nil || time.Until(fecha) > time.Minute {
		return serviciosDesconocidos("la instantánea de servicios trae fecha ilegible o futura (" + inst.Fecha + "): no la doy por fresca")
	}
	{
		if atraso := time.Since(fecha); atraso > 10*time.Minute {
			return serviciosDesconocidos(fmt.Sprintf(
				"la instantánea de servicios es de hace %s (del %s): la sonda del recolector no está corriendo",
				// Sin redondear al minuto: 10m20s de atraso
				// se decía «10m0s» y contradecía el umbral
				// de diez minutos que lo rechazaba (bajas
				// familia 3).
				atraso.Truncate(time.Second), inst.Fecha))
		}
	}
	return interpretarServicios(inst.Salida)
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
	posicion := map[string]int{}
	var contenedor *contrato.Servicio
	jellyfinContradictorio := false
	for _, sv := range remotos {
		if sv.Nombre == "jellyfin" {
			if contenedor == nil {
				c := sv
				contenedor = &c
			} else if *contenedor != sv {
				jellyfinContradictorio = true
			}
			continue
		}
		if i, existe := posicion[sv.Nombre]; existe {
			if lista[i] != sv {
				lista[i] = contrato.Servicio{Nombre: sv.Nombre, Estado: "desconocido",
					Detalle: "sondas contradictorias de " + sv.Nombre + ": no elijo una"}
			}
			continue
		}
		posicion[sv.Nombre] = len(lista)
		lista = append(lista, sv)
	}
	if jellyfinContradictorio {
		contenedor = &contrato.Servicio{Nombre: "jellyfin", Estado: "desconocido",
			Detalle: "sondas contradictorias del contenedor jellyfin"}
	}
	return append(lista, monitor.VeredictoJellyfin(sonda, contenedor))
}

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

// valorUnico lee las líneas con un prefijo de sonda: el
// valor si todas dicen lo mismo, presente=false si no hay
// línea y contradictorio=true si hay valores distintos.
// Antes cada lector elegía el primero o el último según el
// servicio, y un duplicado contradictorio salía activo o
// caído según el orden (bajas familia 6).
func valorUnico(lineas []string, prefijo string) (valor string, presente, contradictorio bool) {
	vistos := map[string]bool{}
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, prefijo); ok {
			vistos[resto] = true
			valor = resto
		}
	}
	return valor, len(vistos) > 0, len(vistos) > 1
}

// interpretarServicios lee la salida del pulso: las unidades
// vienen etiquetadas UNIDAD|docker|estado y UNIDAD|smbd|estado,
// detrás vienen los
// contenedores como nombre|estado, la línea HOST del servidor,
// las líneas SHARE| de los compartidos de Samba, la línea
// ENGINE| del motor Docker, las líneas HEALTH| y MAIL| de
// poste, las líneas IMMICH| y PING| de Immich y las líneas
// VPN|, TUNEL| y PANEL| de las descargas y las líneas LLAMA|,
// CEREBRO| y MODELO| del cerebro y las líneas WAKU| e INFO|
// del nodo de la isla y la línea APT|pendientes|seguridad.
func interpretarServicios(salida string) []contrato.Servicio {
	var lineas []string
	for _, l := range strings.Split(salida, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lineas = append(lineas, l)
		}
	}
	// estadoUnidad lee la unidad por su clave UNIDAD|nombre|:
	// si la línea falta o systemd no contestó, la unidad se
	// declara desconocida y ninguna otra se desplaza.
	estadoUnidad := func(nombre string) (string, string) {
		estado, presente, contradictorio := valorUnico(lineas, "UNIDAD|"+nombre+"|")
		if contradictorio {
			return "desconocido", "sondas contradictorias de la unidad " + nombre
		}
		if !presente {
			return "desconocido", ""
		}
		switch estado {
		case "active":
			return "activo", ""
		case "inactive", "failed":
			return "caido", "la unidad no está activa"
		case "":
			return "desconocido", ""
		default:
			return "desconocido", "systemd dice " + estado
		}
	}
	docker, detDocker := estadoUnidad("docker")
	samba, detSamba := estadoUnidad("smbd")
	servicios := []contrato.Servicio{
		componerDocker(docker, detDocker, lineas),
		componerSamba(samba, detSamba, lineas),
		componerPoste(estadoContenedor(lineas, "poste"), lineas),
		estadoContenedor(lineas, "jellyfin"),
		componerImmich(lineas),
		componerQbittorrent(lineas),
		componerLlama(lineas),
		componerNwaku(lineas),
		componerActualizaciones(lineas),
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
	estados := map[string]bool{}
	for _, l := range lineas {
		if nombre, estado, ok := strings.Cut(l, "|"); ok && nombre == buscado {
			estados[estado] = true
		}
	}
	if len(estados) > 1 {
		s.Detalle = "sondas contradictorias del contenedor " + buscado
		return s
	}
	for estado := range estados {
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

func estadoServidor(lineas []string) (contrato.Servicio, bool) {
	resto, presente, contradictorio := valorUnico(lineas, "HOST|")
	if !presente {
		return contrato.Servicio{}, false
	}
	desconocido := contrato.Servicio{Nombre: "omv", Estado: "desconocido"}
	if contradictorio {
		desconocido.Detalle = "sondas contradictorias del servidor (líneas HOST distintas)"
		return desconocido, true
	}
	seg, cargaTexto, ok := strings.Cut(resto, "|")
	segundos, err1 := strconv.ParseFloat(seg, 64)
	carga, err2 := strconv.ParseFloat(cargaTexto, 64)
	if !ok || err1 != nil || err2 != nil || segundos < 0 || carga < 0 ||
		math.IsNaN(segundos) || math.IsInf(segundos, 0) ||
		math.IsNaN(carga) || math.IsInf(carga, 0) {
		desconocido.Detalle = "línea HOST ilegible o imposible: " + resto
		return desconocido, true
	}
	return contrato.Servicio{
		Nombre:  "omv",
		Estado:  "activo",
		Detalle: "encendida desde hace " + duracionEncendida(segundos) + " · carga " + cargaTexto,
	}, true
}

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
		if nombre == "" || nombre == "printers" || nombre == "print$" {
			continue
		}
		repetido := false
		for _, n := range nombres {
			if n == nombre {
				repetido = true
			}
		}
		if !repetido {
			nombres = append(nombres, nombre)
		}
	}
	return nombres, contesto
}

// componerDocker cruza la unidad dockerd con el motor mismo
// (la línea ENGINE| del pulso, salida de docker info): que la
// unidad corra no basta — el servicio es que el motor conteste
// y lleve la cuenta de su flota. Unidad caída es caído; unidad
// activa sin respuesta del motor es desconocido. Un contenedor
// parado no tumba al motor: es el problema de su propio
// servicio, y aquí solo se cuenta.
func componerDocker(estadoUnidad, detUnidad string, lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "docker", Estado: estadoUnidad, Detalle: detUnidad}
	if estadoUnidad != "activo" {
		return s
	}
	version, total, corriendo, parados, ok, contradictorio := lineaMotor(lineas)
	if contradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del motor Docker"
		return s
	}
	if !ok {
		s.Estado, s.Detalle = "desconocido", "la unidad corre pero el motor no contestó o contestó imposible"
		return s
	}
	s.Detalle = fmt.Sprintf("motor %s · %d contenedores: %d corriendo", version, total, corriendo)
	if parados > 0 {
		s.Detalle += fmt.Sprintf(", %d parados", parados)
	}
	return s
}

// lineaMotor lee la línea ENGINE|versión|total|corriendo|
// parados que el pulso trae de docker info.
func lineaMotor(lineas []string) (version string, total, corriendo, parados int, ok, contradictorio bool) {
	resto, presente, contradictorio := valorUnico(lineas, "ENGINE|")
	if contradictorio || !presente {
		return "", 0, 0, 0, false, contradictorio
	}
	partes := strings.Split(resto, "|")
	if len(partes) != 4 || partes[0] == "" {
		return "", 0, 0, 0, false, false
	}
	var err error
	if total, err = strconv.Atoi(partes[1]); err != nil {
		return "", 0, 0, 0, false, false
	}
	if corriendo, err = strconv.Atoi(partes[2]); err != nil {
		return "", 0, 0, 0, false, false
	}
	if parados, err = strconv.Atoi(partes[3]); err != nil {
		return "", 0, 0, 0, false, false
	}
	if total < 0 || corriendo < 0 || parados < 0 || corriendo+parados > total {
		return "", 0, 0, 0, false, false
	}
	return partes[0], total, corriendo, parados, true, false
}

func componerPoste(contenedor contrato.Servicio, lineas []string) contrato.Servicio {
	if contenedor.Estado != "activo" {
		return contenedor
	}
	s := contenedor
	salud, _, saludContradictoria := valorUnico(lineas, "HEALTH|")
	banner, hayBanner, bannerContradictorio := valorUnico(lineas, "MAIL|")
	if saludContradictoria || bannerContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias de poste (salud o saludo SMTP)"
		return s
	}
	switch salud {
	case "unhealthy":
		s.Estado, s.Detalle = "caido", "su chequeo interno dice: no sano"
		return s
	case "starting":
		s.Estado, s.Detalle = "desconocido", "su chequeo interno aún está arrancando"
		return s
	case "healthy", "":
	default:
		s.Estado, s.Detalle = "desconocido", "su chequeo interno dice algo ilegible: "+salud
		return s
	}
	// Sin saludo SMTP no hay activo aunque el chequeo interno
	// diga sano: el servicio es que el puerto 25 salude con
	// su 220 (bajas familia 6). Un saludo que no es 220 es el
	// servidor rechazando: caído, no desconocido.
	if hayBanner && banner != "" {
		if banner == "220" || strings.HasPrefix(banner, "220 ") || strings.HasPrefix(banner, "220-") {
			if salud == "healthy" {
				s.Detalle = "sano por dentro · SMTP: " + banner
			} else {
				s.Detalle = "SMTP: " + banner
			}
			return s
		}
		s.Estado, s.Detalle = "caido", "su SMTP contestó sin saludo 220: "+banner
		return s
	}
	if salud == "healthy" {
		s.Estado, s.Detalle = "desconocido", "sano por dentro pero su SMTP no saludó en el puerto 25"
		return s
	}
	s.Estado, s.Detalle = "desconocido", "el contenedor corre pero ni su salud ni su SMTP contestaron"
	return s
}

// componerImmich compone el servicio de fotos desde sus cuatro
// piezas — server, postgres, machine learning y redis — y la
// respuesta de su API. Server, postgres y redis SON el
// servicio: sin cualquiera de las tres no hay biblioteca que
// servir. Machine learning es la búsqueda inteligente: si cae,
// las fotos siguen sirviendo y el detalle lo dice — no tumba
// al servicio, pero jamás se esconde.
func componerImmich(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "immich", Estado: "activo"}
	saludes, saludesContradictorias := saludesImmich(lineas)
	for _, nombre := range []string{"immich_server", "immich_postgres", "immich_redis"} {
		pieza := estadoContenedor(lineas, nombre)
		if pieza.Estado == "desconocido" {
			s.Estado, s.Detalle = "desconocido", pieza.Detalle
			return s
		}
		if pieza.Estado == "caido" {
			s.Estado, s.Detalle = "caido", nombre+": "+pieza.Detalle
			return s
		}
		if saludesContradictorias[nombre] {
			s.Estado, s.Detalle = "desconocido", "sondas contradictorias de la salud de "+nombre
			return s
		}
		switch saludes[nombre] {
		case "unhealthy":
			s.Estado, s.Detalle = "caido", nombre+" se dice no sano"
			return s
		case "starting":
			s.Estado, s.Detalle = "desconocido", nombre+" aún está arrancando su chequeo"
			return s
		}
	}
	pong, pingContradictorio := pingImmich(lineas)
	if pingContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del ping de su API"
		return s
	}
	if !pong {
		s.Estado, s.Detalle = "desconocido", "las piezas corren pero su API no contesta pong"
		return s
	}
	ml := estadoContenedor(lineas, "immich_machine_learning")
	switch {
	case saludesContradictorias["immich_machine_learning"]:
		s.Detalle = "la API contesta · machine learning con sondas contradictorias de salud"
	case ml.Estado == "caido" || saludes["immich_machine_learning"] == "unhealthy":
		s.Detalle = "la API contesta · machine learning caído: las fotos sirven, la búsqueda inteligente no"
	case ml.Estado != "activo":
		s.Detalle = "la API contesta · machine learning sin verificar"
	default:
		s.Detalle = "sus cuatro piezas en pie · la API contesta"
	}
	return s
}

// saludesImmich lee las líneas IMMICH|nombre|salud del pulso:
// la salud que cada pieza de Immich se da a sí misma.
func saludesImmich(lineas []string) (map[string]string, map[string]bool) {
	saludes := map[string]string{}
	contradictorias := map[string]bool{}
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "IMMICH|")
		if !ok {
			continue
		}
		nombre, salud, ok := strings.Cut(resto, "|")
		if !ok {
			continue
		}
		nombre = strings.TrimPrefix(nombre, "/")
		if anterior, existe := saludes[nombre]; existe && anterior != salud {
			contradictorias[nombre] = true
		}
		saludes[nombre] = salud
	}
	return saludes, contradictorias
}

func componerQbittorrent(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "qbittorrent", Estado: "activo"}
	qbit := estadoContenedor(lineas, "qbittorrent")
	if qbit.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", qbit.Detalle
		return s
	}
	if qbit.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "qbittorrent: "+qbit.Detalle
		return s
	}
	tunel := estadoContenedor(lineas, "gluetun")
	if tunel.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", tunel.Detalle
		return s
	}
	if tunel.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "gluetun caído: sin túnel no hay descargas"
		return s
	}
	salud, _, saludContradictoria := valorUnico(lineas, "VPN|")
	if saludContradictoria {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias de la salud de gluetun"
		return s
	}
	switch salud {
	case "unhealthy":
		s.Estado, s.Detalle = "caido", "gluetun se dice no sano"
		return s
	case "starting":
		s.Estado, s.Detalle = "desconocido", "gluetun aún está arrancando su chequeo"
		return s
	case "healthy", "sin chequeo", "":
	default:
		s.Estado, s.Detalle = "desconocido", "la salud de gluetun dice algo ilegible: "+salud
		return s
	}
	ip, tunelContradictorio, tunelIlegible := lineaTunel(lineas)
	if tunelContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del túnel (IPs de salida distintas)"
		return s
	}
	if ip == "" {
		if tunelIlegible {
			s.Estado, s.Detalle = "desconocido", "el túnel contestó algo que no es una IP de salida"
		} else {
			s.Estado, s.Detalle = "desconocido", "los contenedores corren pero el túnel no contestó"
		}
		return s
	}
	panel, hayPanel, panelContradictorio := valorUnico(lineas, "PANEL|")
	if panelContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del panel de qbittorrent"
		return s
	}
	if panel != "200" {
		s.Estado = "desconocido"
		switch {
		case !hayPanel || panel == "" || panel == "000":
			s.Detalle = "el túnel vive (sale por " + ip + ") pero el panel no contesta"
		case panel == "401" || panel == "403":
			// El panel SÍ contesta: exige autenticación. Decir
			// «no contesta» era falso (bajas familia 6).
			s.Detalle = "el túnel vive (sale por " + ip + ") y el panel contesta " + panel +
				" (exige autenticación): no verifico su sesión"
		default:
			if _, err := strconv.Atoi(panel); err == nil {
				s.Detalle = "el túnel vive (sale por " + ip + ") pero el panel contesta " + panel
			} else {
				s.Detalle = "el túnel vive (sale por " + ip + ") pero el panel contestó ilegible: " + panel
			}
		}
		return s
	}
	// El proveedor no se mide: se mide la IP de salida.
	// Proton es la configuración de Gluetun, no la sonda.
	s.Detalle = "túnel en pie · sale por " + ip + " · panel en el 8085"
	return s
}

// lineaTunel lee las líneas TUNEL|ip del pulso: la IP
// pública por la que el túnel sale a internet, pedida desde
// dentro de gluetun. IPs distintas en la misma sonda son
// contradictorias; texto que no es IP es ilegible, no «no
// contestó».
func lineaTunel(lineas []string) (ip string, contradictorio, ilegible bool) {
	ips := map[string]bool{}
	hayLinea := false
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "TUNEL|"); ok {
			if strings.TrimSpace(resto) != "" {
				hayLinea = true
			}
			if medida := net.ParseIP(strings.TrimSpace(resto)); medida != nil {
				ips[medida.String()] = true
				ip = medida.String()
			}
		}
	}
	if len(ips) > 1 {
		return "", true, false
	}
	if len(ips) == 0 && hayLinea {
		return "", false, true
	}
	return ip, false, false
}

// componerLlama compone el servicio del cerebro: el
// contenedor llama cruzado con su chequeo interno y con su
// propia respuesta en /health, donde dice si está listo o
// cargando el modelo. Lo lee el brazo desde fuera — el cerebro
// no se autodiagnostica.
func componerLlama(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "llama", Estado: "activo"}
	cont := estadoContenedor(lineas, "llama")
	if cont.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", cont.Detalle
		return s
	}
	if cont.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "llama: "+cont.Detalle
		return s
	}
	salud, _, saludContradictoria := valorUnico(lineas, "LLAMA|")
	if saludContradictoria {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias de la salud de llama"
		return s
	}
	switch salud {
	case "unhealthy":
		s.Estado, s.Detalle = "caido", "su chequeo interno dice: no sano"
		return s
	case "starting":
		s.Estado, s.Detalle = "desconocido", "su chequeo interno aún está arrancando"
		return s
	case "healthy", "sin chequeo", "":
	default:
		s.Estado, s.Detalle = "desconocido", "su chequeo interno dice algo ilegible: "+salud
		return s
	}
	estado, cerebroContradictorio := estadoCerebro(lineas)
	if cerebroContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del cerebro (/health)"
		return s
	}
	switch estado {
	case "ok":
		s.Detalle = "el cerebro contesta"
		modelo, hayModelo, modeloContradictorio := valorUnico(lineas, "MODELO|")
		switch {
		case modeloContradictorio:
			s.Detalle += " · modelo con sondas contradictorias"
		case hayModelo && modelo != "":
			s.Detalle += " · modelo " + strings.TrimSuffix(modelo, ".gguf")
		}
		return s
	case "cargando":
		s.Estado, s.Detalle = "desconocido", "el modelo aún está cargando"
		return s
	}
	s.Estado, s.Detalle = "desconocido", "el contenedor corre pero el cerebro no contestó"
	return s
}

// estadoCerebro lee la línea CEREBRO| del pulso, la
// respuesta de /health, parseando el JSON: la subcadena
// exacta fallaba con espacios y casaba dentro de un error
// (bajas familia 6).
func estadoCerebro(lineas []string) (string, bool) {
	resto, presente, contradictorio := valorUnico(lineas, "CEREBRO|")
	if contradictorio || !presente || strings.TrimSpace(resto) == "" {
		return "", contradictorio
	}
	var respuesta struct {
		Status string `json:"status"`
		Error  struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal([]byte(resto), &respuesta); err != nil {
		return "", false
	}
	switch {
	case respuesta.Status == "ok":
		return "ok", false
	case strings.Contains(strings.ToLower(respuesta.Status), "loading") ||
		strings.Contains(strings.ToLower(respuesta.Error.Message), "loading"):
		return "cargando", false
	}
	return "", false
}

// componerNwaku compone el servicio del nodo de la isla: el
// contenedor nwaku-casa cruzado con su API local, que dice si
// el nodo está listo, y con su escucha en el 60000. El nodo no
// trae chequeo de contenedor ni contador de pares a la vista:
// su verdad es estar listo y escuchando.
func componerNwaku(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "nwaku", Estado: "activo"}
	cont := estadoContenedor(lineas, "nwaku-casa")
	if cont.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", cont.Detalle
		return s
	}
	if cont.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "nwaku: "+cont.Detalle
		return s
	}
	estado, nodoContradictorio := estadoNodo(lineas)
	if nodoContradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias del nodo (su API)"
		return s
	}
	switch estado {
	case "listo":
		s.Detalle = "el nodo de la isla está listo"
		if escuchaNodo(lineas) {
			s.Detalle += " y escuchando en el 60000"
		}
		return s
	case "no listo":
		s.Estado, s.Detalle = "desconocido", "su API contesta pero el nodo aún no está listo"
		return s
	}
	s.Estado, s.Detalle = "desconocido", "el contenedor corre pero su API no contestó"
	return s
}

// estadoNodo lee la línea WAKU| del pulso parseando el
// JSON de su API local: "listo" si nodeHealth es Ready,
// "no listo" si contestó otra cosa, "" si nadie contestó.
func estadoNodo(lineas []string) (string, bool) {
	resto, presente, contradictorio := valorUnico(lineas, "WAKU|")
	if contradictorio || !presente || strings.TrimSpace(resto) == "" {
		return "", contradictorio
	}
	var respuesta struct {
		NodeHealth string `json:"nodeHealth"`
	}
	if err := json.Unmarshal([]byte(resto), &respuesta); err != nil || respuesta.NodeHealth == "" {
		return "no listo", false
	}
	if respuesta.NodeHealth == "Ready" {
		return "listo", false
	}
	return "no listo", false
}

// escuchaNodo dice si la línea INFO| del pulso confirma que
// el nodo escucha en su puerto 60000: el token exacto
// tcp/60000, no cualquier número que lo contenga.
func escuchaNodo(lineas []string) bool {
	resto, presente, contradictorio := valorUnico(lineas, "INFO|")
	if !presente || contradictorio {
		return false
	}
	for _, campo := range strings.FieldsFunc(resto, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '/')
	}) {
		if campo == "tcp/60000" {
			return true
		}
	}
	return false
}

// componerActualizaciones compone el reporte de
// actualizaciones del servidor desde la línea APT| del pulso:
// cuántos paquetes esperan y cuántos son de seguridad, leídos
// de las listas de apt tal como están. Es un reporte, no una
// orden: Igor dice las pendientes; aplicarlas es otra pieza,
// con aprobación.
func componerActualizaciones(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "actualizaciones", Estado: "activo"}
	n, seg, ok, contradictorio := lineaAPT(lineas)
	if contradictorio {
		s.Estado, s.Detalle = "desconocido", "sondas contradictorias de actualizaciones (líneas APT distintas)"
		return s
	}
	if !ok {
		s.Estado, s.Detalle = "desconocido", "no pude leer las actualizaciones pendientes o la cuenta es imposible"
		return s
	}
	if n == 0 {
		s.Detalle = "al día"
		return s
	}
	if n == 1 {
		s.Detalle = "1 pendiente"
	} else {
		s.Detalle = fmt.Sprintf("%d pendientes", n)
	}
	if seg > 0 {
		s.Detalle += fmt.Sprintf(" · %d de seguridad", seg)
	}
	return s
}

// lineaAPT lee la línea APT|pendientes|seguridad del pulso
// y devuelve los dos conteos; ok es falso si la línea no
// vino, no trae dos números o la cuenta es imposible
// (negativos, más de seguridad que pendientes).
func lineaAPT(lineas []string) (int, int, bool, bool) {
	resto, presente, contradictorio := valorUnico(lineas, "APT|")
	if contradictorio || !presente {
		return 0, 0, false, contradictorio
	}
	partes := strings.Split(resto, "|")
	if len(partes) != 2 {
		return 0, 0, false, false
	}
	n, err1 := strconv.Atoi(partes[0])
	seg, err2 := strconv.Atoi(partes[1])
	if err1 != nil || err2 != nil || n < 0 || seg < 0 || seg > n {
		return 0, 0, false, false
	}
	return n, seg, true, false
}

// pingImmich dice si la API de Immich contestó pong a su
// ping, parseando el JSON ({"res":"pong"}): la subcadena
// casaba un pong dentro de un error.
func pingImmich(lineas []string) (bool, bool) {
	resto, presente, contradictorio := valorUnico(lineas, "PING|")
	if contradictorio || !presente || strings.TrimSpace(resto) == "" {
		return false, contradictorio
	}
	var respuesta struct {
		Res string `json:"res"`
	}
	if err := json.Unmarshal([]byte(resto), &respuesta); err != nil {
		return false, false
	}
	return respuesta.Res == "pong", false
}
