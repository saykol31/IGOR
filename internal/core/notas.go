// Las notas de Igor: lo que el sistema se escribe a sí
// mismo para encontrarlo después. Igor ya guardaba
// materia prima — mensajes, hechos, informes —; la nota
// es materia pensada: nace de una observación (lo que una
// mano leyó o un ciclo produjo) o de la palabra de
// Esequiel, lleva su fecha y su fuente dentro del texto,
// y entra en el índice con clase propia, «nota»,
// separada del mensaje — para que ninguna nota vuelva
// como precedente disfrazado, la cámara de eco que la
// rebanada del eco cerró (2026-12-04).
package core

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// diasSemanaNotas y mesesNotas nombran el calendario en
// español para el sello de la nota: Go no trae locales.
// (El reloj de brain sella la ventana; la nota sella su
// propio texto, que vive en el índice para siempre.)
var diasSemanaNotas = [...]string{
	"domingo", "lunes", "martes", "miércoles",
	"jueves", "viernes", "sábado",
}

var mesesNotas = [...]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre",
	"diciembre",
}

// selloNota es la fecha que la nota lleva dentro:
// «viernes, 4 de diciembre de 2026 — 19:46 -06:00», con
// desplazamiento de zona (bajas familia 3). Una nota sin
// edad se leería como verdad eterna; con sello, cualquier
// motor sabe de cuándo es lo que lee.
func selloNota(t time.Time) string {
	return fmt.Sprintf("%s, %d de %s de %d — %02d:%02d %s",
		diasSemanaNotas[t.Weekday()], t.Day(), mesesNotas[t.Month()-1],
		t.Year(), t.Hour(), t.Minute(), t.Format("-07:00"))
}

// AnotarNota escribe una nota de Igor en el índice y
// devuelve su texto completo, con sello y fuente. La
// escribe el SISTEMA — el coordinador, tras un ciclo o a
// dictado —, nunca el modelo por su cuenta: el modelo no
// tiene manos, y esta es una mano más, con su puerta.
func (c *Coordinador) AnotarNota(ctx context.Context, fuente, cuerpo string) (string, error) {
	ahora := time.Now()
	texto := fmt.Sprintf("Nota del %s (%s): %s", selloNota(ahora), fuente, cuerpo)
	ref := fmt.Sprintf("nota-%d", ahora.UnixNano())
	if err := c.memoria.IndexarNota(ctx, ref, texto); err != nil {
		return "", err
	}
	return texto, nil
}

// notaPedida reconoce el dictado de una nota al abrir el
// texto: «anota: …», «anota esto: …», «anota que …». La
// ruta es cerrada y va antes que las demás: lo que sigue
// al «anota» es el cuerpo de la nota, no una orden — un
// «anota: revisa la casa» anota esa frase, no revisa
// nada.
func notaPedida(texto string) (cuerpo string, pedida bool) {
	recortado := strings.TrimSpace(texto)
	minusculas := strings.ToLower(recortado)
	for _, gatillo := range []string{"anota esto:", "anota eso:", "anota:"} {
		if strings.HasPrefix(minusculas, gatillo) {
			return strings.TrimSpace(recortado[len(gatillo):]), true
		}
	}
	for _, gatillo := range []string{"anota que ", "anota "} {
		if strings.HasPrefix(minusculas, gatillo) {
			return strings.TrimSpace(recortado[len(gatillo):]), true
		}
	}
	return "", false
}
