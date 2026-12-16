package core

import (
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ============================================================
// LOS OJOS EN LA CONVERSACIÓN.
// ============================================================
//
// La caja mira quién habla y lo trae entre corchetes:
// «[veo a ESEQUIEL (0.69) ] Igor, dime quién soy yo».
// Reconocer personas es algo sencillo y su respuesta es
// medular: el nombre visto se dice tal cual, sin motor.
// Nació del fallo del 2026-12-11: con el nombre delante,
// el cerebro respondió verborrea filosófica en vez del
// nombre.
//
// ============================================================

// El marcador solo vale al principio del texto, como lo
// pone la caja; en mitad de una frase es texto tecleado.
var vistoEnCaja = regexp.MustCompile(
	`(?i)^\[veo a ([A-Za-zÁÉÍÓÚÜÑáéíóúüñ]+) \(([0-9]+(?:\.[0-9]+)?)\)\s*\]`)

// confianzaMinimaOjos: por debajo, la caja no afirma quién
// es; Igor tampoco.
const confianzaMinimaOjos = 0.50

// respuestaDeOjos dice quién está delante si la caja lo
// vio y la pregunta es por la identidad. Sin nombre
// visto o sin pregunta de identidad, no es su ruta.
func respuestaDeOjos(pet Peticion, texto, minusculas string) (string, bool) {
	// Solo el canal de la caja (telefono) trae ojos; por API
	// el marcador es texto que cualquiera teclea y no forja
	// identidad (repasada 2026-12-15).
	if pet.Canal != "telefono" {
		return "", false
	}
	coincidencia := vistoEnCaja.FindStringSubmatch(strings.TrimSpace(texto))
	if coincidencia == nil {
		return "", false
	}
	confianza, err := strconv.ParseFloat(coincidencia[2], 64)
	if err != nil || confianza < confianzaMinimaOjos || confianza > 1 {
		return "", false
	}
	nombre := coincidencia[1]
	// Nombre presentable: primera mayúscula, resto no. La
	// primera letra puede ser multibyte (Ángela): se corta
	// por runa, no por byte (bajas familia 3).
	primera, ancho := utf8.DecodeRuneInString(nombre)
	nombre = string(unicode.ToUpper(primera)) +
		strings.ToLower(nombre[ancho:])
	switch {
	case strings.Contains(minusculas, "quién soy"),
		strings.Contains(minusculas, "quien soy"),
		strings.Contains(minusculas, "cómo me llamo"),
		strings.Contains(minusculas, "como me llamo"):
		return "Eres " + nombre + ".", true
	case strings.Contains(minusculas, "a quién ves"),
		strings.Contains(minusculas, "a quien ves"),
		strings.Contains(minusculas, "quién está"),
		strings.Contains(minusculas, "quien esta"),
		strings.Contains(minusculas, "quién es"),
		strings.Contains(minusculas, "quien es"):
		return "Veo a " + nombre + ".", true
	}
	return "", false
}
