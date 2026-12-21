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
	"encoding/json"
	"strings"
	"time"
	"unicode"
)

// clavePropuestaNota guarda el hecho propuesto en
// espera del fallo de Esequiel.
const clavePropuestaNota = "propuesta-nota"

// caducidadPropuestaNota: la propuesta vive media hora y
// solo se confirma en el canal donde se propuso (medias
// repasada 2026-12-15). Un «bien» días después, en otro
// canal, no guarda un hecho que ya nadie recuerda.
const caducidadPropuestaNota = 30 * time.Minute

// propuestaNota es la propuesta viva con su canal y su
// fecha; sin fecha ni canal (formato viejo) está caducada.
type propuestaNota struct {
	Hecho string `json:"hecho"`
	Canal string `json:"canal"`
	Fecha string `json:"fecha"`
}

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
	// El dictado no pone signos: un interrogativo al
	// frente es pregunta aunque venga sin «?» (campo
	// 2026-12-20: «Cuál es el promedio…» se propuso
	// guardar como hecho).
	// «Dime cuál…» también es pregunta (campo 2026-12-20).
	bajo := strings.ToLower(recortado)
	for _, arranque := range []string{"dime ", "diga ", "cuéntame ", "cuentame "} {
		bajo = strings.TrimPrefix(bajo, arranque)
	}
	primeraPalabra := strings.Fields(bajo)[0]
	switch strings.Trim(primeraPalabra, "¿¡") {
	case "cuál", "cual", "cuáles", "cuánto", "cuanto", "cuánta", "cuántos",
		"cómo", "como", "qué", "que", "quién", "quien", "cuándo", "cuando",
		"dónde", "donde":
		return false
	}
	if strings.HasPrefix(strings.ToLower(recortado), "por qué ") ||
		strings.HasPrefix(strings.ToLower(recortado), "por que ") {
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
	guardada, err := c.memoria.Estado(ctx, clavePropuestaNota)
	if err == nil && guardada != "" {
		var propuesta propuestaNota
		_ = json.Unmarshal([]byte(guardada), &propuesta)
		fecha, errFecha := time.Parse(time.RFC3339, propuesta.Fecha)
		viva := propuesta.Hecho != "" && errFecha == nil &&
			time.Since(fecha) <= caducidadPropuestaNota && !fecha.After(time.Now())
		confirma, descarta := respuestaDeConfirmacion(minusculas)
		if (confirma || descarta) && propuesta.Canal == pet.Canal {
			if !viva {
				_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
				return "La propuesta de guardarlo caducó; no guardo nada. Repítemelo si sigue valiendo.", true
			}
			if confirma {
				nota, err := c.AnotarNota(ctx, "de Esequiel", propuesta.Hecho)
				if err != nil {
					return "", false
				}
				if err := c.memoria.Aprender(ctx, "casa", propuesta.Hecho, "dictado de Esequiel"); err != nil {
					c.log.Error("coordinador: aprender el hecho dictado: %v", err)
				}
				_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
				c.log.Evento("captura", "hecho dictado guardado: "+propuesta.Hecho)
				return "Guardado. " + nota, true
			}
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
			return "Descartado; no lo escribo.", true
		}
		if !viva && propuesta.Canal == pet.Canal {
			// Caducada en su canal: se limpia en silencio
			// para que no secuestre un «bien» futuro.
			_ = c.memoria.FijarEstado(ctx, clavePropuestaNota, "")
		}
	}
	if hechoDictado(texto) {
		hecho := strings.TrimSpace(texto)
		datos, err := json.Marshal(propuestaNota{
			Hecho: hecho, Canal: pet.Canal,
			Fecha: time.Now().UTC().Format(time.RFC3339),
		})
		if err != nil {
			return "", false
		}
		if err := c.memoria.FijarEstado(ctx, clavePropuestaNota, string(datos)); err != nil {
			return "", false
		}
		return "Eso suena a hecho de la casa: «" + hecho +
			"». ¿Lo guardo en mis notas? Di bien o no.", true
	}
	return "", false
}
