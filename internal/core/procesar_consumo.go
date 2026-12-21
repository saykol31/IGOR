// Procesar el consumo de la corriente: el CSV que la
// cadena alimenta en la Legion entra como parte
// vigente, como el conteo de fotos, el catálogo de
// Jellyfin y el censo de red. Es la cuarta cirugía del
// reloj (2026-12-05): hasta aquí, la pregunta «¿cuánto
// se consumió ayer?» no tenía ruta — la vigía del
// contador solo habla por guardas, y el cerebro no
// toca el CSV. Con el parte fijado y refrescado en
// cada lectura, la respuesta sale del archivo que el
// brazo trae al preguntar, por la médula, tal cual.
package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"igor/internal/contador"
)

// ProcesarConsumo fija el parte vigente del consumo:
// trae el CSV de la corriente por el brazo y lo reduce
// a su resumen, como estado «consumo».
func (c *Coordinador) ProcesarConsumo(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	datos, err := c.brazo.LeerDatosCorriente(ctx)
	if err != nil {
		return 0, err
	}
	resumen, err := contador.ResumenConsumo(datos, time.Now(), c.configContador(ctx))
	if err != nil {
		return 0, err
	}
	if err := c.memoria.FijarEstado(ctx, "consumo", resumen); err != nil {
		c.log.Error("coordinador: fijar el parte del consumo: %v", err)
		return 0, err
	}
	return 1, nil
}

// estadoDeConsumo sirve el parte vigente del consumo
// refrescándolo primero, como el del censo: el ciclo
// corre en cada lectura, así que la respuesta nunca es
// más vieja que la copia que la Legion tiene al
// preguntar. Si el refresco falla, el error queda en
// la bitácora y se sirve el parte guardado.
func (c *Coordinador) estadoDeConsumo(ctx context.Context) (string, error) {
	if _, err := c.ProcesarConsumo(ctx); err != nil {
		c.log.Aviso("coordinador: refrescar el parte del consumo: %v", err)
	}
	return c.memoria.Estado(ctx, "consumo")
}

// preguntaDeConsumo dice si el texto pregunta por el
// consumo de la corriente. La casa pregunta con dos
// verbos — consumir y gastar («¿cuánto se gastó de
// corriente ayer?», la forma que la ruta no cazó en el
// campo el 2026-12-05) — y la ruta conoce los dos:
// con «consum», basta la corriente, la electricidad o
// la medida (ayer, el ciclo, los kWh, el cuánto); con
// «gast», hace falta nombrar el dominio (la corriente,
// la luz, los kWh, el ciclo), porque gastar sin
// apellido puede ser dinero. Sin verbo no hay ruta:
// «¿cuánto cuesta?» no pregunta por la corriente.
// «Luces» no es dominio: son las luminarias o su compra;
// «la luz» en singular es el servicio/la factura, y el
// parte es el total TXU de la casa, no por luminaria
// (bajas familia 2, 2026-12-15; «luces» ni contiene
// «luz», pero «andaluz» sí, y tampoco es dominio).
func preguntaDeConsumo(minusculas string) bool {
	// La secuencia del ciclo sin verbo de consumo
	// (campo 2026-12-20: «cuántos días llevamos en el
	// ciclo de corriente» cayó al motor e inventó 14).
	if strings.Contains(minusculas, "ciclo") {
		for _, p := range []string{"día", "dia", "cuándo", "cuando", "empieza", "empezó", "termina", "quedan", "tiene", "total"} {
			if strings.Contains(minusculas, p) {
				return true
			}
		}
	}
	dominio := false
	for _, p := range []string{"corriente", "electricidad", "kwh", "ciclo"} {
		if strings.Contains(minusculas, p) {
			dominio = true
			break
		}
	}
	if contienePalabra(minusculas, "luz") {
		dominio = true
	}
	if strings.Contains(minusculas, "consum") {
		if dominio {
			return true
		}
		// «promedio de consumo» sin dominio también es
		// consumo (campo 2026-12-20: cayó al motor e
		// inventó el número).
		for _, p := range []string{"ayer", "cuánto", "cuanto", "promedio", "proyecc", "vamos"} {
			if strings.Contains(minusculas, p) {
				return true
			}
		}
		return false
	}
	if strings.Contains(minusculas, "gast") {
		return dominio
	}
	return false
}

// respuestaConsumo dice solo lo preguntado, natural y
// por separado (fallo 2026-12-20: nada del andamiaje
// completo). El parte sigue entero por dentro; la boca
// recorta la línea que toca.
func respuestaConsumo(minusculas, parte string) string {
	linea := func(prefijo string) string {
		for _, l := range strings.Split(parte, "\n") {
			l = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "- "))
			if strings.HasPrefix(l, prefijo) {
				return l
			}
		}
		return ""
	}
	numero := func(l, marca string) string {
		if i := strings.Index(l, marca); i >= 0 {
			resto := l[i+len(marca):]
			if j := strings.Index(resto, " kWh"); j >= 0 {
				return strings.TrimSpace(resto[:j]) + " kWh"
			}
		}
		return ""
	}
	// La secuencia del ciclo, cada pregunta lo suyo.
	if l := linea("Ciclo de corriente:"); l != "" {
		entre := func(desde, hasta string) string {
			i := strings.Index(l, desde)
			if i < 0 {
				return ""
			}
			resto := l[i+len(desde):]
			if j := strings.Index(resto, hasta); j >= 0 {
				return strings.TrimSpace(resto[:j])
			}
			return ""
		}
		switch {
		case strings.Contains(minusculas, "llevamos") || strings.Contains(minusculas, "día del ciclo") || strings.Contains(minusculas, "dia del ciclo"):
			if d, r := entre("hoy es el día ", " de "), entre("hay ", " días registrados"); d != "" && r != "" {
				return "Llevamos " + d + " días del ciclo; hay " + r + " registrados."
			}
		case strings.Contains(minusculas, "empieza") || strings.Contains(minusculas, "empezó") || strings.Contains(minusculas, "inicio"):
			if f := entre("empezó el ", ","); f != "" {
				return "El ciclo empezó el " + f + "."
			}
		case strings.Contains(minusculas, "termina") || strings.Contains(minusculas, "fin"):
			if f := entre("termina el ", ";"); f != "" {
				return "El ciclo termina el " + f + "."
			}
		case strings.Contains(minusculas, "quedan") || strings.Contains(minusculas, "restan"):
			if n := entre("quedan ", " días después"); n != "" {
				return "Quedan " + n + " días después de hoy."
			}
		case strings.Contains(minusculas, "tiene") || strings.Contains(minusculas, "total"):
			// El total va tras «hoy es el día N de T»:
			// buscar « de » desde ahí, no desde «Ciclo de».
			seg := l
			if i := strings.Index(seg, "hoy es el día "); i >= 0 {
				seg = seg[i:]
			}
			n := ""
			if i := strings.Index(seg, " de "); i >= 0 {
				resto := seg[i+4:]
				if j := strings.Index(resto, ";"); j >= 0 {
					n = strings.TrimSpace(resto[:j])
				}
			}
			if n != "" {
				return "El ciclo tiene " + n + " días."
			}
		}
	}
	switch {
	case strings.Contains(minusculas, "proyecc"):
		if n := numero(linea("Proyección al cierre"), ": "); n != "" {
			return "Proyección al cierre del ciclo: " + n + "."
		}
	case strings.Contains(minusculas, "vamos") || strings.Contains(minusculas, "subir") ||
		strings.Contains(minusculas, "bajar") || strings.Contains(minusculas, "ahorrar"):
		l := linea("Ajuste de proyección:")
		switch {
		case strings.Contains(l, "sin ajuste"):
			return "Vamos bien: sin ajuste por ahora, ni subir ni bajar."
		case strings.Contains(l, "bajar"):
			return "Hay que bajar: " + strings.TrimPrefix(l, "Ajuste de proyección: ")
		case strings.Contains(l, "subir"):
			return "Hay que subir: " + strings.TrimPrefix(l, "Ajuste de proyección: ")
		case l != "":
			return strings.TrimPrefix(l, "Ajuste de proyección: ")
		}
	case strings.Contains(minusculas, "promedio"):
		if n := numero(linea("Promedio diario"), ": "); n != "" {
			return "El promedio diario del ciclo es de " + n + "."
		}
	case strings.Contains(minusculas, "hasta ahora") || strings.Contains(minusculas, "llevo") ||
		strings.Contains(minusculas, "acumulado") || strings.Contains(minusculas, "en lo que va"):
		if n := numero(linea("En lo que va del ciclo"), "): "); n != "" {
			return "Hasta ahora llevas " + n + " en este ciclo."
		}
	case strings.Contains(minusculas, "qué día") || strings.Contains(minusculas, "que dia") ||
		strings.Contains(minusculas, "de cuándo") || strings.Contains(minusculas, "fecha"):
		l := linea("Último día registrado:")
		if i := strings.Index(l, "el "); i >= 0 {
			fecha := l[i+3:]
			if j := strings.Index(fecha, ","); j >= 0 {
				return "Ese consumo es del " + fecha[:j] + "."
			}
		}
	case strings.Contains(minusculas, "ayer"):
		if l := linea("Ayer"); l != "" {
			return l
		}
	}
	if n := numero(linea("Último día registrado:"), "con "); n != "" {
		return "Se consumieron " + n + "."
	}
	return parte
}
