// La salida de qBittorrent: cirugía del reloj del
// 2026-12-10. La pregunta por la IP de salida se
// responde de la sonda en vivo, por la médula, sin
// pasar por el cerebro: la IP es un dato volátil y el
// motor, sin el dato delante, inventaba una dirección
// de la red local (baterías 1, 2 y 3). La ficha durable
// enseña la doctrina; esta ruta da el número.
package core

import (
	"context"
	"net"
	"strings"
)

// preguntaDeTunel dice si el texto pregunta por la
// salida de qBittorrent: lo nombra y pide la IP, la
// salida o el túnel. «¿Está qBittorrent arriba?» es del
// servicio y va por la suya.
func preguntaDeTunel(minusculas string) bool {
	if !strings.Contains(minusculas, "qbittorrent") {
		return false
	}
	// «ip» solo entera: «tipo» y «equipo» la llevan dentro
	// y no preguntan por la salida (bajas familia 2).
	if contienePalabra(minusculas, "ip") {
		return true
	}
	for _, palabra := range []string{"sale", "salida", "túnel", "tunel"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// respuestaDeTunel dice la salida de qBittorrent desde
// el veredicto de servicios del brazo, tal cual la
// sonda la midió. Sin brazo o sin veredicto, la verdad
// de script: el hueco se dice, no se rellena.
func (c *Coordinador) respuestaDeTunel(ctx context.Context) string {
	if c.brazo == nil {
		return "No puedo medir la salida de qBittorrent: el brazo no está configurado."
	}
	for _, servicio := range c.brazo.ServiciosConVeredicto(ctx) {
		if servicio.Nombre == "qbittorrent" {
			if servicio.Estado != "activo" {
				return "qBittorrent está " + servicio.Estado + ": " + servicio.Detalle +
					". No afirmo salida por el túnel."
			}
			// Activo sin IP en el detalle no es salida
			// medida: el hueco se dice, no se afirma
			// Proton por el estado solo.
			if ipEnDetalle(servicio.Detalle) == "" {
				return "qBittorrent se dice activo, pero la sonda no trajo IP de salida medida (" +
					servicio.Detalle + "); no afirmo salida por el túnel."
			}
			return "qBittorrent sale por el túnel de Gluetun en la Legion (configurado con Proton), IP medida en la sonda: " +
				servicio.Detalle + "."
		}
	}
	return "La sonda de servicios no devolvió el veredicto de qBittorrent; no recito una IP de memoria."
}

// ipEnDetalle busca una IP parseable entre las palabras del
// detalle de la sonda; sin IP no hay salida medida que decir.
func ipEnDetalle(detalle string) string {
	for _, palabra := range strings.FieldsFunc(detalle, func(r rune) bool {
		return r == ' ' || r == '·' || r == ':' || r == ';' || r == ',' ||
			r == '(' || r == ')' || r == '\t' || r == '\n'
	}) {
		if ip := net.ParseIP(strings.Trim(palabra, ".")); ip != nil {
			return ip.String()
		}
	}
	return ""
}
