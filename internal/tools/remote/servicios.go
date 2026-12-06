// El pulso de los servicios de la Legion por el brazo.
package remote

import (
	"context"
	"fmt"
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
const SondaServicios = "systemctl is-active docker; systemctl is-active smbd; docker ps -a --format '{{.Names}}|{{.State}}'; echo \"HOST|$(cut -d' ' -f1 /proc/uptime)|$(cut -d' ' -f1 /proc/loadavg)\"; testparm -s 2>/dev/null | sed -n 's/^\\[\\(.*\\)\\]$/SHARE|\\1/p'; docker info --format 'ENGINE|{{.ServerVersion}}|{{.Containers}}|{{.ContainersRunning}}|{{.ContainersStopped}}' 2>/dev/null; docker inspect --format 'HEALTH|{{if .State.Health}}{{.State.Health.Status}}{{end}}' poste 2>/dev/null; timeout 3 bash -c 'exec 3<>/dev/tcp/127.0.0.1/25; IFS= read -r l <&3; echo \"MAIL|$l\"' 2>/dev/null; docker inspect --format 'IMMICH|{{.Name}}|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' immich_server immich_postgres immich_machine_learning immich_redis 2>/dev/null; echo \"PING|$(curl -s --max-time 3 http://127.0.0.1:2283/api/server/ping)\"; docker inspect --format 'VPN|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' gluetun 2>/dev/null; echo \"TUNEL|$(docker exec gluetun wget -q -O- -T 5 https://ipinfo.io/ip 2>/dev/null)\"; echo \"PANEL|$(curl -s --max-time 3 -o /dev/null -w '%{http_code}' http://127.0.0.1:8085/)\"; docker inspect --format 'LLAMA|{{if .State.Health}}{{.State.Health.Status}}{{else}}sin chequeo{{end}}' llama 2>/dev/null; echo \"CEREBRO|$(curl -s --max-time 3 http://127.0.0.1:8081/health)\"; echo \"MODELO|$(curl -s --max-time 3 http://127.0.0.1:8081/props | jq -r '.model_path // empty' 2>/dev/null | sed 's/.*\\///')\"; echo \"WAKU|$(curl -s --max-time 3 http://127.0.0.1:8646/health)\"; echo \"INFO|$(curl -s --max-time 3 http://127.0.0.1:8646/debug/v1/info | grep -o 'tcp/60000' | head -1)\"; a=$(apt list --upgradable 2>/dev/null) && echo \"APT|$(echo \"$a\" | grep -c upgradable)|$(echo \"$a\" | grep upgradable | grep -c security)\""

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
	if fecha, err := time.Parse(time.RFC3339, inst.Fecha); err == nil {
		if atraso := time.Since(fecha); atraso > 10*time.Minute {
			return serviciosDesconocidos(fmt.Sprintf(
				"la instantánea de servicios es de hace %s (del %s): la sonda del recolector no está corriendo",
				atraso.Round(time.Minute), inst.Fecha))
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
	version, total, corriendo, parados, ok := lineaMotor(lineas)
	if !ok {
		s.Estado, s.Detalle = "desconocido", "la unidad corre pero el motor no contestó"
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
func lineaMotor(lineas []string) (version string, total, corriendo, parados int, ok bool) {
	for _, l := range lineas {
		resto, es := strings.CutPrefix(l, "ENGINE|")
		if !es {
			continue
		}
		partes := strings.Split(resto, "|")
		if len(partes) != 4 {
			return "", 0, 0, 0, false
		}
		var err error
		if total, err = strconv.Atoi(partes[1]); err != nil {
			return "", 0, 0, 0, false
		}
		if corriendo, err = strconv.Atoi(partes[2]); err != nil {
			return "", 0, 0, 0, false
		}
		if parados, err = strconv.Atoi(partes[3]); err != nil {
			return "", 0, 0, 0, false
		}
		return partes[0], total, corriendo, parados, true
	}
	return "", 0, 0, 0, false
}

// componerPoste cruza el contenedor con la salud que poste se
// da a sí mismo — su chequeo interno mira sus demonios (SMTP,
// Dovecot, Rspamd, Redis…) — y con su saludo SMTP en el puerto
// 25, donde el servidor de correo se presenta por su nombre.
// Si su chequeo dice no sano, el caído lo dice él mismo; si el
// contenedor corre pero ni su salud ni su SMTP contestan, es
// desconocido: correr no es servir.
func componerPoste(contenedor contrato.Servicio, lineas []string) contrato.Servicio {
	if contenedor.Estado != "activo" {
		return contenedor
	}
	s := contenedor
	banner := lineaBanner(lineas)
	switch lineaSalud(lineas) {
	case "unhealthy":
		s.Estado, s.Detalle = "caido", "su chequeo interno dice: no sano"
		return s
	case "starting":
		s.Estado, s.Detalle = "desconocido", "su chequeo interno aún está arrancando"
		return s
	case "healthy":
		s.Detalle = "sano por dentro"
		if banner != "" {
			s.Detalle += " · SMTP: " + banner
		}
		return s
	}
	if banner != "" {
		s.Detalle = "SMTP: " + banner
		return s
	}
	s.Estado, s.Detalle = "desconocido", "el contenedor corre pero ni su salud ni su SMTP contestaron"
	return s
}

// lineaSalud lee la línea HEALTH|estado que el pulso trae del
// chequeo interno de poste; sin línea, cadena vacía.
func lineaSalud(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "HEALTH|"); ok {
			return resto
		}
	}
	return ""
}

// lineaBanner lee la línea MAIL|saludo del pulso: solo vale el
// saludo 220, con el que el SMTP se presenta.
func lineaBanner(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "MAIL|"); ok && strings.HasPrefix(resto, "220") {
			return resto
		}
	}
	return ""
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
	saludes := saludesImmich(lineas)
	for _, nombre := range []string{"immich_server", "immich_postgres", "immich_redis"} {
		pieza := estadoContenedor(lineas, nombre)
		if pieza.Estado == "desconocido" {
			s.Estado, s.Detalle = "desconocido", "sin contenedor "+nombre
			return s
		}
		if pieza.Estado == "caido" {
			s.Estado, s.Detalle = "caido", nombre+": "+pieza.Detalle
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
	if !pingImmich(lineas) {
		s.Estado, s.Detalle = "desconocido", "las piezas corren pero su API no contesta"
		return s
	}
	ml := estadoContenedor(lineas, "immich_machine_learning")
	switch {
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
func saludesImmich(lineas []string) map[string]string {
	saludes := map[string]string{}
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "IMMICH|")
		if !ok {
			continue
		}
		nombre, salud, ok := strings.Cut(resto, "|")
		if !ok {
			continue
		}
		saludes[strings.TrimPrefix(nombre, "/")] = salud
	}
	return saludes
}

// componerQbittorrent compone el servicio de descargas desde
// sus dos contenedores y el túnel que los envuelve: qbittorrent
// vive dentro de la red de gluetun, así que el servicio es los
// dos en pie, gluetun sano, el túnel saliendo a internet por
// Proton y el panel contestando. Sin túnel no hay descargas:
// es el interruptor de seguridad de la casa, verificado en
// campo — túnel apagado, cero salida.
func componerQbittorrent(lineas []string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "qbittorrent", Estado: "activo"}
	qbit := estadoContenedor(lineas, "qbittorrent")
	if qbit.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", "sin contenedor qbittorrent"
		return s
	}
	if qbit.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "qbittorrent: "+qbit.Detalle
		return s
	}
	tunel := estadoContenedor(lineas, "gluetun")
	if tunel.Estado == "desconocido" {
		s.Estado, s.Detalle = "desconocido", "sin contenedor gluetun"
		return s
	}
	if tunel.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "gluetun caído: sin túnel no hay descargas"
		return s
	}
	if saludGluetun(lineas) == "unhealthy" {
		s.Estado, s.Detalle = "caido", "gluetun se dice no sano"
		return s
	}
	ip := lineaTunel(lineas)
	if ip == "" {
		s.Estado, s.Detalle = "desconocido", "los contenedores corren pero el túnel no contestó"
		return s
	}
	if lineaPanel(lineas) != "200" {
		s.Estado, s.Detalle = "desconocido", "el túnel vive (sale por "+ip+") pero el panel no contesta"
		return s
	}
	s.Detalle = "túnel Proton en pie · sale por " + ip + " · panel en el 8085"
	return s
}

// saludGluetun lee la línea VPN|salud del pulso: la salud que
// gluetun se da a sí mismo; sin línea, cadena vacía.
func saludGluetun(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "VPN|"); ok {
			return resto
		}
	}
	return ""
}

// lineaTunel lee la línea TUNEL|ip del pulso: la IP pública por
// la que el túnel sale a internet, pedida desde dentro de
// gluetun. Sin salida no hay línea: el interruptor de seguridad
// corta la red cuando el túnel cae.
func lineaTunel(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "TUNEL|"); ok && strings.Contains(resto, ".") && !strings.Contains(resto, " ") {
			return resto
		}
	}
	return ""
}

// lineaPanel lee la línea PANEL|código del pulso: el código
// HTTP con que el panel de qbittorrent contesta en el 8085.
func lineaPanel(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "PANEL|"); ok {
			return resto
		}
	}
	return ""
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
		s.Estado, s.Detalle = "desconocido", "sin contenedor llama"
		return s
	}
	if cont.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "llama: "+cont.Detalle
		return s
	}
	switch saludLlama(lineas) {
	case "unhealthy":
		s.Estado, s.Detalle = "caido", "su chequeo interno dice: no sano"
		return s
	case "starting":
		s.Estado, s.Detalle = "desconocido", "su chequeo interno aún está arrancando"
		return s
	}
	switch estadoCerebro(lineas) {
	case "ok":
		s.Detalle = "el cerebro contesta"
		if m := lineaModelo(lineas); m != "" {
			s.Detalle += " · modelo " + m
		}
		return s
	case "cargando":
		s.Estado, s.Detalle = "desconocido", "el modelo aún está cargando"
		return s
	}
	s.Estado, s.Detalle = "desconocido", "el contenedor corre pero el cerebro no contestó"
	return s
}

// saludLlama lee la línea LLAMA|salud del pulso: la salud que
// el contenedor del cerebro se da a sí mismo; sin línea, vacía.
func saludLlama(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "LLAMA|"); ok {
			return resto
		}
	}
	return ""
}

// estadoCerebro lee la línea CEREBRO| del pulso, la respuesta
// de /health: "ok" si el cerebro está listo, "cargando" si el
// modelo aún viene de camino, "" si nadie contestó.
func estadoCerebro(lineas []string) string {
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "CEREBRO|")
		if !ok {
			continue
		}
		if strings.Contains(resto, "\"status\":\"ok\"") {
			return "ok"
		}
		if strings.Contains(resto, "loading") {
			return "cargando"
		}
	}
	return ""
}

// lineaModelo lee la línea MODELO|archivo del pulso: el modelo
// cargado en el cerebro, sin la extensión del archivo.
func lineaModelo(lineas []string) string {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "MODELO|"); ok {
			return strings.TrimSuffix(resto, ".gguf")
		}
	}
	return ""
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
		s.Estado, s.Detalle = "desconocido", "sin contenedor nwaku-casa"
		return s
	}
	if cont.Estado == "caido" {
		s.Estado, s.Detalle = "caido", "nwaku: "+cont.Detalle
		return s
	}
	switch estadoNodo(lineas) {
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

// estadoNodo lee la línea WAKU| del pulso, la salud que la API
// local del nodo reporta: "listo" si el nodo se dice Ready,
// "no listo" si contestó otra cosa, "" si nadie contestó.
func estadoNodo(lineas []string) string {
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "WAKU|")
		if !ok || resto == "" {
			continue
		}
		if strings.Contains(resto, "\"nodeHealth\":\"Ready\"") {
			return "listo"
		}
		return "no listo"
	}
	return ""
}

// escuchaNodo dice si la línea INFO| del pulso confirma que el
// nodo escucha en su puerto 60000.
func escuchaNodo(lineas []string) bool {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "INFO|"); ok && strings.Contains(resto, "60000") {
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
	n, seg, ok := lineaAPT(lineas)
	if !ok {
		s.Estado, s.Detalle = "desconocido", "no pude leer las actualizaciones pendientes"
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

// lineaAPT lee la línea APT|pendientes|seguridad del pulso y
// devuelve los dos conteos; ok es falso si la línea no vino o
// no trae dos números.
func lineaAPT(lineas []string) (int, int, bool) {
	for _, l := range lineas {
		resto, ok := strings.CutPrefix(l, "APT|")
		if !ok {
			continue
		}
		partes := strings.Split(resto, "|")
		if len(partes) != 2 {
			return 0, 0, false
		}
		n, err1 := strconv.Atoi(partes[0])
		seg, err2 := strconv.Atoi(partes[1])
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		return n, seg, true
	}
	return 0, 0, false
}

// pingImmich dice si la API de Immich contestó pong a su ping.
func pingImmich(lineas []string) bool {
	for _, l := range lineas {
		if resto, ok := strings.CutPrefix(l, "PING|"); ok && strings.Contains(resto, "\"pong\"") {
			return true
		}
	}
	return false
}
