package remote

import (
	"fmt"
	"net/mail"
	"sort"
	"strings"
	"unicode"
)

// Regla anti-phishing (fallo de Esequiel, 2026-12-14):
// si el nombre visible reclama una marca y el dominio
// remitente no concuerda con esa marca, es phishing.
// Ejemplo de campo: «Robinhood Security Account»
// <cc@segurosge.pt> — dice Robinhood, envía otra gente.
// Nunca se borra: el parte lo marca PHISHING y solo se
// archiva por la mano de archivar, con fallo por lote.
//
// Bajas familia 2 (2026-12-15): la reclamación también se
// busca en la parte local y en las etiquetas del dominio
// («Security Alert» <amazon@evil> pasaba), y en el asunto
// cuando el llamador lo pasa. Target/Apple/Meta/Chase son
// palabras comunes y apellidos: solo reclaman la marca
// solas en el nombre visible o con contexto de marca
// (bank, support, order...); «Chase Smith» y «Apple Valley
// Elementary» no se marcan. Ante la duda seguridad manda:
// la marca sola en el nombre sí se marca.

// marcasCorreo: marca reclamada -> dominios que sí
// concuerdan (sufijo). Los regionales oficiales van
// explícitos en la lista (amazon.es, amazon.com.mx): un
// ccTLD cualquiera con el nombre de la marca no concuerda
// por sí solo (amazon.xyz no, y target.com.au es otra
// empresa). Ampliar aquí cuando entre una marca nueva a
// la casa.
var marcasCorreo = map[string][]string{
	"robinhood":          {"robinhood.com"},
	"att":                {"att.com", "att.net"},
	"amazon":             {"amazon.com", "amazonmusic.com", "amazon.ca", "amazon.com.mx", "amazon.com.br", "amazon.co.uk", "amazon.de", "amazon.fr", "amazon.it", "amazon.es", "amazon.nl", "amazon.pl", "amazon.se", "amazon.com.be", "amazon.ie", "amazon.com.tr", "amazon.ae", "amazon.sa", "amazon.eg", "amazon.in", "amazon.sg", "amazon.com.au", "amazon.co.jp", "amazon.co.za"},
	"schwab":             {"schwab.com"},
	"newegg":             {"newegg.com", "newegg.ca"},
	"paypal":             {"paypal.com", "paypal.co.uk", "paypal.es", "paypal.de", "paypal.fr", "paypal.it", "paypal.ca", "paypal.com.au", "paypal.com.mx"},
	"apple":              {"apple.com", "icloud.com", "me.com"},
	"microsoft":          {"microsoft.com", "outlook.com", "hotmail.com", "live.com"},
	"google":             {"google.com", "googlemail.com", "youtube.com", "google.es", "google.com.mx", "google.ca", "google.co.uk", "google.de", "google.fr", "google.it", "google.com.br", "google.com.au", "google.co.in", "google.co.jp", "google.nl", "google.com.ar", "google.cl", "google.com.co", "google.com.pe"},
	"facebook":           {"facebook.com", "facebookmail.com", "meta.com"},
	"meta":               {"meta.com", "metamail.com", "facebook.com", "facebookmail.com", "instagram.com"},
	"instagram":          {"instagram.com", "facebookmail.com", "meta.com"},
	"netflix":            {"netflix.com"},
	"chase":              {"chase.com", "jpmorganchase.com"},
	"bankofamerica":      {"bankofamerica.com"},
	"wellsfargo":         {"wellsfargo.com"},
	"usps":               {"usps.com", "usps.gov"},
	"fedex":              {"fedex.com"},
	"ups":                {"ups.com"},
	"irs":                {"irs.gov"},
	"socialsecurity":     {"ssa.gov"},
	"healthcare":         {"healthcare.gov"},
	"parentsquare":       {"parentsquare.com"},
	"smartmetertexas":    {"smartmetertexas.com"},
	"amax":               {"amaxinsurance.com"},
	"interactivebrokers": {"interactivebrokers.com"},
	"proton":             {"protonmail.com", "proton.me"},
	"indeed":             {"indeed.com", "indeed.es", "indeed.ca", "indeed.co.uk", "indeed.de", "indeed.fr", "indeed.it", "indeed.com.au"},
	"linkedin":           {"linkedin.com"},
	"glassdoor":          {"glassdoor.com"},
	"ebay":               {"ebay.com", "ebay.es", "ebay.de", "ebay.co.uk", "ebay.fr", "ebay.it", "ebay.ca", "ebay.com.au", "ebay.nl", "ebay.be", "ebay.ch", "ebay.at", "ebay.ie", "ebay.pl"},
	"walmart":            {"walmart.com", "walmart.ca", "walmart.com.mx"},
	"target":             {"target.com"},
	"bestbuy":            {"bestbuy.com", "bestbuy.ca"},
	"lattafa":            {"lattafa.com", "lattafa-usa.com", "luxamerica.net"},
}

// marcasOrdenadas: orden fijo, el motivo no depende del mapa.
var marcasOrdenadas = func() []string {
	marcas := make([]string, 0, len(marcasCorreo))
	for marca := range marcasCorreo {
		marcas = append(marcas, marca)
	}
	sort.Strings(marcas)
	return marcas
}()

// marcasAmbigua son palabras comunes o apellidos: sin
// contexto de marca no reclaman nada.
var marcasAmbigua = map[string]bool{
	"apple": true, "target": true, "meta": true, "chase": true,
}

// contextoFuerte junto a una marca ambigua la reclama;
// contextoDebil solo cuenta si todo lo demás es contexto.
var contextoFuerte = map[string]bool{
	"security": true, "seguridad": true, "support": true,
	"soporte": true, "alert": true, "alerta": true,
	"alerts": true, "account": true, "cuenta": true,
	"verify": true, "verification": true, "verificacion": true,
	"verifica": true, "verificar": true, "confirma": true,
	"confirmar": true, "actualiza": true, "suspendida": true,
	"bloqueada": true, "limitada": true,
	"bank": true, "banco": true, "card": true, "tarjeta": true,
	"credit": true, "credito": true, "debit": true,
	"store": true, "tienda": true, "shop": true,
	"order": true, "orden": true, "pedido": true,
	"delivery": true, "envio": true, "shipping": true,
	"payment": true, "pago": true, "billing": true,
	"invoice": true, "factura": true, "receipt": true,
	"recibo": true, "platforms": true, "platform": true,
	"password": true, "login": true, "signin": true,
	"secure": true, "limited": true, "suspended": true,
	"locked": true, "confirm": true, "confirmation": true,
	"confirmacion": true, "update": true, "action": true,
	"required": true, "notice": true, "aviso": true,
	"online": true, "cloud": true, "id": true, "ai": true,
	"app": true, "corporation": true, "corp": true,
	"inc": true, "company": true,
	// Productos de las marcas ambiguas: Apple Pay, Meta
	// Quest, Chase Sapphire, Target Circle.
	"pay": true, "watch": true, "music": true, "quest": true,
	"horizon": true, "tv": true, "news": true, "arcade": true,
	"fitness": true, "sapphire": true, "freedom": true,
	"circle": true, "redcard": true, "business": true,
	"developer": true, "developers": true, "ads": true,
	"maps": true, "video": true, "prime": true,
}

var contextoDebil = map[string]bool{
	"team": true, "equipo": true, "official": true,
	"oficial": true, "service": true, "services": true,
	"servicio": true, "servicios": true, "center": true,
	"centre": true, "department": true, "dept": true,
	"division": true,
}

func esContexto(token string) bool {
	return contextoFuerte[token] || contextoDebil[token]
}

// letraDecorada aplana letras de ancho completo, circulares
// y alfanuméricos matemáticos a su letra ASCII.
func letraDecorada(r rune) (rune, bool) {
	if r >= 'ａ' && r <= 'ｚ' {
		return 'a' + (r - 'ａ'), true
	}
	if r >= '０' && r <= '９' {
		return '0' + (r - '０'), true
	}
	if r >= 'ⓐ' && r <= 'ⓩ' {
		return 'a' + (r - 'ⓐ'), true
	}
	// Inicios de los alfabetos matemáticos (mayúscula y
	// minúscula de cada estilo): el desplazamiento dentro
	// del alfabeto es la letra.
	for _, inicio := range []rune{
		0x1D400, 0x1D41A, 0x1D434, 0x1D44E, 0x1D468, 0x1D482,
		0x1D49C, 0x1D4B6, 0x1D4D0, 0x1D4EA, 0x1D504, 0x1D51E,
		0x1D538, 0x1D552, 0x1D5A0, 0x1D5BA, 0x1D5D4, 0x1D5EE,
		0x1D608, 0x1D622, 0x1D63C, 0x1D656, 0x1D670, 0x1D68A,
	} {
		if r >= inicio && r < inicio+26 {
			return 'a' + (r - inicio), true
		}
	}
	return r, false
}

// tokensNombre parte un texto en palabras normalizadas:
// minúsculas, sin acentos ni símbolos, con los homoglyphs
// corrientes aplanados a la letra que imitan. «AT&T» ->
// [att]; «Smart Tag» -> [smart tag]. Los dígitos se quedan
// (el esqueleto los lee como letra o los recorta al final).
func tokensNombre(nombre string) []string {
	var tokens []string
	var actual strings.Builder
	volcar := func() {
		if actual.Len() > 0 {
			tokens = append(tokens, actual.String())
			actual.Reset()
		}
	}
	for _, r := range strings.ToLower(nombre) {
		// Caracteres invisibles de formato/etiqueta y marcas
		// combinantes entre letras (truco del Robinhood de
		// campo): se saltan, no parten la palabra.
		if unicode.Is(unicode.Cf, r) || unicode.Is(unicode.Mn, r) ||
			unicode.Is(unicode.Me, r) || r >= 0xE0000 {
			continue
		}
		if d, ok := letraDecorada(r); ok {
			r = d
		}
		texto := ""
		switch r {
		// Cirílicas y griegas que imitan una latina.
		case 'а', 'α':
			r = 'a'
		case 'е', 'ε', 'э':
			r = 'e'
		case 'о', 'ο', 'օ':
			r = 'o'
		case 'р', 'ρ':
			r = 'p'
		case 'с':
			r = 'c'
		case 'х', 'χ', 'ξ':
			r = 'x'
		case 'у', 'γ', 'ψ':
			r = 'y'
		case 'і', 'ι':
			r = 'i'
		case 'ѕ', 'σ', 'ς':
			r = 's'
		case 'ј':
			r = 'j'
		case 'һ', 'н', 'η':
			r = 'h'
		case 'к', 'κ':
			r = 'k'
		case 'м', 'μ':
			r = 'm'
		case 'т', 'τ':
			r = 't'
		case 'в', 'β':
			r = 'b'
		case 'г':
			r = 'r'
		case 'д', 'δ':
			r = 'd'
		case 'з':
			r = '3'
		case 'л', 'п', 'π':
			r = 'n'
		case 'ф', 'θ', 'φ':
			r = 'o'
		case 'ц', 'υ':
			r = 'u'
		case 'ш', 'щ', 'ω':
			r = 'w'
		case 'я':
			r = 'r'
		case 'ν':
			r = 'v'
		case 'λ':
			r = 'a'
		case 'ζ':
			r = 'z'
		// Latinas con diacrítico o forma parecida.
		case 'á', 'à', 'ä', 'â', 'ã', 'å', 'ā', 'ă', 'ą', 'ǎ', 'ạ', 'ả':
			r = 'a'
		case 'é', 'è', 'ë', 'ê', 'ē', 'ĕ', 'ė', 'ę', 'ě', 'ẹ', 'ẻ', 'ẽ':
			r = 'e'
		case 'í', 'ì', 'ï', 'î', 'ĩ', 'ī', 'ĭ', 'į', 'ı', 'ị', 'ỉ':
			r = 'i'
		case 'ó', 'ò', 'ö', 'ô', 'õ', 'ø', 'ō', 'ŏ', 'ő', 'ơ', 'ọ', 'ỏ':
			r = 'o'
		case 'ú', 'ù', 'ü', 'û', 'ũ', 'ū', 'ŭ', 'ů', 'ű', 'ų', 'ụ', 'ủ':
			r = 'u'
		case 'ý', 'ÿ', 'ŷ':
			r = 'y'
		case 'ñ', 'ń', 'ņ', 'ň':
			r = 'n'
		case 'ç', 'ć', 'ĉ', 'ċ', 'č':
			r = 'c'
		case 'ś', 'ŝ', 'ş', 'š', 'ș', 'ſ':
			r = 's'
		case 'ź', 'ż', 'ž':
			r = 'z'
		case 'ŕ', 'ŗ', 'ř':
			r = 'r'
		case 'ĺ', 'ļ', 'ľ', 'ŀ', 'ł':
			r = 'l'
		case 'ď', 'đ', 'ð':
			r = 'd'
		case 'ĝ', 'ğ', 'ġ', 'ģ':
			r = 'g'
		case 'ĥ', 'ħ':
			r = 'h'
		case 'ĵ':
			r = 'j'
		case 'ķ':
			r = 'k'
		case 'ţ', 'ť', 'ŧ', 'ț':
			r = 't'
		case 'æ':
			texto = "ae"
		case 'œ':
			texto = "oe"
		case 'ß':
			texto = "ss"
		case 'þ':
			texto = "th"
		}
		if texto != "" {
			actual.WriteString(texto)
		} else if unicode.IsLetter(r) || unicode.IsDigit(r) {
			actual.WriteRune(r)
		} else {
			volcar()
		}
	}
	volcar()
	return tokens
}

// esqueleto reduce una palabra a la forma que se confunde
// a la vista: rn por m, vv por w, i/l/1 una misma letra,
// dígitos leet por su letra, q por g. Solo se compara
// contra el esqueleto de una marca entera: una palabra
// común no cae si su esqueleto no es el de la marca.
func esqueleto(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '0':
			c = 'o'
		case '1':
			c = 'i'
		case '3':
			c = 'e'
		case '4':
			c = 'a'
		case '5':
			c = 's'
		case '7':
			c = 't'
		case 'l':
			c = 'i'
		case 'q':
			c = 'g'
		case 'r':
			if i+1 < len(s) && s[i+1] == 'n' {
				c = 'm'
				i++
			}
		case 'v':
			if i+1 < len(s) && s[i+1] == 'v' {
				c = 'w'
				i++
			}
		}
		b.WriteByte(c)
	}
	return b.String()
}

// esqueletosContexto: las palabras de contexto ya en
// esqueleto, para reconocer la marca pegada a contexto
// por prefijo o sufijo sin recorrer la tabla por token.
var esqueletosContexto = func() map[string]bool {
	m := map[string]bool{}
	for contexto := range contextoFuerte {
		m[esqueleto(contexto)] = true
	}
	for contexto := range contextoDebil {
		m[esqueleto(contexto)] = true
	}
	return m
}()

// sinDigitosFinales recorta el sufijo numérico de un token
// («amazon123» reclama amazon igual que «amazon»).
func sinDigitosFinales(token string) string {
	return strings.TrimRight(token, "0123456789")
}

// ocurrenciaMarca busca la marca en los tokens: token
// suelto, tokens pegados («Bank of America» ->
// bankofamerica, cualquier ventana contigua) o marca
// pegada a una palabra de contexto («AmazonSecurity»,
// «chasebank»). Devuelve el tramo [inicio, fin) y si la
// reclamación viene pegada a contexto.
func ocurrenciaMarca(tokens []string, marca string) (int, int, bool, bool) {
	esqMarca := esqueleto(marca)
	// Marca pegada a contexto en un solo token.
	for i, tok := range tokens {
		esq := esqueleto(sinDigitosFinales(tok))
		if len(esq) <= len(esqMarca) {
			continue
		}
		if strings.HasPrefix(esq, esqMarca) &&
			esqueletosContexto[esq[len(esqMarca):]] ||
			strings.HasSuffix(esq, esqMarca) &&
				esqueletosContexto[esq[:len(esq)-len(esqMarca)]] {
			return i, i + 1, true, true
		}
	}
	// Ventana contigua de tokens que pegada sea la marca.
	// El esqueleto solo encoge (rn, vv): una ventana mucho
	// más larga que la marca ya no puede ser ella.
	for i := range tokens {
		pegado := ""
		for j, t := range tokens[i:] {
			pegado += t
			if len(pegado) > len(marca)+4 {
				break
			}
			if esqueleto(sinDigitosFinales(pegado)) == esqMarca {
				return i, i + j + 1, false, true
			}
		}
	}
	return 0, 0, false, false
}

type fuenteMarca int

const (
	fuenteNombre fuenteMarca = iota
	fuenteLocal
	fuenteDominio
	fuenteAsunto
)

// reclamada dice si los tokens de una fuente reclaman la
// marca. La marca fuerte reclama con aparecer; la ambigua
// exige contexto, y en parte local o etiqueta de dominio
// ni siquiera sola («chase@familia» es una persona). En el
// asunto toda marca exige contexto pegado a la reclamación:
// mencionar Amazon en una conversación no es phishing.
func reclamada(tokens []string, marca string, fuente fuenteMarca) bool {
	inicio, fin, pegada, ok := ocurrenciaMarca(tokens, marca)
	if !ok {
		return false
	}
	if pegada {
		return true
	}
	if fuente == fuenteAsunto {
		// Contexto a distancia 1 de la ambigua, 2 de la
		// fuerte («alert from Amazon»).
		distancia := 2
		if marcasAmbigua[marca] {
			distancia = 1
		}
		for i, tok := range tokens {
			if i >= inicio && i < fin {
				continue
			}
			if !contextoFuerte[sinDigitosFinales(tok)] {
				continue
			}
			if i < inicio && inicio-i <= distancia ||
				i >= fin && i-fin+1 <= distancia {
				return true
			}
		}
		return false
	}
	if !marcasAmbigua[marca] {
		return true
	}
	// Ambigua fuera del asunto.
	if fuente == fuenteNombre && len(tokens) == fin-inicio {
		return true // la marca sola como nombre visible
	}
	// Contexto fuerte pegado a la reclamación.
	if inicio > 0 && contextoFuerte[sinDigitosFinales(tokens[inicio-1])] {
		return true
	}
	if fin < len(tokens) && contextoFuerte[sinDigitosFinales(tokens[fin])] {
		return true
	}
	// Todo lo demás es contexto («Chase Security Team»).
	if len(tokens) > fin-inicio {
		for i, tok := range tokens {
			if i >= inicio && i < fin {
				continue
			}
			if !esContexto(sinDigitosFinales(tok)) {
				return false
			}
		}
		return true
	}
	return false
}

// nombreVisible extrae el nombre real con net/mail: un
// ángulo plantado dentro de comillas no parte el nombre.
func nombreVisible(de string) string {
	if a, err := mail.ParseAddress(strings.TrimSpace(de)); err == nil {
		return a.Name
	}
	if i := strings.LastIndex(de, "<"); i >= 0 {
		return strings.Trim(strings.TrimSpace(de[:i]), "\"'")
	}
	// Nombre desnudo («Robinhood x@evil»): todo menos la
	// palabra con arroba es nombre reclamado.
	var palabras []string
	for _, w := range strings.Fields(de) {
		if !strings.Contains(w, "@") {
			palabras = append(palabras, w)
		}
	}
	return strings.Join(palabras, " ")
}

// parteLocal extrae la parte local de la dirección real.
func parteLocal(de string) string {
	direccion := ""
	if a, err := mail.ParseAddress(strings.TrimSpace(de)); err == nil {
		direccion = a.Address
	} else {
		for _, palabra := range strings.Fields(de) {
			palabra = strings.Trim(palabra, "<>\"',;")
			if strings.Count(palabra, "@") == 1 {
				direccion = palabra
				break
			}
		}
	}
	if i := strings.LastIndex(direccion, "@"); i > 0 {
		return direccion[:i]
	}
	return ""
}

func dominioConcuerda(dominio string, permitidos []string) bool {
	for _, p := range permitidos {
		if dominio == p || strings.HasSuffix(dominio, "."+p) {
			return true
		}
	}
	return false
}

// detectarPhishing aplica la regla marca reclamada vs
// dominio remitente. La reclamación se busca en el nombre
// visible, la parte local y las etiquetas del dominio, y
// en el asunto, que resumenDe pasa (correo_manos.go).
// Devuelve motivo legible si es phishing, "" si no.
func detectarPhishing(de, dominio string, asunto ...string) string {
	motivo, _ := detectarPhishingMarca(de, dominio, asunto...)
	return motivo
}

// detectarPhishingMarca igual que detectarPhishing y
// además nombra la marca reclamada: el auto-archivo de
// Robinhood (fallo 2026-12-16) decide por marca, no
// parseando el motivo.
func detectarPhishingMarca(de, dominio string, asunto ...string) (string, string) {
	dominio = strings.TrimSuffix(strings.ToLower(strings.TrimSpace(dominio)), ".")
	// Sin exención por dominio: smart-tag.net dejó de ser
	// intocable (fallo de Esequiel, 2026-12-20) y pasa la
	// misma regla marca-vs-dominio que cualquiera.
	nombre := nombreVisible(de)
	type fuente struct {
		donde  string
		tokens []string
		tipo   fuenteMarca
	}
	fuentes := []fuente{
		{"en el nombre visible", tokensNombre(nombre), fuenteNombre},
		{"en la parte local", tokensNombre(parteLocal(de)), fuenteLocal},
	}
	for _, etiqueta := range strings.Split(dominio, ".") {
		if etiqueta != "" {
			fuentes = append(fuentes, fuente{
				"en el dominio remitente", tokensNombre(etiqueta), fuenteDominio,
			})
		}
	}
	for _, a := range asunto {
		if strings.TrimSpace(a) != "" {
			fuentes = append(fuentes, fuente{
				"en el asunto", tokensNombre(a), fuenteAsunto,
			})
		}
	}
	quien := dominio
	if quien == "" {
		quien = "dominio ilegible"
	}
	for _, f := range fuentes {
		if len(f.tokens) == 0 {
			continue
		}
		for _, marca := range marcasOrdenadas {
			if reclamada(f.tokens, marca, f.tipo) &&
				!dominioConcuerda(dominio, marcasCorreo[marca]) {
				que := nombre
				if que == "" {
					que = marca
				}
				return fmt.Sprintf("dice %s (%s reclama %s) pero envía %s: sin concordancia marca-dominio",
					que, f.donde, marca, quien), marca
			}
		}
	}
	return "", ""
}
