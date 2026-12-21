package core

import "regexp"

// El uid de un correo y el nombre interno del lote de
// marcar son identificadores internos de las máquinas
// (fallos de Esequiel, 2026-12-20): sirven por dentro
// para leer, marcar y archivar, pero no se le dicen.
// Al nombrar un correo se dice remitente y asunto. Las
// rutas medulares ya salen sin uid; esta red retira el que
// el motor imite de una lista interna de la mano, sin
// tocar «cuidado» ni un asunto que contenga «uid» fuera
// del prefijo de lista.
var (
	// Línea de la mano: «uid N · fecha · estado · remitente
	// · asunto» (y su forma PHISHING con motivo al final).
	// Se reduce a remitente y asunto.
	listaInternaCorreo = regexp.MustCompile(
		`(?m)^([ \t]*(?:- )?)(PHISHING )?uid \d+ · [^·\n]+ · (?:sin leer|leído) · ([^\n]+)$`)
	// Prefijo de lista del parte/búsqueda imitado.
	prefijoUIDCorreo = regexp.MustCompile(
		`(?m)^([ \t]*(?:- )?(?:PHISHING )?)uid \d+ · `)
	// Lote recitado: «, uids [1000 999]».
	loteUIDCorreo = regexp.MustCompile(`[ \t]*, uids \[[0-9 ]+\]`)
	// Verificación recitada: «uid N sigue sin leer».
	verificacionUIDCorreo = regexp.MustCompile(`\buid \d+ sigue sin leer\b`)
	// Coletilla suelta: «, uid N» o « (uid N)».
	coletillaUIDCorreo = regexp.MustCompile(`(?:[ \t]*, uid \d+|[ \t]*\(uid \d+\))`)
	// Header del lote interno imitado de la historia:
	// «Preparo el lote lote-marcar-AAAAMMDD-HHMMSS: N…».
	preparoLoteCorreo = regexp.MustCompile(`Preparo el lote lote-marcar-\d{8}-\d{6}: `)
	// Lote interno con su artículo: «del lote lote-marcar-…»,
	// «el lote lote-marcar-…».
	loteInternoCorreo = regexp.MustCompile(`[ \t]+(?:del|el) lote lote-marcar-\d{8}-\d{6}`)
	// Verificación recitada: «verificado con la mano
	// (\\Seen en los N)».
	verificadoSeenCorreo = regexp.MustCompile(`verificado con la mano \(\\Seen en los \d+\)`)
	// Ley derogada imitada de la historia (2026-12-20):
	// «Smart-tag quedó fuera.» / «Excluidos N de
	// smart-tag.net, intocables.» ya no se dicen.
	smartTagFueraCorreo = regexp.MustCompile(`[ \t]*(?:Smart-tag quedó fuera\.|Excluidos \d+ de smart-tag\.net, intocables\.)`)
	// Sinónimos de aprobación recitados (fallo de
	// Esequiel, 2026-12-20): son para consumo interno
	// de Igor, que así entiende cómo habla él; la
	// propuesta dice solo «apruebo» y el paréntesis
	// imitado de la historia se retira.
	sinonimosAprobacionCorreo = regexp.MustCompile(`[ \t]*\(o aprobar, aprobado, hazlo, sí, bien\)`)
)

func limpiarUIDCorreoRespuesta(texto string) string {
	limpio := listaInternaCorreo.ReplaceAllString(texto, "$1$2$3")
	limpio = prefijoUIDCorreo.ReplaceAllString(limpio, "$1")
	limpio = loteUIDCorreo.ReplaceAllString(limpio, "")
	limpio = verificacionUIDCorreo.ReplaceAllString(limpio, "ese correo sigue sin leer")
	limpio = coletillaUIDCorreo.ReplaceAllString(limpio, "")
	limpio = preparoLoteCorreo.ReplaceAllString(limpio, "Preparo ")
	limpio = loteInternoCorreo.ReplaceAllString(limpio, "")
	limpio = verificadoSeenCorreo.ReplaceAllString(limpio, "verificado")
	limpio = smartTagFueraCorreo.ReplaceAllString(limpio, "")
	limpio = sinonimosAprobacionCorreo.ReplaceAllString(limpio, "")
	return limpio
}
