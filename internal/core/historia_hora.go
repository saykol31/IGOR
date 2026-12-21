package core

import (
	"regexp"
	"strings"
	"time"

	"igor/internal/memory"
)

// estamparHoraHistoria pone delante de cada mensaje de la
// historia su hora real de registro, en hora de la casa.
// Sin estampa, el motor ve textos sin tiempo y recicla la
// última hora que leyó en la conversación como si fuera la
// de recepción (fallo de campo 2026-12-16: mensajes de las
// 08:37/08:38/08:44 citados como 07:29/07:30). La hora
// guardada es UTC RFC3339; si no parsea, se declara no
// registrada — nunca se inventa.
func estamparHoraHistoria(m memory.Mensaje) string {
	t, err := time.Parse(time.RFC3339, m.Creado)
	if err != nil {
		return "[hora no registrada] " + m.Contenido
	}
	return "[" + t.In(zonaCasa()).Format("2006-01-02 15:04") + " America/Chicago] " + m.Contenido
}

// estampaEnRespuesta casa la estampa de la historia cuando
// el motor la imita al principio de una línea de su
// respuesta, con o sin corchete de apertura (en campo salió
// de las dos formas). Solo al principio de línea: una fecha
// citada dentro de la frase es contenido y se queda.
var estampaEnRespuesta = regexp.MustCompile(
	`(?m)^[ \t]*(?:\[\d{4}-\d{2}-\d{2} \d{2}:\d{2}(?: America/Chicago)?\]|\d{4}-\d{2}-\d{2} \d{2}:\d{2} America/Chicago\]|\[hora no registrada\])[ \t]*:?[ \t]*`)

// limpiarEstampaHistoriaRespuesta retira de la respuesta del
// motor la estampa que imitó de la historia (fallo de campo
// 2026-12-20: cada respuesta en Status salía encabezada con
// «[2026-12-20 19:26 America/Chicago]»). La estampa orienta
// al motor en tiempo, espacio y persona dentro de la
// ventana; en el chat no es natural y no se muestra. Es
// determinista: la instrucción en la ventana ayuda, pero la
// garantía no depende de que el 4B obedezca.
func limpiarEstampaHistoriaRespuesta(texto string) string {
	// En bucle: una estampa repetida queda al principio de
	// línea solo cuando la anterior ya salió.
	limpio := texto
	for {
		sin := estampaEnRespuesta.ReplaceAllString(limpio, "")
		if sin == limpio {
			break
		}
		limpio = sin
	}
	if limpio != texto {
		// Si la estampa abría la respuesta, no quedan líneas
		// en blanco huérfanas delante.
		limpio = strings.TrimLeft(limpio, " \t\r\n")
	}
	return limpio
}
