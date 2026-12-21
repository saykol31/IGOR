package core

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"igor/internal/tools/remote"
)

// Búsqueda de correo por remitente (fallo de campo
// 2026-12-16): «Revisa si tengo align correo de la
// Killough» era secuestrada por el conteo («correo» +
// «tengo»), subía la ficha del parte de la casa y el RAA
// premiaba los números exactos de una respuesta que no
// contestaba la pregunta. La búsqueda por remitente es
// mano en vivo y va ANTES que el conteo, la ficha-dato y
// la revisión de la casa: ni ficha robada ni parte crudo.

var reCorreoDeRemitente = regexp.MustCompile(
	`correos?\s+(?:de|del)\s+(?:la\s+|el\s+|los\s+|las\s+|un\s+|una\s+)?([a-z0-9áéíóúüñ][a-z0-9áéíóúüñ.\-]*(?:\s+[a-z0-9áéíóúüñ][a-z0-9áéíóúüñ.\-]*){0,2})`)

// terminosNoRemitente: «correo de hoy», «de la casa» o
// «de ayer» no nombran remitente; son del conteo/parte.
var terminosNoRemitente = map[string]bool{
	"hoy": true, "ayer": true, "casa": true, "buzon": true,
	"buzón": true, "buzones": true, "sin": true, "leer": true,
	"importantes": true, "importante": true, "novedades": true,
}

// palabrasCorteRemitente cortan el término: lo que sigue
// ya no es el nombre del remitente.
var palabrasCorteRemitente = map[string]bool{
	"hoy": true, "ayer": true, "sin": true, "por": true,
	"que": true, "en": true, "y": true, "o": true,
	"para": true, "con": true, "favor": true, "tengo": true,
	"hay": true, "llegaron": true, "llegó": true, "llego": true,
}

// busquedaCorreoRemitente dice si el texto busca correo
// DE un remitente nombrado y devuelve el término. Orden
// de enviar/escribir no es búsqueda.
func busquedaCorreoRemitente(minusculas string) (string, bool) {
	if contienePalabra(minusculas, "envía", "envia", "manda", "escribe", "redacta") {
		return "", false
	}
	m := reCorreoDeRemitente.FindStringSubmatch(minusculas)
	if m == nil {
		return "", false
	}
	var palabras []string
	for _, p := range strings.Fields(m[1]) {
		p = strings.Trim(p, ".-")
		if p == "" || palabrasCorteRemitente[p] {
			break
		}
		palabras = append(palabras, p)
	}
	if len(palabras) == 0 || terminosNoRemitente[palabras[0]] {
		return "", false
	}
	return strings.Join(palabras, " "), true
}

// plegarAcentos normaliza para casar remitentes sin que
// un acento esconda la coincidencia.
func plegarAcentos(s string) string {
	return strings.NewReplacer(
		"á", "a", "é", "e", "í", "i", "ó", "o", "ú", "u", "ü", "u",
	).Replace(strings.ToLower(s))
}

func correoEsDeRemitente(correo remote.CorreoResumen, termino string) bool {
	haystack := plegarAcentos(correo.De + " " + correo.Dominio)
	for _, palabra := range strings.Fields(plegarAcentos(termino)) {
		if !strings.Contains(haystack, palabra) {
			return false
		}
	}
	return true
}

// buscarCorreoRemitente lista en vivo y filtra por
// remitente/dominio. Sin coincidencias lo dice con el
// alcance revisado; nunca rellena con el parte del conteo.
func (c *Coordinador) buscarCorreoRemitente(ctx context.Context, termino, quien string) (string, error) {
	lista, err := c.ListarCorreoManos(ctx, "ezekiel", 1001, quien)
	if err != nil {
		return "", err
	}
	truncado := len(lista) > 1000
	if truncado {
		lista = lista[:1000]
	}
	var encontrados []remote.CorreoResumen
	for _, correo := range lista {
		if correoEsDeRemitente(correo, termino) {
			encontrados = append(encontrados, correo)
		}
	}
	alcance := fmt.Sprintf("entre los %d correos más recientes de ezekiel", len(lista))
	if truncado {
		alcance += " (lista truncada a 1000: puede haber más fuera)"
	}
	if len(encontrados) == 0 {
		return fmt.Sprintf("No encontré correos de «%s» %s.", termino, alcance), nil
	}
	sustantivo := "correos"
	if len(encontrados) == 1 {
		sustantivo = "correo"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Sí: %d %s de «%s» %s:\n", len(encontrados), sustantivo, termino, alcance)
	for i, correo := range encontrados {
		if i >= 12 {
			fmt.Fprintf(&sb, "- y %d más, sin listar\n", len(encontrados)-12)
			break
		}
		phishing := ""
		if correo.Phishing {
			phishing = " · PHISHING"
		}
		// Sin uid en lo dicho (fallo de Esequiel,
		// 2026-12-20): identificador interno; remitente
		// y asunto bastan para nombrar el correo.
		fmt.Fprintf(&sb, "- %s · %s%s\n", correo.De, correo.Asunto, phishing)
	}
	return strings.TrimSpace(sb.String()), nil
}
