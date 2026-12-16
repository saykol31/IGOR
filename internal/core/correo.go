// El parte vigente del correo: el espejo del de fotos,
// sobre los buzones de poste. La mano del correo cuenta
// en vivo por el brazo; el ingreso fija la cuenta como
// estado y la médula la dice tal cual — cirugía del
// reloj del 2026-12-05: un dato fijado no se expresa,
// se dice. Nació del fallo del 2026-12-10: sin mano ni
// parte, el motor inventó que el correo no existía.
package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// textoParteCorreo compone el parte vigente del correo
// desde la cuenta de la mano: el único texto que responde
// por los buzones hasta que otro ingreso lo pise. Lleva
// las palabras de sus preguntas — correo, buzón, sin
// leer — y su fecha.
func textoParteCorreo(lista []remote.BuzonCorreo, fecha time.Time) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Correo de la casa — parte vigente del %s:",
		fecha.Format("2006-01-02 15:04 -07:00")))
	total, hoy, sinLeer := 0, 0, 0
	for _, buzon := range lista {
		sb.WriteString(fmt.Sprintf(" %s %d correos (hoy %d, sin leer %d);",
			buzon.Usuario, buzon.Total, buzon.Hoy, buzon.SinLeer))
		total += buzon.Total
		hoy += buzon.Hoy
		sinLeer += buzon.SinLeer
	}
	sb.WriteString(fmt.Sprintf(" total %d correos en los buzones (hoy %d, sin leer %d).",
		total, hoy, sinLeer))
	return sb.String()
}

// preguntaDeCorreo dice si el texto pregunta por la
// CUENTA del correo — cuántos hay, cuántos sin leer — y
// no una orden sobre el correo: «envía un correo» es
// acción y va por otra ruta.
func preguntaDeCorreo(minusculas string) bool {
	if !strings.Contains(minusculas, "correo") && !strings.Contains(minusculas, "buzón") &&
		!strings.Contains(minusculas, "buzon") {
		return false
	}
	for _, palabra := range []string{"cuántos", "cuantos", "cuántas", "cuantas",
		"sin leer", "llegaron", "tengo", "hay"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// ProcesarCorreo cuenta los buzones por el brazo y fija
// el parte vigente del correo, con su informe en la
// memoria y el difusor, como el de fotos. El vigía de
// partes vigila su vejez y propone este ingreso cuando
// el parte pasa su umbral.
func (c *Coordinador) ProcesarCorreo(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	lista, err := c.brazo.ContarCorreo(ctx)
	if err != nil {
		return 0, err
	}
	parte := textoParteCorreo(lista, time.Now())
	if err := c.memoria.FijarEstado(ctx, "correo", parte); err != nil {
		c.log.Error("coordinador: fijar el parte del correo: %v", err)
		return 0, err
	}
	if err := c.memoria.Aprender(ctx, "correo", parte, "correo"); err != nil {
		c.log.Error("coordinador: aprender el parte del correo: %v", err)
	}
	total, hoy, sinLeer := 0, 0, 0
	for _, buzon := range lista {
		total += buzon.Total
		hoy += buzon.Hoy
		sinLeer += buzon.SinLeer
	}
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Correo contado",
		Detalle: fmt.Sprintf("%d correos en los buzones (hoy %d, sin leer %d)", total, hoy, sinLeer),
	})
	c.log.Evento("correo", "parte vigente fijado: "+parte)
	return 1, nil
}
