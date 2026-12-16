// La política: qué puede Igor hacer solo y qué necesita autorización.
package security

import (
	"path"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// Politica reúne los interruptores de la ley de la casa. Vive en
// código y en configuración, nunca en el modelo.
type Politica struct {
	// TTL de una aprobación expresa para acciones destructivas:
	// pasada esa ventana, la aprobación caduca y hay que pedirla
	// otra vez. Una aprobación no es un permiso para siempre.
	TTLDestructiva time.Duration
	// Herramientas prohibidas siempre, por nombre, aunque haya
	// aprobación: la lista negra de la casa.
	Prohibidas map[string]bool
	// PatronesProhibidos son los fragmentos de acción que no
	// pasan nunca, aunque haya aprobación (R): la lista la
	// firmó Esequiel el 2026-12-05, tal cual — borrar en
	// recursivo sobre rutas absolutas (el sistema y /Igor),
	// crear sistemas de archivos, volcar sobre dispositivos,
	// apagar o reiniciar la Legion y cambios recursivos de
	// permisos o dueño sobre rutas absolutas. Lo que no está
	// aquí no está prohibido: prohibir de más sería la casa
	// atacando el trabajo de su dueño.
	PatronesProhibidos []string
}

// PoliticaDeLaCasa es la política con la que Igor nace.
func PoliticaDeLaCasa() Politica {
	return Politica{
		TTLDestructiva: 15 * time.Minute,
		Prohibidas:     map[string]bool{},
		PatronesProhibidos: []string{
			"rm -rf /", "rm -fr /",
			"mkfs",
			"of=/dev/", "> /dev/sd",
			"shutdown", "reboot",
			"chmod -R /", "chown -R /",
		},
	}
}

// Prohibida dice si una herramienta está en la lista negra.
func (p Politica) Prohibida(nombre string) bool {
	return p.Prohibidas != nil && p.Prohibidas[nombre]
}

// patronesFirmados son los fragmentos de la lista de la
// casa: se leen por significado (comandoProhibido), no por
// subcadena. Un patrón añadido en configuración que no sea
// de los firmados conserva la lectura por subcadena.
var patronesFirmados = map[string]bool{
	"rm -rf /": true, "rm -fr /": true,
	"mkfs":     true,
	"of=/dev/": true, "> /dev/sd": true,
	"shutdown": true, "reboot": true,
	"chmod -r /": true, "chown -r /": true,
}

// ProhibidoElComando dice si un texto de acción cae en la
// lista prohibida firmada (R), también en sus variantes:
// la lista se lee por significado, no por subcadena exacta
// (repasada 2026-12-15: «rm --recursive --force /»,
// «poweroff» y «tee /dev/sda» pasaban). Bajas familia 2
// (2026-12-15): el verbo prohibido solo cuenta en posición
// de comando de su segmento —«echo reboot» no ejecuta
// nada, y los tokens del comando siguiente no completan el
// patrón del anterior— y el residuo que pasaba («>
// /dev/loop0», «find / -delete», «rm${IFS}-rf${IFS}/») cae.
func (p Politica) ProhibidoElComando(clave string) bool {
	if strings.TrimSpace(clave) == "" {
		return false
	}
	normal := normalizarComando(clave)
	for _, patron := range p.PatronesProhibidos {
		if patronesFirmados[strings.ToLower(strings.TrimSpace(patron))] {
			continue
		}
		if strings.Contains(normal, normalizarComando(patron)) {
			return true
		}
	}
	return comandoProhibido(clave)
}

// ProhibidoEnArgumentos mira cada texto dentro de los
// argumentos: etiqueta inocente no esconde comando firmado.
// El recorrido es por forma (reflexión), no por tipo literal:
// el planificador pasa tools.Argumentos y puede anidar mapas
// o listas nombradas; un type-switch por map[string]any no
// miraba ni el nivel superior en el camino real (bajas
// 2026-12-15, candidata a media). También mira las claves de
// los mapas. Los ciclos se cortan por identidad visitada.
func (p Politica) ProhibidoEnArgumentos(argumentos any) bool {
	return p.prohibidoEnValor(reflect.ValueOf(argumentos), map[identidadValor]bool{})
}

type identidadValor struct {
	tipo reflect.Type
	ptr  uintptr
	len  int // distingue sublistas que comparten arranque
}

func (p Politica) prohibidoEnValor(v reflect.Value, visitados map[identidadValor]bool) bool {
	if !v.IsValid() {
		return false
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			return false
		}
		if v.Kind() == reflect.Pointer {
			id := identidadValor{tipo: v.Type(), ptr: v.Pointer()}
			if visitados[id] {
				return false
			}
			visitados[id] = true
		}
		return p.prohibidoEnValor(v.Elem(), visitados)
	case reflect.String:
		return p.ProhibidoElComando(v.String())
	case reflect.Map:
		if v.IsNil() {
			return false
		}
		id := identidadValor{tipo: v.Type(), ptr: v.Pointer()}
		if visitados[id] {
			return false
		}
		visitados[id] = true
		iter := v.MapRange()
		for iter.Next() {
			if p.prohibidoEnValor(iter.Key(), visitados) || p.prohibidoEnValor(iter.Value(), visitados) {
				return true
			}
		}
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice {
			if v.IsNil() {
				return false
			}
			// []byte es binario, no una lista de textos.
			if v.Type().Elem().Kind() == reflect.Uint8 {
				return p.ProhibidoElComando(string(v.Bytes()))
			}
			if v.Len() > 0 {
				id := identidadValor{tipo: v.Type(), ptr: v.Pointer(), len: v.Len()}
				if visitados[id] {
					return false
				}
				visitados[id] = true
			}
		}
		for i := 0; i < v.Len(); i++ {
			if p.prohibidoEnValor(v.Index(i), visitados) {
				return true
			}
		}
	case reflect.Struct:
		tipo := v.Type()
		for i := 0; i < v.NumField(); i++ {
			if tipo.Field(i).PkgPath != "" {
				continue // campo no exportado: no es argumento
			}
			if p.prohibidoEnValor(v.Field(i), visitados) {
				return true
			}
		}
	}
	return false
}

var (
	reEspacios = regexp.MustCompile(`\s+`)
	reIgual    = regexp.MustCompile(`\s*=\s*`)
	reMayor    = regexp.MustCompile(`\s*>\s*`)
)

func normalizarComando(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "\\", "/")
	for _, r := range []string{"'", "\"", "`"} {
		s = strings.ReplaceAll(s, r, "")
	}
	for _, r := range []string{";", "|", "&", "(", ")", "<"} {
		s = strings.ReplaceAll(s, r, " ")
	}
	s = reIgual.ReplaceAllString(s, "=")
	s = reMayor.ReplaceAllString(s, " > ")
	return strings.TrimSpace(reEspacios.ReplaceAllString(s, " "))
}

// esDispositivo dice si una ruta es un dispositivo de
// bloques (o memoria) sobre el que volcar destruye: sd,
// nvme, loop, mapper, dm, ram... Los de siempre seguros
// (null, stdout, tty, pts, shm) no son volcado.
func esDispositivo(token string) bool {
	t := path.Clean(strings.ToLower(token))
	if !strings.HasPrefix(t, "/dev/") {
		return false
	}
	resto := strings.TrimPrefix(t, "/dev/")
	for _, seguro := range []string{
		"null", "zero", "full", "random", "urandom",
		"stdin", "stdout", "stderr", "tty", "console",
		"ptmx", "pts/", "shm/", "fd/0", "fd/1", "fd/2",
	} {
		if resto == seguro || strings.HasPrefix(resto, seguro) && strings.HasSuffix(seguro, "/") {
			return false
		}
	}
	if strings.HasPrefix(resto, "tty") {
		return false
	}
	for _, exacto := range []string{"mem", "kmem", "root", "port"} {
		if resto == exacto {
			return true
		}
	}
	// Disquetera /dev/fd0, que no es /dev/fd/1.
	if len(resto) > 2 && resto[:2] == "fd" && resto[2] >= '0' && resto[2] <= '9' {
		return true
	}
	for _, prefijo := range []string{
		"sd", "hd", "vd", "xvd", "nvme", "mmcblk", "loop",
		"ram", "zram", "dm-", "mapper/", "md", "sr",
		"disk/", "block/", "rbd", "nbd", "ubi", "mtd",
	} {
		if strings.HasPrefix(resto, prefijo) {
			return true
		}
	}
	return false
}

// tokenComando es una palabra del texto o un operador de
// redirección (redir != "").
type tokenComando struct {
	texto string
	redir string
}

// segmentoComando es un comando entre separadores. pipeAntes
// dice si su entrada viene del segmento anterior por tubería;
// heredocs y herestring guardan la entrada literal conocida.
type segmentoComando struct {
	tokens     []tokenComando
	pipeAntes  bool
	heredocs   []string
	herestring string
}

// analizarComando parte el texto en segmentos de shell:
// separadores y comillas fuera de comillas, sustituciones
// de comando evaluadas al vuelo (echo $(reboot) sí ejecuta
// reboot; echo '$(reboot)' no), ${IFS} sin comillas como
// separador de palabras y comentarios # hasta fin de línea.
func analizarComando(clave string, profundidad int) ([]segmentoComando, bool) {
	runas := []rune(clave)
	var segmentos []segmentoComando
	var actual []tokenComando
	actualPipe := false
	siguientePipe := false
	var palabra strings.Builder
	enPalabra := false
	sustitucionProhibida := false

	type heredocPendiente struct {
		delimitador string
		segmento    int
		cuerpo      strings.Builder
	}
	var pendientes []*heredocPendiente
	herestringPendiente := false

	volcarPalabra := func() {
		if !enPalabra {
			return
		}
		if len(actual) == 0 {
			actualPipe = siguientePipe
			siguientePipe = false
		}
		actual = append(actual, tokenComando{texto: palabra.String()})
		if herestringPendiente {
			// Se anota al cerrar el segmento: el índice es
			// el que ocupará en la lista.
			pendientes = append(pendientes, &heredocPendiente{
				delimitador: "\x00herestring:" + palabra.String(),
				segmento:    len(segmentos),
			})
			herestringPendiente = false
		}
		palabra.Reset()
		enPalabra = false
	}
	volcarSegmento := func() {
		volcarPalabra()
		if len(actual) > 0 {
			segmentos = append(segmentos, segmentoComando{
				tokens: actual, pipeAntes: actualPipe,
			})
			actual = nil
			actualPipe = false
		}
	}
	anadirOperador := func(op string) {
		// Un número pegado al operador es el descriptor
		// (2>), no una palabra.
		if enPalabra {
			soloDigitos := palabra.Len() > 0
			for _, r := range palabra.String() {
				if r < '0' || r > '9' {
					soloDigitos = false
				}
			}
			if soloDigitos {
				palabra.Reset()
				enPalabra = false
			} else {
				volcarPalabra()
			}
		}
		if len(actual) == 0 {
			actualPipe = siguientePipe
			siguientePipe = false
		}
		actual = append(actual, tokenComando{redir: op})
	}
	// extraerParentesis lee desde justo tras «$(» hasta su
	// cierre, respetando comillas y anidamiento.
	extraerParentesis := func(desde int) (string, int) {
		profundidadParen := 1
		i := desde
		for i < len(runas) {
			switch runas[i] {
			case '\\':
				i += 2
				continue
			case '\'':
				i++
				for i < len(runas) && runas[i] != '\'' {
					i++
				}
			case '"':
				i++
				for i < len(runas) && runas[i] != '"' {
					if runas[i] == '\\' {
						i++
					}
					i++
				}
			case '(':
				profundidadParen++
			case ')':
				profundidadParen--
				if profundidadParen == 0 {
					return string(runas[desde:i]), i + 1
				}
			}
			i++
		}
		return string(runas[desde:]), len(runas)
	}
	evaluarSustitucion := func(interior string) {
		if comandoProhibidoEn(interior, profundidad+1) {
			sustitucionProhibida = true
		}
		if !enPalabra {
			enPalabra = true
		}
		palabra.WriteString("sustitucion")
	}

	i := 0
	for i < len(runas) {
		r := runas[i]
		switch {
		case r == ' ' || r == '\t' || r == '\r':
			volcarPalabra()
			i++
		case r == '\n':
			volcarSegmento()
			i++
			// Cuerpos de heredoc: líneas hasta el delimitador.
			for len(pendientes) > 0 {
				p := pendientes[0]
				if strings.HasPrefix(p.delimitador, "\x00herestring:") {
					pendientes = pendientes[1:]
					if p.segmento < len(segmentos) {
						segmentos[p.segmento].herestring =
							strings.TrimPrefix(p.delimitador, "\x00herestring:")
					}
					continue
				}
				fin := i
				for fin < len(runas) && runas[fin] != '\n' {
					fin++
				}
				linea := string(runas[i:fin])
				i = fin
				if i < len(runas) {
					i++ // el salto de línea
				}
				if strings.Trim(linea, " \t") == p.delimitador {
					pendientes = pendientes[1:]
					if p.segmento < len(segmentos) {
						segmentos[p.segmento].heredocs = append(
							segmentos[p.segmento].heredocs, p.cuerpo.String())
					}
					continue
				}
				p.cuerpo.WriteString(linea)
				p.cuerpo.WriteString("\n")
				if fin >= len(runas) {
					pendientes = pendientes[1:]
					if p.segmento < len(segmentos) {
						segmentos[p.segmento].heredocs = append(
							segmentos[p.segmento].heredocs, p.cuerpo.String())
					}
				}
			}
		case r == '#' && !enPalabra:
			for i < len(runas) && runas[i] != '\n' {
				i++
			}
		case r == ';':
			volcarSegmento()
			siguientePipe = false
			i++
		case r == '&':
			if i+1 < len(runas) && runas[i+1] == '>' {
				op := "&>"
				i += 2
				if i < len(runas) && runas[i] == '>' {
					op = "&>>"
					i++
				}
				anadirOperador(op)
			} else {
				volcarSegmento()
				siguientePipe = false
				i++
				if i < len(runas) && runas[i] == '&' {
					i++
				}
			}
		case r == '|':
			volcarSegmento()
			siguientePipe = true
			i++
			if i < len(runas) && runas[i] == '|' {
				siguientePipe = false
				i++
			} else if i < len(runas) && runas[i] == '&' {
				i++
			}
		case r == '(' || r == ')':
			volcarSegmento()
			i++
		case r == '<':
			if i+1 < len(runas) && runas[i+1] == '(' {
				interior, tras := extraerParentesis(i + 2)
				evaluarSustitucion(interior)
				i = tras
			} else if i+2 < len(runas) && runas[i+1] == '<' && runas[i+2] == '<' {
				anadirOperador("<<<")
				herestringPendiente = true
				i += 3
			} else if i+1 < len(runas) && runas[i+1] == '<' {
				anadirOperador("<<")
				i += 2
				if i < len(runas) && runas[i] == '-' {
					i++
				}
				for i < len(runas) && (runas[i] == ' ' || runas[i] == '\t') {
					i++
				}
				var delim strings.Builder
				for i < len(runas) {
					c := runas[i]
					if c == '\'' || c == '"' {
						i++
						for i < len(runas) && runas[i] != c {
							delim.WriteRune(runas[i])
							i++
						}
						if i < len(runas) {
							i++
						}
						continue
					}
					if c == '\\' && i+1 < len(runas) {
						delim.WriteRune(runas[i+1])
						i += 2
						continue
					}
					if c == ' ' || c == '\t' || c == '\n' || c == ';' ||
						c == '&' || c == '|' || c == '<' || c == '>' {
						break
					}
					delim.WriteRune(c)
					i++
				}
				actual = append(actual, tokenComando{texto: delim.String()})
				pendientes = append(pendientes, &heredocPendiente{
					delimitador: delim.String(), segmento: len(segmentos),
				})
			} else if i+1 < len(runas) && runas[i+1] == '>' {
				anadirOperador("<>")
				i += 2
			} else if i+1 < len(runas) && runas[i+1] == '&' {
				anadirOperador("<&")
				i += 2
			} else {
				anadirOperador("<")
				i++
			}
		case r == '>':
			if i+1 < len(runas) && runas[i+1] == '(' {
				interior, tras := extraerParentesis(i + 2)
				evaluarSustitucion(interior)
				i = tras
			} else if i+1 < len(runas) && runas[i+1] == '>' {
				anadirOperador(">>")
				i += 2
			} else if i+1 < len(runas) && runas[i+1] == '|' {
				anadirOperador(">|")
				i += 2
			} else if i+1 < len(runas) && runas[i+1] == '&' {
				anadirOperador(">&")
				i += 2
			} else {
				anadirOperador(">")
				i++
			}
		case r == '\'':
			enPalabra = true
			i++
			for i < len(runas) && runas[i] != '\'' {
				palabra.WriteRune(runas[i])
				i++
			}
			if i < len(runas) {
				i++
			}
		case r == '"' || (r == '$' && i+1 < len(runas) && runas[i+1] == '"'):
			enPalabra = true
			if r == '$' {
				i++
			}
			i++
			for i < len(runas) && runas[i] != '"' {
				c := runas[i]
				if c == '\\' && i+1 < len(runas) &&
					(runas[i+1] == '"' || runas[i+1] == '\\' ||
						runas[i+1] == '$' || runas[i+1] == '`') {
					palabra.WriteRune(runas[i+1])
					i += 2
					continue
				}
				if c == '$' && i+1 < len(runas) && runas[i+1] == '(' {
					if i+2 < len(runas) && runas[i+2] == '(' {
						_, tras := extraerParentesis(i + 2)
						palabra.WriteString("0")
						i = tras
						continue
					}
					interior, tras := extraerParentesis(i + 2)
					evaluarSustitucion(interior)
					i = tras
					continue
				}
				if c == '`' {
					j := i + 1
					for j < len(runas) && runas[j] != '`' {
						j++
					}
					evaluarSustitucion(string(runas[i+1 : j]))
					i = j
					if i < len(runas) {
						i++
					}
					continue
				}
				palabra.WriteRune(c)
				i++
			}
			if i < len(runas) {
				i++
			}
		case r == '`':
			j := i + 1
			for j < len(runas) && runas[j] != '`' {
				j++
			}
			evaluarSustitucion(string(runas[i+1 : j]))
			i = j
			if i < len(runas) {
				i++
			}
		case r == '$':
			restante := string(runas[i:])
			switch {
			case strings.HasPrefix(restante, "$'"):
				enPalabra = true
				i += 2
				for i < len(runas) && runas[i] != '\'' {
					if runas[i] == '\\' && i+1 < len(runas) {
						switch runas[i+1] {
						case 'n':
							palabra.WriteRune('\n')
						case 't':
							palabra.WriteRune('\t')
						default:
							palabra.WriteRune(runas[i+1])
						}
						i += 2
						continue
					}
					palabra.WriteRune(runas[i])
					i++
				}
				if i < len(runas) {
					i++
				}
			case strings.HasPrefix(restante, "$(("):
				_, tras := extraerParentesis(i + 2)
				enPalabra = true
				palabra.WriteString("0")
				i = tras
			case strings.HasPrefix(restante, "$("):
				interior, tras := extraerParentesis(i + 2)
				evaluarSustitucion(interior)
				i = tras
			case strings.HasPrefix(restante, "${IFS"):
				// ${IFS} sin comillas separa palabras igual
				// que un espacio: rm${IFS}-rf${IFS}/ es rm -rf /.
				volcarPalabra()
				if j := strings.Index(restante, "}"); j >= 0 {
					i += len([]rune(restante[:j+1]))
				} else {
					i = len(runas)
				}
			case strings.HasPrefix(restante, "$IFS") &&
				(len(restante) == 4 || !esLetraNombre(rune(restante[4]))):
				volcarPalabra()
				i += 4
			default:
				enPalabra = true
				palabra.WriteRune(r)
				i++
			}
		case r == '\\':
			if i+1 < len(runas) {
				if runas[i+1] != '\n' {
					enPalabra = true
					palabra.WriteRune(runas[i+1])
				}
				i += 2
			} else {
				i++
			}
		default:
			enPalabra = true
			palabra.WriteRune(r)
			i++
		}
	}
	volcarSegmento()
	// Heredocs o herestrings que quedaron sin salto de línea
	// final: su cuerpo conocido se anota igual.
	for _, p := range pendientes {
		if p.segmento >= len(segmentos) {
			continue
		}
		if strings.HasPrefix(p.delimitador, "\x00herestring:") {
			segmentos[p.segmento].herestring =
				strings.TrimPrefix(p.delimitador, "\x00herestring:")
		} else if p.cuerpo.Len() > 0 {
			segmentos[p.segmento].heredocs = append(
				segmentos[p.segmento].heredocs, p.cuerpo.String())
		}
	}
	return segmentos, sustitucionProhibida
}

func esLetraNombre(r rune) bool {
	return r == '_' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' ||
		r >= '0' && r <= '9'
}

// palabrasDeSegmento deja las palabras sin los operadores
// de redirección ni su destino: «rm -rf relativo > /tmp/log»
// no toma /tmp/log como objetivo del rm.
func palabrasDeSegmento(seg segmentoComando) []string {
	var palabras []string
	for i := 0; i < len(seg.tokens); i++ {
		if seg.tokens[i].redir != "" {
			i++ // el destino de la redirección
			continue
		}
		palabras = append(palabras, seg.tokens[i].texto)
	}
	return palabras
}

func baseComando(token string) string {
	return strings.ToLower(path.Base(token))
}

func esAsignacion(token string) bool {
	i := strings.Index(token, "=")
	if i <= 0 {
		return false
	}
	for _, r := range token[:i] {
		if !esLetraNombre(r) {
			return false
		}
	}
	return token[0] == '_' || token[0] >= 'a' && token[0] <= 'z' ||
		token[0] >= 'A' && token[0] <= 'Z'
}

// envolturas ejecutan el comando que les sigue: sudo,
// env, timeout, xargs... y las palabras clave que abren
// un comando (then, do, while...). El verbo prohibido
// tras una envoltura sigue en posición de comando.
var envolturas = map[string]bool{
	"sudo": true, "doas": true, "env": true,
	"command": true, "builtin": true, "exec": true,
	"nohup": true, "nice": true, "time": true,
	"setsid": true, "stdbuf": true, "ionice": true,
	"watch": true, "timeout": true, "xargs": true,
	"coproc": true, "busybox": true, "toybox": true,
	"systemd-run": true, "unshare": true, "setpriv": true,
	"nsenter": true, "chroot": true, "flock": true,
	"then": true, "else": true,
	"elif": true, "do": true, "while": true,
	"until": true, "if": true, "!": true, "{": true,
}

// banderasConArgumento de cada envoltura: su valor no es
// el comando (sudo -u root reboot).
var banderasConArgumento = map[string]map[string]bool{
	"sudo":        {"-u": true, "-g": true, "-h": true, "-p": true, "-c": true, "-t": true, "--user": true, "--group": true, "--host": true, "--prompt": true},
	"doas":        {"-u": true, "-c": true},
	"env":         {"-u": true, "-c": true, "--unset": true, "--chdir": true},
	"exec":        {"-a": true},
	"nice":        {"-n": true, "--adjustment": true},
	"ionice":      {"-c": true, "-n": true, "-p": true},
	"stdbuf":      {"-i": true, "-o": true, "-e": true},
	"watch":       {"-n": true, "--interval": true},
	"timeout":     {"-s": true, "-k": true, "--signal": true, "--kill-after": true},
	"systemd-run": {"--unit": true, "--on-active": true, "--on-calendar": true, "--on-boot": true, "--on-startup": true, "--timer-property": true, "--property": true, "--description": true, "--working-directory": true, "--uid": true, "--gid": true, "--setenv": true, "--machine": true, "--host": true},
	"nsenter":     {"-t": true, "--target": true},
	"flock":       {"-w": true, "--timeout": true},
	"xargs":       {"-i": true, "-n": true, "-p": true, "-l": true, "-s": true, "-d": true, "-a": true, "-e": true, "-j": true, "--replace": true, "--max-args": true, "--max-procs": true, "--max-lines": true, "--max-chars": true, "--delimiter": true, "--arg-file": true, "--eof": true},
}

// comandoDeSegmento devuelve el comando real del segmento
// y sus argumentos, saltando asignaciones y envolturas.
// Sin comando (solo asignaciones, o command -v que solo
// busca) devuelve "".
func comandoDeSegmento(seg segmentoComando) (string, []string) {
	palabras := palabrasDeSegmento(seg)
	i := 0
	for i < len(palabras) {
		if esAsignacion(palabras[i]) {
			i++
			continue
		}
		base := baseComando(palabras[i])
		if !envolturas[base] {
			return base, palabras[i+1:]
		}
		i++
		// Banderas de la envoltura.
		for i < len(palabras) && strings.HasPrefix(palabras[i], "-") &&
			palabras[i] != "-" {
			bandera := strings.ToLower(palabras[i])
			if base == "command" && !strings.HasPrefix(bandera, "--") &&
				strings.Contains(bandera, "v") {
				return "", nil // command -v solo busca, no ejecuta
			}
			if base == "flock" && bandera == "-c" && i+1 < len(palabras) {
				return "eval", []string{palabras[i+1]}
			}
			conValor := banderasConArgumento[base][bandera]
			i++
			if conValor && i < len(palabras) {
				i++
			}
		}
		if (base == "timeout" || base == "chroot" || base == "flock") &&
			i < len(palabras) {
			i++ // duración, raíz o cerrojo: no es el comando
		}
		if base == "flock" && i+1 < len(palabras) && palabras[i] == "-c" {
			return "eval", []string{palabras[i+1]}
		}
	}
	return "", nil
}

// banderasSegmento lee recursivo/forzado y objetivos
// absolutos solo dentro de los argumentos del comando.
// Tras -- todo es nombre de archivo. En chmod/chown el
// recursivo es -R: -r quita lectura y no cae.
func banderasSegmento(args []string, rMinusculaRecursiva bool) (recursivo, forzado bool, absolutos []string) {
	soloOperandos := false
	for _, tok := range args {
		switch {
		case !soloOperandos && tok == "--":
			soloOperandos = true
		case !soloOperandos && tok == "--recursive":
			recursivo = true
		case !soloOperandos && tok == "--force":
			forzado = true
		case !soloOperandos && strings.HasPrefix(tok, "-") &&
			!strings.HasPrefix(tok, "--") && len(tok) > 1:
			if strings.Contains(tok, "R") ||
				rMinusculaRecursiva && strings.Contains(tok, "r") {
				recursivo = true
			}
			if strings.Contains(tok, "f") {
				forzado = true
			}
		case esRutaAbsoluta(tok):
			absolutos = append(absolutos, tok)
		}
	}
	return recursivo, forzado, absolutos
}

func esRutaAbsoluta(tok string) bool {
	menor := strings.ToLower(tok)
	return strings.HasPrefix(tok, "/") || tok == "~" ||
		strings.HasPrefix(tok, "~/") || menor == "$home" ||
		strings.HasPrefix(menor, "$home/") ||
		menor == "${home}" || strings.HasPrefix(menor, "${home}/")
}

func operandos(args []string) []string {
	var ops []string
	soloOperandos := false
	for _, tok := range args {
		if !soloOperandos && tok == "--" {
			soloOperandos = true
			continue
		}
		if !soloOperandos && strings.HasPrefix(tok, "-") && tok != "-" {
			continue
		}
		ops = append(ops, tok)
	}
	return ops
}

var shells = map[string]bool{
	"sh": true, "bash": true, "dash": true, "zsh": true,
	"ksh": true, "ash": true, "fish": true,
}

// interiorShellC devuelve el texto de un -c de shell o su
// («bash -lc 'reboot'», «su root -c reboot»). En un shell
// con archivo, el -c es del archivo, no del shell.
func interiorShellC(comando string, args []string) (string, bool) {
	for i, tok := range args {
		if comando != "su" && !strings.HasPrefix(tok, "-") {
			return "", false
		}
		if tok == "-c" || strings.HasPrefix(tok, "-") &&
			!strings.HasPrefix(tok, "--") && strings.Contains(tok[1:], "c") {
			if i+1 < len(args) {
				return args[i+1], true
			}
			return "", false
		}
	}
	return "", false
}

// salidaLiteralDeSegmento es lo que un echo/printf de
// literales o un heredoc pondría en la tubería: si eso
// entra en un shell, es el script que corre.
func salidaLiteralDeSegmento(seg segmentoComando) (string, bool) {
	if len(seg.heredocs) > 0 {
		return strings.Join(seg.heredocs, "\n"), true
	}
	comando, args := comandoDeSegmento(seg)
	switch comando {
	case "echo":
		for len(args) > 0 && (args[0] == "-n" || args[0] == "-e" || args[0] == "-E") {
			args = args[1:]
		}
		return strings.Join(args, " "), true
	case "printf":
		if len(args) == 0 {
			return "", true
		}
		formato := args[0]
		resto := args[1:]
		for _, marca := range []string{"%s", "%b"} {
			for strings.Contains(formato, marca) && len(resto) > 0 {
				formato = strings.Replace(formato, marca, resto[0], 1)
				resto = resto[1:]
			}
		}
		formato = strings.ReplaceAll(formato, `\n`, "\n")
		formato = strings.ReplaceAll(formato, `\t`, " ")
		return formato, true
	}
	return "", false
}

// interiorEjecutor devuelve el comando que un ejecutor
// remoto corre en destino: ssh, docker exec/run (y
// compose) y kubectl exec/run. Salta banderas con valor y
// el operando destino (host, contenedor, imagen, pod).
func interiorEjecutor(comando string, args []string) (string, bool) {
	saltar := func(args []string, conValor map[string]bool, operandos int) []string {
		i := 0
		for i < len(args) {
			tok := args[i]
			if tok == "--" {
				i++
				break
			}
			if strings.HasPrefix(tok, "-") && tok != "-" {
				bandera := strings.ToLower(tok)
				i++
				if conValor[bandera] && i < len(args) {
					i++
				}
				continue
			}
			if operandos > 0 {
				operandos--
				i++
				continue
			}
			break
		}
		if i >= len(args) {
			return nil
		}
		resto := args[i:]
		if len(resto) > 0 && resto[0] == "--" {
			resto = resto[1:]
		}
		return resto
	}
	conValorSSH := map[string]bool{}
	for _, b := range []string{"-b", "-c", "-d", "-e", "-f", "-i", "-j", "-l", "-m", "-o", "-p", "-q", "-r", "-s", "-w"} {
		conValorSSH[b] = true
	}
	conValorDocker := map[string]bool{}
	for _, b := range []string{"-e", "-u", "-w", "-v", "-p", "--env", "--user", "--workdir", "--volume", "--publish", "--name", "--network", "--restart", "--entrypoint", "--hostname", "--memory", "--cpus", "--platform", "--label", "--mount", "--add-host", "--dns", "--ip", "--runtime", "--cap-add", "--cap-drop", "--device", "--expose", "--group-add", "--host", "--context", "-h", "--file", "-f", "--project-name", "--profile"} {
		conValorDocker[b] = true
	}
	conValorKubectl := map[string]bool{
		"-n": true, "-c": true, "--namespace": true,
		"--container": true, "--image": true, "--context": true,
		"--kubeconfig": true, "--server": true, "--user": true,
	}
	switch comando {
	case "ssh":
		resto := saltar(args, conValorSSH, 1)
		return strings.Join(resto, " "), len(resto) > 0
	case "docker":
		resto := saltar(args, conValorDocker, 0)
		if len(resto) == 0 {
			return "", false
		}
		if strings.ToLower(resto[0]) == "compose" {
			resto = saltar(resto[1:], conValorDocker, 0)
			if len(resto) == 0 {
				return "", false
			}
		}
		switch strings.ToLower(resto[0]) {
		case "exec", "run":
			interior := saltar(resto[1:], conValorDocker, 1)
			return strings.Join(interior, " "), len(interior) > 0
		}
	case "kubectl":
		resto := saltar(args, conValorKubectl, 0)
		if len(resto) > 0 {
			switch strings.ToLower(resto[0]) {
			case "exec", "run":
				interior := saltar(resto[1:], conValorKubectl, 1)
				return strings.Join(interior, " "), len(interior) > 0
			}
		}
	}
	return "", false
}

func comandoProhibido(clave string) bool {
	return comandoProhibidoEn(clave, 0)
}

func comandoProhibidoEn(clave string, profundidad int) bool {
	if profundidad > 8 {
		return true // anidamiento absurdo: la puerta cierra
	}
	segmentos, sustitucion := analizarComando(clave, profundidad)
	if sustitucion {
		return true
	}
	for idx, seg := range segmentos {
		// Volcar sobre un dispositivo por redirección, en
		// cualquier segmento: echo x > /dev/loop0.
		for i, tok := range seg.tokens {
			switch tok.redir {
			case ">", ">>", ">|", "&>", "&>>", "<>", ">&":
				if i+1 < len(seg.tokens) &&
					esDispositivo(seg.tokens[i+1].texto) {
					return true
				}
			}
		}
		comando, args := comandoDeSegmento(seg)
		if comando == "" {
			continue
		}
		// Un shell o su con -c, y eval, ejecutan su texto.
		if shells[comando] || comando == "su" {
			if interior, ok := interiorShellC(comando, args); ok {
				if comandoProhibidoEn(interior, profundidad+1) {
					return true
				}
				continue
			}
		}
		if shells[comando] {
			// Entrada literal conocida: heredoc, herestring
			// o tubería desde un echo/printf de literales.
			for _, cuerpo := range seg.heredocs {
				if comandoProhibidoEn(cuerpo, profundidad+1) {
					return true
				}
			}
			if seg.herestring != "" &&
				comandoProhibidoEn(seg.herestring, profundidad+1) {
				return true
			}
			if seg.pipeAntes && idx > 0 {
				if literal, ok := salidaLiteralDeSegmento(segmentos[idx-1]); ok &&
					comandoProhibidoEn(literal, profundidad+1) {
					return true
				}
			}
			continue
		}
		if comando == "eval" {
			if comandoProhibidoEn(strings.Join(args, " "), profundidad+1) {
				return true
			}
			continue
		}
		// Ejecutores que corren el texto en otra máquina o
		// contenedor: ssh legion reboot apaga la Legion
		// igual que reboot a secas.
		if interior, ok := interiorEjecutor(comando, args); ok {
			if comandoProhibidoEn(interior, profundidad+1) {
				return true
			}
			continue
		}
		if comando == "virsh" {
			for i := 0; i < len(args); i++ {
				if strings.HasPrefix(args[i], "-") {
					if strings.ToLower(args[i]) == "-c" ||
						strings.ToLower(args[i]) == "--connect" {
						i++
					}
					continue
				}
				switch strings.ToLower(args[i]) {
				case "reboot", "shutdown", "destroy", "poweroff":
					return true
				}
				break
			}
			continue
		}
		switch {
		case comando == "poweroff" || comando == "halt" ||
			comando == "shutdown" || comando == "reboot":
			return true
		case comando == "init" || comando == "telinit":
			for _, tok := range args {
				if tok == "0" || tok == "6" {
					return true
				}
			}
		case comando == "systemctl" || comando == "loginctl":
			// El verbo es el primer argumento sin bandera:
			// systemctl status reboot.service no reinicia.
			for i := 0; i < len(args); i++ {
				tok := args[i]
				if strings.HasPrefix(tok, "-") {
					switch strings.ToLower(tok) {
					case "-h", "--host", "-m", "--machine",
						"--root", "--image":
						i++ // su valor no es el verbo
					}
					continue
				}
				switch strings.ToLower(tok) {
				case "reboot", "poweroff", "halt", "kexec":
					return true
				}
				break
			}
		case comando == "mkfs" || strings.HasPrefix(comando, "mkfs.") ||
			comando == "mke2fs" || comando == "mkswap":
			return true
		case comando == "dd":
			// «of = /dev/sdb» con espacios también vuelca.
			unido := strings.Join(args, "")
			menor := strings.ToLower(unido)
			for desde := 0; ; {
				i := strings.Index(menor[desde:], "of=")
				if i < 0 {
					break
				}
				if esDispositivo(unido[desde+i+3:]) {
					return true
				}
				desde += i + 3
			}
		case comando == "tee" || comando == "truncate" ||
			comando == "shred":
			for _, op := range operandos(args) {
				if esDispositivo(op) {
					return true
				}
			}
		case comando == "cp" || comando == "mv" || comando == "install":
			// El destino es el último operando o el de -t:
			// leer el dispositivo (cp /dev/sda imagen) no
			// es volcar.
			for i, tok := range args {
				if tok == "-t" && i+1 < len(args) &&
					esDispositivo(args[i+1]) {
					return true
				}
				if strings.HasPrefix(strings.ToLower(tok),
					"--target-directory=") &&
					esDispositivo(tok[len("--target-directory="):]) {
					return true
				}
			}
			if ops := operandos(args); len(ops) > 0 &&
				esDispositivo(ops[len(ops)-1]) {
				return true
			}
		case comando == "rm":
			recursivo, forzado, absolutos := banderasSegmento(args, true)
			if recursivo && forzado && len(absolutos) > 0 {
				return true
			}
		case comando == "chmod" || comando == "chown":
			recursivo, _, absolutos := banderasSegmento(args, false)
			if recursivo && len(absolutos) > 0 {
				return true
			}
		case comando == "find":
			if findProhibido(args) {
				return true
			}
		}
	}
	return false
}

// findProhibido: borrar en recursivo sobre ruta absoluta
// por la puerta de find («find / -delete», «find / -exec
// rm {} +») es el rm firmado con otro nombre.
func findProhibido(args []string) bool {
	absoluta := false
	for i, tok := range args {
		menor := strings.ToLower(tok)
		if !strings.HasPrefix(tok, "-") && tok != "!" {
			if esRutaAbsoluta(tok) {
				absoluta = true
			}
			continue
		}
		if !absoluta {
			continue
		}
		switch menor {
		case "-delete":
			return true
		case "-exec", "-execdir", "-ok", "-okdir":
			if i+1 < len(args) && baseComando(args[i+1]) == "rm" {
				return true
			}
		}
	}
	return false
}
