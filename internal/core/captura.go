// La captura de hechos dictados (fallo del 2026-12-11):
// Esequiel le contó a Igor quién es Atlas, en secuencia
// y sin decir «anota», y Igor lo repitió bonito y no lo
// escribió: cero hechos, cero menciones. Esta ruta
// escucha el dictado del dueño — «Atlas es el servidor
// futuro…» — y propone guardarlo. Detecta y propone;
// escribe solo con su «bien», como las fichas.
package core

import (
	"context"
	"strings"
	"unicode"
)

// clavePropuestaNota guarda el hecho propuesto en
// espera del fallo de Esequiel.
const clavePropuestaNota = "propuesta-nota"

// hechoDictado reconoce la frase declarativa del dueño
// que suena a hecho de la casa: sujeto con mayúscula,
// «es», y cuerpo con sustancia. Preguntas y órdenes no
// son dictado.
func hechoDictado(texto string) bool {
	recortado := strings.TrimSpace(texto)
	if len(recortado) < 30 {
		return false
	}
	if strings.ContainsAny(recortado, "?¿") {
		return false
	}
	primera := []rune(recortado)[0]
	if !unicode.IsUpper(primera) {
		return false
	}
	indice := strings.Index(recortado, " es ")
	if indice <= 0 {
		return false
	}
	sujeto := recortado[:indice]
	if len(strings.Fields(sujeto)) > 4 {
		return false
	}
	return true
}

// respuestaDeConfirmacion dice si el texto confirma o
// descarta la propuesta viva.
func respuestaDeConfirmacion(minusculas string) (confirma, descarta bool) {
	limpio := strings.Trim(minusculas, " .!¡")
	switch limpio {
	case "bien", "sí", "si", "guárdalo", "guardalo", "anótalo", "anotalo", "dale":
		return true, false
	case "no", "descarta", "descártalo", "descartalo":
		return false, true
	}
	return false, false
}

// capturarDictado es la ruta medular de la captura: con
// propuesta viva, el «bien» la escribe y el «no» la
// descarta; sin propuesta, el dictado del dueño se
// propone. Devuelve la respuesta y si la ruta se quedó
// con el texto.
func (c *Coordinador) capturarDictado(ctx context.Context, pet Peticion, texto, minusculas string) (string, bool) {
	if pet.Quien != QuienEsequiel {
		return "", false
	}
	propuesta, err := c.memoria.Estado(ctx, clavePropuestaNota)
	if err == nil && propuesta != "" {
		confirma, descarta := respuestaDeConfirmacion(minusculas)
		if confirma {
			nota, err := c.AnotarNota(ctx, "de Esequiel", propuesta)
			if err != nil {
				return "", false
			}
			if err := c.memoria.Aprender(ctx, "casa", propuesta, "dictado de Esequiel"); err != nil {
				c.log.Error("coordinador: aprender el hecho dictado: %v", err)
			}
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
			c.log.Evento("captura", "hecho dictado guardado: "+propuesta)
			return "Guardado. " + nota, true
		}
		if descarta {
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
			return "Descartado; no lo escribo.", true
		}
	}
	if hechoDictado(texto) {
		hecho := strings.TrimSpace(texto)
		if err := c.memoria.FijarEstado(ctx, clavePropuestaNota, hecho); err != nil {
			return "", false
		}
		return "Eso suena a hecho de la casa: «" + hecho +
			"». ¿Lo guardo en mis notas? Di bien o no.", true
	}
	return "", false
}
