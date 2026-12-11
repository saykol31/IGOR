package core

import (
	"regexp"
	"strings"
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

var vistoEnCaja = regexp.MustCompile(
	`(?i)\[veo a ([A-Za-zÁÉÍÓÚÜÑáéíóúüñ]+) \(([0-9.]+)\)`)

// respuestaDeOjos dice quién está delante si la caja lo
// vio y la pregunta es por la identidad. Sin nombre
// visto o sin pregunta de identidad, no es su ruta.
func respuestaDeOjos(texto, minusculas string) (string, bool) {
	coincidencia := vistoEnCaja.FindStringSubmatch(texto)
	if coincidencia == nil {
		return "", false
	}
	nombre := coincidencia[1]
	// Nombre presentable: primera mayúscula, resto no.
	nombre = strings.ToUpper(nombre[:1]) +
		strings.ToLower(nombre[1:])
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
