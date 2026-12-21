package remote

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"html"
	"io"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Las manos completas del correo (fallo de Esequiel,
// 2026-12-14): leer, archivar y marcar leído, SIN
// borrar, sin enviar, sin desuscribir. Van por doveadm
// dentro del contenedor poste en la Legion, por el
// brazo: nivel IMAP, índices al día, nada de mover
// archivos Maildir a mano.
//
// Fronteras duras, en el código y no solo en el papel:
//   - archivar y marcar exigen lote nombrado (uids);
//     no hay «todo» ni comodines.
//   - lote máximo 50; buzón de la lista de la casa.
//   - no existe mano de borrar, enviar ni desuscribir.

var buzonesCasa = map[string]bool{
	"ezekiel": true, "yolaymis": true, "dafne": true,
	"daniela": true, "postmaster": true,
}

const loteMaximoCorreo = 50

// ErrCorreoSinEfecto marca el fallo ANTES del verbo: el
// transporte pre-efecto (mailbox status de UIDVALIDITY, el
// fetch que revisa el lote) cayó y el buzón no se tocó.
// Solo esos sitios envuelven con el centinela; UIDVALIDITY
// cambiada, el rechazo definitivo del lote, el error del
// propio verbo (ambiguo: pudo aplicar) y la verificación
// post-verbo NO lo llevan. Quien aprueba puede restaurar
// la propuesta solo ante este centinela (2026-12-15: el
// mailbox status fuera de la allowlist sudo de la Legion
// quemaba la aprobación sin haber marcado nada).
var ErrCorreoSinEfecto = errors.New("sin efecto: el verbo de correo no se ejecutó")

// CorreoResumen es un correo visto por la mano de listar.
type CorreoResumen struct {
	UID     int    `json:"uid"`
	De      string `json:"de"`
	Asunto  string `json:"asunto"`
	Fecha   string `json:"fecha"`
	Leido   bool   `json:"leido"`
	Dominio string `json:"dominio"`
	// GUID es la identidad del correo en Dovecot: sobrevive
	// al movimiento entre carpetas, a diferencia del uid.
	GUID string `json:"guid,omitempty"`
	// Phishing: nombre visible reclama una marca y el
	// dominio no concuerda (regla 2026-12-14, phishing.go).
	Phishing bool   `json:"phishing,omitempty"`
	Motivo   string `json:"motivo,omitempty"`
	// Marca es la marca reclamada sin concordancia
	// (robinhood, paypal...), vacía si no hay phishing.
	Marca string `json:"marca,omitempty"`
}

// CorreoLeido es un correo abierto por la mano de leer.
type CorreoLeido struct {
	CorreoResumen
	Cuerpo string `json:"cuerpo"`
}

func validarBuzon(buzon string) (string, error) {
	buzon = strings.ToLower(strings.TrimSpace(buzon))
	if buzon == "" {
		buzon = "ezekiel"
	}
	if !buzonesCasa[buzon] {
		return "", fmt.Errorf("buzón %q no es de la casa", buzon)
	}
	return buzon, nil
}

func validarUIDs(uids []int) (string, error) {
	if len(uids) == 0 {
		return "", fmt.Errorf("lote vacío: archivar y marcar exigen uids nombrados")
	}
	if len(uids) > loteMaximoCorreo {
		return "", fmt.Errorf("lote de %d pasa el máximo de %d", len(uids), loteMaximoCorreo)
	}
	partes := make([]string, len(uids))
	vistos := map[int]bool{}
	for i, uid := range uids {
		if vistos[uid] {
			return "", fmt.Errorf("uid repetido en el lote: %d", uid)
		}
		vistos[uid] = true
		if uid <= 0 {
			return "", fmt.Errorf("uid inválido: %d", uid)
		}
		partes[i] = strconv.Itoa(uid)
	}
	return strings.Join(partes, ","), nil
}

// doveadm compone el comando dentro de poste. Todo lo
// variable ya viene validado (buzón de lista, uids
// numéricos): nada del motor entra crudo en la orden.
func doveadm(buzon, resto string) string {
	return "sudo -n /usr/bin/docker exec poste doveadm " + resto +
		" -u " + buzon + "@penabarro.com"
}

var reCampoFetch = regexp.MustCompile(`(?m)^(uid|guid|hdr\.from|hdr\.subject|hdr\.content-type|hdr\.content-transfer-encoding|date\.received|flags|body): ?`)

// interpretarFetch lee la salida de doveadm fetch: bloques
// separados por una línea form-feed, campos «clave: valor»
// con continuaciones indentadas. El body va último y, una
// vez empezado, todo es cuerpo — incluido un \f en su
// interior, que antes partía el bloque y perdía el resto
// (bajas familia 6). Un campo repetido en la cabecera del
// bloque lo invalida: dos remitentes no se resuelven
// quedándose con el primero.
func interpretarFetch(salida string) []map[string]string {
	var bloques []map[string]string
	campos := map[string]string{}
	clave := ""
	enCuerpo, duplicado := false, false
	cerrar := func() {
		if uid, err := strconv.Atoi(campos["uid"]); err == nil && uid > 0 && !duplicado {
			bloques = append(bloques, campos)
		}
		campos = map[string]string{}
		clave, enCuerpo, duplicado = "", false, false
	}
	for _, linea := range strings.Split(salida, "\n") {
		linea = strings.TrimSuffix(linea, "\r")
		if linea == "\f" && !enCuerpo {
			cerrar()
			continue
		}
		if enCuerpo {
			campos["body"] += "\n" + linea
			continue
		}
		if m := reCampoFetch.FindStringSubmatchIndex(linea); m != nil && m[0] == 0 {
			nueva := linea[m[2]:m[3]]
			if _, existe := campos[nueva]; existe {
				duplicado = true
				clave = ""
				continue
			}
			clave = nueva
			if clave == "body" {
				campos[clave] = linea[m[1]:]
				enCuerpo = true
			} else {
				campos[clave] = strings.TrimSpace(linea[m[1]:])
			}
		} else if clave != "" && (strings.HasPrefix(linea, " ") || strings.HasPrefix(linea, "\t")) {
			campos[clave] += " " + strings.TrimSpace(linea)
		}
	}
	cerrar()
	return bloques
}

// convertirCharset pasa bytes de un charset de correo a
// UTF-8. Conocidos: utf-8, us-ascii, iso-8859-1/15 y
// windows-1252; otro se lee como latin-1 y se declara no
// conocido para que el lector lo diga, no lo esconda.
func convertirCharset(datos []byte, charset string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(charset)) {
	case "", "utf-8", "utf8", "us-ascii", "ascii":
		if utf8.Valid(datos) {
			return string(datos), true
		}
		return latin1AUTF8(datos), true
	case "iso-8859-1", "iso8859-1", "iso88591", "latin1", "iso-8859-15", "latin9":
		return latin1AUTF8(datos), true
	case "windows-1252", "cp1252", "x-cp1252":
		return cp1252AUTF8(datos), true
	default:
		return latin1AUTF8(datos), false
	}
}

func latin1AUTF8(datos []byte) string {
	runas := make([]rune, len(datos))
	for i, b := range datos {
		runas[i] = rune(b)
	}
	return string(runas)
}

var cp1252Altos = map[byte]rune{
	0x80: '€', 0x82: '‚', 0x83: 'ƒ', 0x84: '„', 0x85: '…',
	0x86: '†', 0x87: '‡', 0x88: 'ˆ', 0x89: '‰', 0x8A: 'Š',
	0x8B: '‹', 0x8C: 'Œ', 0x8E: 'Ž', 0x91: '‘', 0x92: '’',
	0x93: '“', 0x94: '”', 0x95: '•', 0x96: '–', 0x97: '—',
	0x98: '˜', 0x99: '™', 0x9A: 'š', 0x9B: '›', 0x9C: 'œ',
	0x9E: 'ž', 0x9F: 'Ÿ',
}

func cp1252AUTF8(datos []byte) string {
	runas := make([]rune, len(datos))
	for i, b := range datos {
		if r, ok := cp1252Altos[b]; ok {
			runas[i] = r
		} else {
			runas[i] = rune(b)
		}
	}
	return string(runas)
}

var reEncodedWordB = regexp.MustCompile(`(?i)(=\?[^?]+\?B\?)([A-Za-z0-9+/=]+)(\?=)`)

func decodificarCabecera(s string) string {
	// Bytes crudos no UTF-8 (latin-1/cp1252 sin encoded-word)
	// se convierten antes: salían como UTF-8 inválido.
	if !utf8.ValidString(s) {
		s = cp1252AUTF8([]byte(s))
	}
	// Encoded-word con relleno base64 de más (campo
	// 2026-12-15: «====»): se normaliza el relleno antes
	// de decodificar; sin esto el asunto salía crudo.
	s = reEncodedWordB.ReplaceAllStringFunc(s, func(m string) string {
		partes := reEncodedWordB.FindStringSubmatch(m)
		carga := strings.TrimRight(partes[2], "=")
		for len(carga)%4 != 0 {
			carga += "="
		}
		return partes[1] + carga + partes[3]
	})
	dec := &mime.WordDecoder{CharsetReader: func(charset string, entrada io.Reader) (io.Reader, error) {
		datos, err := io.ReadAll(entrada)
		if err != nil {
			return nil, err
		}
		texto, conocido := convertirCharset(datos, charset)
		if !conocido {
			return nil, fmt.Errorf("charset %q no conocido", charset)
		}
		return strings.NewReader(texto), nil
	}}
	if limpio, err := dec.DecodeHeader(s); err == nil {
		return limpio
	}
	return s
}

func tieneFlag(flags, buscada string) bool {
	for _, f := range strings.Fields(flags) {
		if f == buscada {
			return true
		}
	}
	return false
}
func resumenDe(campos map[string]string) CorreoResumen {
	uid, _ := strconv.Atoi(campos["uid"])
	de := decodificarCabecera(campos["hdr.from"])
	dominio := dominioDeFrom(campos["hdr.from"])
	if dominio == "" {
		dominio = dominioDeFrom(de)
	}
	motivo, marca := detectarPhishingMarca(de, dominio, decodificarCabecera(campos["hdr.subject"]))
	return CorreoResumen{
		UID:      uid,
		De:       de,
		Asunto:   decodificarCabecera(campos["hdr.subject"]),
		Fecha:    campos["date.received"],
		Leido:    tieneFlag(campos["flags"], `\Seen`),
		Dominio:  dominio,
		GUID:     campos["guid"],
		Phishing: motivo != "",
		Motivo:   motivo,
		Marca:    marca,
	}
}

// uidsDeBusqueda lee la salida de doveadm search: una
// línea por correo, «guid uid» en el poste real (el guid
// del buzón, 32 hex) — el fixture viejo inventó uid solo
// y la mano nació rota en campo (2026-12-15). Se acepta
// también uid solo; cualquier otra forma, o uid
// duplicado, es ilegible declarado.
func uidsDeBusqueda(salida string) ([]int, error) {
	var uids []int
	vistos := map[int]bool{}
	for _, linea := range strings.Split(salida, "\n") {
		campos := strings.Fields(linea)
		if len(campos) == 0 {
			continue
		}
		textoUID := campos[0]
		if len(campos) == 2 {
			if !esGUIDBuzon(campos[0]) {
				return nil, fmt.Errorf("la búsqueda de uids devolvió algo ilegible o duplicado: %q", linea)
			}
			textoUID = campos[1]
		} else if len(campos) != 1 {
			return nil, fmt.Errorf("la búsqueda de uids devolvió algo ilegible o duplicado: %q", linea)
		}
		uid, err := strconv.Atoi(textoUID)
		if err != nil || uid <= 0 || vistos[uid] {
			return nil, fmt.Errorf("la búsqueda de uids devolvió algo ilegible o duplicado: %q", linea)
		}
		vistos[uid] = true
		uids = append(uids, uid)
	}
	return uids, nil
}

func esGUIDBuzon(s string) bool {
	if len(s) != 32 {
		return false
	}
	for _, r := range s {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}

// ListarCorreo lista los correos más recientes de la
// bandeja: remitente, asunto, fecha y si está leído.
// Solo lectura.
func (b *Brazo) ListarCorreo(ctx context.Context, buzon string, limite int) ([]CorreoResumen, error) {
	buzon, err := validarBuzon(buzon)
	if err != nil {
		return nil, err
	}
	if limite <= 0 {
		limite = 30
	}
	// Tope 1001: el parte diario pide 1000+1 de centinela
	// para saber si la lista viene truncada y declararlo.
	if limite > 1001 {
		limite = 1001
	}
	// Primero solo uids (salida chica por correo); traer
	// cabeceras de todo el INBOX para recortar después era
	// orden sin tope.
	salida, err := b.ejecutar(ctx, doveadm(buzon, "search mailbox INBOX all"))
	if err != nil {
		return nil, fmt.Errorf("la mano de listar correo no pudo en la Legion: %w", err)
	}
	uids, err := uidsDeBusqueda(salida)
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.IntSlice(uids)))
	if len(uids) > limite {
		uids = uids[:limite]
	}
	if len(uids) == 0 {
		return nil, nil
	}
	partes := make([]string, len(uids))
	for i, uid := range uids {
		partes[i] = strconv.Itoa(uid)
	}
	salida, err = b.ejecutar(ctx, doveadm(buzon,
		`fetch "uid hdr.from hdr.subject date.received flags" mailbox INBOX uid `+strings.Join(partes, ",")))
	if err != nil {
		return nil, fmt.Errorf("la mano de listar correo no pudo en la Legion: %w", err)
	}
	var lista []CorreoResumen
	for _, campos := range interpretarFetch(salida) {
		lista = append(lista, resumenDe(campos))
	}
	// Lista corta sin declarar era servir media bandeja como
	// si fuera la pedida (bajas familia 6): o vienen todos
	// los uids pedidos, o se dice.
	if len(lista) != len(uids) {
		return nil, fmt.Errorf("lista de correo incompleta: pedí %d uids y volvieron %d", len(uids), len(lista))
	}
	pedidos := map[int]bool{}
	for _, uid := range uids {
		pedidos[uid] = true
	}
	for _, r := range lista {
		if !pedidos[r.UID] {
			return nil, fmt.Errorf("lista de correo distinta: volvió uid %d no pedido", r.UID)
		}
		delete(pedidos, r.UID)
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].UID > lista[j].UID })
	return lista, nil
}

// recortarRunas acota s a max runas sin partir la que
// cae en el borde: el corte por bytes dejaba media runa
// multibyte al final (bajas familia 3). Dice si recortó.
func recortarRunas(s string, max int) (string, bool) {
	n := 0
	for i := range s {
		if n == max {
			return s[:i], true
		}
		n++
	}
	return s, false
}

// LeerCorreo abre un correo nombrado por su uid y
// devuelve cabecera y cuerpo (recortado a 6000
// caracteres: la ventana del motor manda).
func (b *Brazo) LeerCorreo(ctx context.Context, buzon string, uid int) (CorreoLeido, error) {
	buzon, err := validarBuzon(buzon)
	if err != nil {
		return CorreoLeido{}, err
	}
	if uid <= 0 {
		return CorreoLeido{}, fmt.Errorf("uid inválido: %d", uid)
	}
	salida, err := b.ejecutar(ctx, doveadm(buzon,
		fmt.Sprintf(`fetch "uid hdr.from hdr.subject hdr.content-type hdr.content-transfer-encoding date.received flags body" mailbox INBOX uid %d`, uid)))
	if err != nil {
		return CorreoLeido{}, fmt.Errorf("la mano de leer correo no pudo en la Legion: %w", err)
	}
	bloques := interpretarFetch(salida)
	if len(bloques) == 0 {
		return CorreoLeido{}, fmt.Errorf("no existe el correo uid %d en %s", uid, buzon)
	}
	if len(bloques) != 1 || resumenDe(bloques[0]).UID != uid {
		return CorreoLeido{}, fmt.Errorf("la lectura del uid %d devolvió %d bloques o otro uid", uid, len(bloques))
	}
	leido := CorreoLeido{CorreoResumen: resumenDe(bloques[0]),
		Cuerpo: decodificarCuerpo(bloques[0]["body"],
			bloques[0]["hdr.content-type"], bloques[0]["hdr.content-transfer-encoding"])}
	if cuerpo, recortado := recortarRunas(leido.Cuerpo, 6000); recortado {
		leido.Cuerpo = cuerpo + "\n[recortado]"
	}
	return leido, nil
}

// decodificarCuerpo sirve el cuerpo legible, no el MIME
// crudo: base64 y quoted-printable se decodifican, el
// charset se pasa a UTF-8, en multipart manda la parte de
// texto y los adjuntos se nombran en vez de volcar su
// base64 (bajas familia 6). Lo que no se sabe decodificar
// se declara en el propio texto.
func decodificarCuerpo(cuerpo, tipoContenido, codificacion string) string {
	tipo, params, err := mime.ParseMediaType(strings.TrimSpace(tipoContenido))
	if err != nil || tipo == "" {
		tipo, params = "text/plain", map[string]string{}
		if limite := inferirLimite(cuerpo); limite != "" {
			tipo, params = "multipart/mixed", map[string]string{"boundary": limite}
		}
	}
	if strings.HasPrefix(tipo, "multipart/") {
		return decodificarMultipart(cuerpo, params["boundary"])
	}
	datos, aviso := decodificarTransferencia(cuerpo, codificacion)
	if aviso != "" {
		return aviso + "\n" + cuerpo
	}
	if tipo == "text/html" {
		texto, conocido := convertirCharset(datos, params["charset"])
		if !conocido {
			texto = "[charset " + params["charset"] + " no conocido; se muestra como latin-1]\n" + texto
		}
		return textoDeHTML(texto)
	}
	if tipo != "text/plain" {
		return "[correo sin texto: parte " + tipo + " no mostrada]"
	}
	texto, conocido := convertirCharset(datos, params["charset"])
	if !conocido {
		return "[charset " + params["charset"] + " no conocido; se muestra como latin-1]\n" + texto
	}
	return texto
}

func decodificarTransferencia(cuerpo, codificacion string) ([]byte, string) {
	switch strings.ToLower(strings.TrimSpace(codificacion)) {
	case "", "7bit", "8bit", "binary":
		return []byte(cuerpo), ""
	case "base64":
		limpio := strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\r' || r == '\n' {
				return -1
			}
			return r
		}, cuerpo)
		datos, err := base64.StdEncoding.DecodeString(limpio)
		if err != nil {
			if datos2, err2 := base64.RawStdEncoding.DecodeString(limpio); err2 == nil {
				return datos2, ""
			}
			return nil, "[cuerpo base64 ilegible: se muestra crudo]"
		}
		return datos, ""
	case "quoted-printable":
		datos, err := io.ReadAll(quotedprintable.NewReader(strings.NewReader(cuerpo)))
		if err != nil {
			return nil, "[cuerpo quoted-printable ilegible: se muestra crudo]"
		}
		return datos, ""
	default:
		return nil, "[codificación " + codificacion + " no conocida: se muestra crudo]"
	}
}

func inferirLimite(cuerpo string) string {
	lineas := strings.Split(cuerpo, "\n")
	for i, linea := range lineas {
		linea = strings.TrimSpace(linea)
		if !strings.HasPrefix(linea, "--") || len(linea) < 4 || strings.Contains(linea, " ") {
			continue
		}
		for _, siguiente := range lineas[i+1:] {
			if strings.TrimSpace(siguiente) == "" {
				break
			}
			if strings.HasPrefix(strings.ToLower(siguiente), "content-type:") {
				return strings.TrimSuffix(strings.TrimPrefix(linea, "--"), "--")
			}
		}
	}
	return ""
}

func decodificarMultipart(cuerpo, limite string) string {
	if limite == "" {
		return "[correo multipart sin boundary: no decodificado]\n" + cuerpo
	}
	lector := multipart.NewReader(strings.NewReader(cuerpo), limite)
	var textos, adjuntos []string
	htmlTexto := ""
	for {
		parte, err := lector.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "[correo multipart ilegible: " + err.Error() + "]\n" + cuerpo
		}
		datos, err := io.ReadAll(io.LimitReader(parte, 4<<20))
		if err != nil {
			return "[parte del correo ilegible: " + err.Error() + "]"
		}
		tipo, params, _ := mime.ParseMediaType(parte.Header.Get("Content-Type"))
		if tipo == "" {
			tipo = "text/plain"
		}
		disposicion, dispParams, _ := mime.ParseMediaType(parte.Header.Get("Content-Disposition"))
		nombre := dispParams["filename"]
		if nombre == "" {
			nombre = params["name"]
		}
		if disposicion == "attachment" || nombre != "" {
			if nombre == "" {
				nombre = "sin nombre"
			}
			adjuntos = append(adjuntos, "[adjunto: "+nombre+" ("+tipo+")]")
			continue
		}
		switch {
		case strings.HasPrefix(tipo, "multipart/"):
			textos = append(textos, decodificarMultipart(string(datos), params["boundary"]))
		case tipo == "text/plain":
			textos = append(textos, decodificarCuerpo(string(datos),
				parte.Header.Get("Content-Type"), parte.Header.Get("Content-Transfer-Encoding")))
		case tipo == "text/html":
			if htmlTexto == "" {
				htmlTexto = decodificarCuerpo(string(datos),
					parte.Header.Get("Content-Type"), parte.Header.Get("Content-Transfer-Encoding"))
			}
		default:
			adjuntos = append(adjuntos, "[parte no textual: "+tipo+"]")
		}
	}
	texto := strings.TrimSpace(strings.Join(textos, "\n"))
	if texto == "" {
		texto = strings.TrimSpace(htmlTexto)
	}
	if texto == "" && len(adjuntos) == 0 {
		texto = "[correo sin parte de texto legible]"
	}
	if len(adjuntos) > 0 {
		if texto != "" {
			texto += "\n"
		}
		texto += strings.Join(adjuntos, "\n")
	}
	return texto
}

var reEtiquetaHTML = regexp.MustCompile(`(?is)<[^>]+>`)

func textoDeHTML(s string) string {
	s = strings.ReplaceAll(s, "<br>", "\n")
	s = strings.ReplaceAll(s, "<br/>", "\n")
	s = strings.ReplaceAll(s, "</p>", "\n\n")
	s = reEtiquetaHTML.ReplaceAllString(s, "")
	return strings.TrimSpace(html.UnescapeString(s))
}

// revisarLote trae los remitentes del lote y aplica la
// frontera: lote completo o nada. (smart-tag.net dejó de
// ser intocable por fallo de Esequiel, 2026-12-20: se
// marca y se archiva como cualquier remitente.)
// Devuelve los resúmenes para el registro.
func (b *Brazo) revisarLote(ctx context.Context, buzon, uidsTexto string, uids []int) ([]CorreoResumen, error) {
	salida, err := b.ejecutar(ctx, doveadm(buzon,
		`fetch "uid guid hdr.from hdr.subject date.received flags" mailbox INBOX uid `+uidsTexto))
	if err != nil {
		// Transporte pre-efecto: revisarLote solo corre
		// antes del verbo. Los rechazos de abajo (lote
		// incompleto/distinto) son definitivos y no llevan
		// el centinela.
		return nil, fmt.Errorf("%w: no pude revisar el lote en la Legion: %w", ErrCorreoSinEfecto, err)
	}
	var lista []CorreoResumen
	for _, campos := range interpretarFetch(salida) {
		r := resumenDe(campos)
		if r.Dominio == "" {
			return nil, fmt.Errorf("lote rechazado: uid %d sin remitente identificable, no se toca", r.UID)
		}
		lista = append(lista, r)
	}
	if len(lista) != len(uids) {
		return nil, fmt.Errorf("lote incompleto: pedí %d uids y existen %d en la bandeja", len(uids), len(lista))
	}
	pedidos := map[int]bool{}
	for _, uid := range uids {
		pedidos[uid] = true
	}
	for _, r := range lista {
		if !pedidos[r.UID] {
			return nil, fmt.Errorf("lote distinto: volvió uid %d no pedido", r.UID)
		}
		delete(pedidos, r.UID)
	}
	return lista, nil
}

// verboCorreo parametriza la única vía de escritura:
// validar, revisar el lote y solo entonces ejecutar la
// orden del verbo.
type verboCorreo struct {
	error    string
	preparar func(*Brazo, context.Context, string)
	orden    func(string) string
	// verificar re-lee el mundo tras el verbo y solo
	// entonces se afirma el efecto (alta 29).
	verificar func(*Brazo, context.Context, string, string, []int, []CorreoResumen) ([]CorreoResumen, error)
	// exigeGUID: sin GUID no hay forma de verificar el
	// movimiento; se rechaza antes de tocar.
	exigeGUID bool
}

var reUidvalidity = regexp.MustCompile(`uidvalidity[=:]\s*(\d+)`)

// reGUID: el GUID real de poste/maildir es
// «1797361813.M21872P768294.mail.penabarro.com,S=32009,W=32459»
// (campo 2026-12-16): puntos, comas y = son parte del
// GUID y seguros en la orden; metacaracteres shell no.
var reGUID = regexp.MustCompile(`^[A-Za-z0-9+/=_,.:-]+$`)

// uidvalidityInbox lee la identidad de la bandeja: si cambia,
// los uids dejan de nombrar los mismos correos.
func (b *Brazo) uidvalidityInbox(ctx context.Context, buzon string) (string, error) {
	salida, err := b.ejecutar(ctx, doveadm(buzon, "mailbox status uidvalidity INBOX"))
	if err != nil {
		return "", fmt.Errorf("no pude leer UIDVALIDITY de %s: %w", buzon, err)
	}
	m := reUidvalidity.FindStringSubmatch(salida)
	if m == nil {
		return "", fmt.Errorf("UIDVALIDITY ilegible en %s: %q", buzon, strings.TrimSpace(salida))
	}
	return m[1], nil
}

func (b *Brazo) correoVerbo(ctx context.Context, verbo verboCorreo, buzon string, uids []int) ([]CorreoResumen, error) {
	buzon, err := validarBuzon(buzon)
	if err != nil {
		return nil, err
	}
	uidsTexto, err := validarUIDs(uids)
	if err != nil {
		return nil, err
	}
	validezAntes, err := b.uidvalidityInbox(ctx, buzon)
	if err != nil {
		// Pre-efecto: se envuelve aquí, en el sitio de
		// llamada, no dentro de uidvalidityInbox, que
		// también corre post-verbo.
		return nil, fmt.Errorf("%w: %w", ErrCorreoSinEfecto, err)
	}
	lista, err := b.revisarLote(ctx, buzon, uidsTexto, uids)
	if err != nil {
		return nil, err
	}
	if verbo.exigeGUID {
		for _, r := range lista {
			if !reGUID.MatchString(r.GUID) {
				return nil, fmt.Errorf("lote rechazado: uid %d sin GUID verificable, no se toca", r.UID)
			}
		}
	}
	if verbo.preparar != nil {
		verbo.preparar(b, ctx, buzon)
	}
	// Justo antes del verbo, la bandeja debe seguir siendo
	// la misma que se revisó (alta 29).
	validezAhora, err := b.uidvalidityInbox(ctx, buzon)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrCorreoSinEfecto, err)
	}
	if validezAhora != validezAntes {
		return nil, fmt.Errorf("UIDVALIDITY de %s cambió (%s → %s): los uids ya no nombran los mismos correos, no se toca", buzon, validezAntes, validezAhora)
	}
	if _, err := b.ejecutar(ctx, doveadm(buzon, verbo.orden(uidsTexto))); err != nil {
		return nil, fmt.Errorf("%s falló en la Legion: %w", verbo.error, err)
	}
	validezDespues, err := b.uidvalidityInbox(ctx, buzon)
	if err != nil {
		return nil, fmt.Errorf("%s corrió pero su efecto no se pudo verificar: %w", verbo.error, err)
	}
	if validezDespues != validezAntes {
		return nil, fmt.Errorf("%s corrió pero UIDVALIDITY cambió (%s → %s): efecto no verificable", verbo.error, validezAntes, validezDespues)
	}
	verificada, err := verbo.verificar(b, ctx, buzon, uidsTexto, uids, lista)
	if err != nil {
		return nil, fmt.Errorf("%s corrió pero su efecto no se verificó: %w", verbo.error, err)
	}
	return verificada, nil
}

// verificarMarcado re-lee el lote: todos presentes, todos con
// \\Seen y el mismo remitente que se revisó.
func (b *Brazo) verificarMarcado(ctx context.Context, buzon, uidsTexto string, uids []int, lista []CorreoResumen) ([]CorreoResumen, error) {
	salida, err := b.ejecutar(ctx, doveadm(buzon,
		`fetch "uid guid hdr.from hdr.subject date.received flags" mailbox INBOX uid `+uidsTexto))
	if err != nil {
		return nil, err
	}
	porUID := map[int]CorreoResumen{}
	for _, campos := range interpretarFetch(salida) {
		r := resumenDe(campos)
		porUID[r.UID] = r
	}
	antes := map[int]CorreoResumen{}
	for _, r := range lista {
		antes[r.UID] = r
	}
	var salidaLista []CorreoResumen
	for _, uid := range uids {
		r, ok := porUID[uid]
		if !ok {
			return nil, fmt.Errorf("uid %d ya no consta en INBOX", uid)
		}
		if !r.Leido {
			return nil, fmt.Errorf("uid %d sigue sin \\Seen", uid)
		}
		if r.Dominio != antes[uid].Dominio {
			return nil, fmt.Errorf("uid %d cambió de remitente (%s → %s)", uid, antes[uid].Dominio, r.Dominio)
		}
		salidaLista = append(salidaLista, r)
	}
	return salidaLista, nil
}

// verificarArchivado re-lee: ninguno sigue en INBOX y el GUID
// de cada uno consta en Archive, y devuelve el resumen
// FRESCO de Archive (uid nuevo, flags de ahora), no el
// estado viejo de INBOX que traía la lista revisada (bajas
// familia 6).
func (b *Brazo) verificarArchivado(ctx context.Context, buzon, uidsTexto string, uids []int, lista []CorreoResumen) ([]CorreoResumen, error) {
	salida, err := b.ejecutar(ctx, doveadm(buzon,
		`fetch "uid guid hdr.from hdr.subject date.received flags" mailbox INBOX uid `+uidsTexto))
	if err != nil {
		return nil, err
	}
	for _, campos := range interpretarFetch(salida) {
		r := resumenDe(campos)
		return nil, fmt.Errorf("uid %d sigue en INBOX", r.UID)
	}
	var frescos []CorreoResumen
	for _, r := range lista {
		encontrado, err := b.ejecutar(ctx, doveadm(buzon, "search mailbox Archive guid "+r.GUID))
		if err != nil {
			return nil, err
		}
		uidsArchive, err := uidsDeBusqueda(encontrado)
		if err != nil {
			return nil, err
		}
		if len(uidsArchive) != 1 {
			return nil, fmt.Errorf("uid %d (guid %s) consta %d veces en Archive, esperaba 1", r.UID, r.GUID, len(uidsArchive))
		}
		salida, err := b.ejecutar(ctx, doveadm(buzon,
			fmt.Sprintf(`fetch "uid guid hdr.from hdr.subject date.received flags" mailbox Archive uid %d`, uidsArchive[0])))
		if err != nil {
			return nil, err
		}
		bloques := interpretarFetch(salida)
		if len(bloques) != 1 {
			return nil, fmt.Errorf("uid %d (guid %s) no se pudo re-leer en Archive", r.UID, r.GUID)
		}
		fresco := resumenDe(bloques[0])
		if fresco.GUID != r.GUID || fresco.Dominio != r.Dominio {
			return nil, fmt.Errorf("uid %d en Archive no es el correo revisado (guid %s, dominio %s)", r.UID, fresco.GUID, fresco.Dominio)
		}
		frescos = append(frescos, fresco)
	}
	return frescos, nil
}

// MarcarLeidoCorreo marca \Seen el lote nombrado.
// Reversible: quitar la marca devuelve el estado.
func (b *Brazo) MarcarLeidoCorreo(ctx context.Context, buzon string, uids []int) ([]CorreoResumen, error) {
	return b.correoVerbo(ctx, verboCorreo{
		error: "marcar leído",
		orden: func(uidsTexto string) string {
			return `flags add '\Seen' mailbox INBOX uid ` + uidsTexto
		},
		verificar: func(b *Brazo, ctx context.Context, buzon, uidsTexto string, uids []int, lista []CorreoResumen) ([]CorreoResumen, error) {
			return b.verificarMarcado(ctx, buzon, uidsTexto, uids, lista)
		},
	}, buzon, uids)
}

// ArchivarCorreo mueve el lote nombrado a la carpeta
// Archive (se crea si no existe). Reversible: mover de
// vuelta a INBOX. Nunca borra.
func (b *Brazo) ArchivarCorreo(ctx context.Context, buzon string, uids []int) ([]CorreoResumen, error) {
	return b.correoVerbo(ctx, verboCorreo{
		error: "archivar",
		// Crear Archive si falta; si ya existe, doveadm
		// protesta y se sigue: el move es la prueba.
		preparar: func(b *Brazo, ctx context.Context, buzon string) {
			_, _ = b.ejecutar(ctx, doveadm(buzon, "mailbox create Archive"))
		},
		orden: func(uidsTexto string) string {
			return "move Archive mailbox INBOX uid " + uidsTexto
		},
		verificar: func(b *Brazo, ctx context.Context, buzon, uidsTexto string, uids []int, lista []CorreoResumen) ([]CorreoResumen, error) {
			return b.verificarArchivado(ctx, buzon, uidsTexto, uids, lista)
		},
		exigeGUID: true,
	}, buzon, uids)
}

// textoListaCorreo dice la lista en líneas para el motor.
// El uid viaja dentro porque sin él no se puede operar el
// correo nombrado; es identificador interno y no se le
// dice a Esequiel (fallo 2026-12-20): remitente y asunto
// lo nombran, y la salida del motor se limpia del uid.
func textoListaCorreo(lista []CorreoResumen) string {
	if len(lista) == 0 {
		return "La bandeja está vacía."
	}
	var sb strings.Builder
	for _, c := range lista {
		estado := "sin leer"
		if c.Leido {
			estado = "leído"
		}
		if c.Phishing {
			fmt.Fprintf(&sb, "PHISHING uid %d · %s · %s · %s · %s (%s)\n", c.UID, c.Fecha, estado, c.De, c.Asunto, c.Motivo)
			continue
		}
		fmt.Fprintf(&sb, "uid %d · %s · %s · %s · %s\n", c.UID, c.Fecha, estado, c.De, c.Asunto)
	}
	return strings.TrimSpace(sb.String())
}

// parsearUIDs lee «1,2,3» como lote nombrado.
func parsearUIDs(texto string) ([]int, error) {
	var uids []int
	for _, parte := range strings.Split(texto, ",") {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		uid, err := strconv.Atoi(parte)
		if err != nil {
			return nil, fmt.Errorf("uid no numérico: %q", parte)
		}
		uids = append(uids, uid)
		if len(uids) > loteMaximoCorreo {
			return nil, fmt.Errorf("lote pasa el máximo de %d", loteMaximoCorreo)
		}
	}
	return uids, nil
}
