// Construcción del prompt: reglas de la casa y contexto de la memoria.
// Este archivo es el administrador de la arena de la ventana: reparte el
// presupuesto de contexto de config.json entre sus inquilinos (identidad,
// tarea, memoria recuperada, observación, conversación) y aparta primero
// la reserva de respuesta. Lo que no cabe en su región se resume.
package brain

import "strings"

// Presupuesto es la arena: ventana total y techo por región.
type Presupuesto struct {
	VentanaTotal int
	Reserva      int // la reserva de respuesta: se aparta primero, es intocable
	Regiones     map[string]int
}

// Nombres de las regiones de la arena, como viven en config.json.
const (
	RegionIdentidad    = "identidad"
	RegionTarea        = "tarea"
	RegionMemoria      = "memoria_recuperada"
	RegionObservacion  = "observacion"
	RegionConversacion = "conversacion_reciente"
	RegionContingencia = "contingencia"
	RegionReserva      = "respuesta_reserva_intocable"
)

// Partes es lo que el coordinador quiere meter en la ventana.
type Partes struct {
	Identidad    string
	Tarea        string
	Memoria      string
	Observacion  string
	Conversacion []Mensaje
}

// EstimarTokens estima los tokens de un texto. Es un estimador
// declarado, no el tokenizador: para español, ~3,5 caracteres por
// token. El número que manda es el que llama.cpp reporte en el
// campo; este sirve para repartir la arena antes de preguntar.
// Como es una estimación, los techos se aplican con margen de
// seguridad (margenSeguridadPct): no se promete exactitud, se
// promete no pasarse (R-7).

// margenSeguridadPct es el margen del estimador: cada techo de
// región se aplica reducido en este porcentaje, y la
// contingencia se aparta entera antes de repartir.
const margenSeguridadPct = 10

// techoEfectivo reduce un techo por el margen de seguridad del
// estimador.
func techoEfectivo(techo int) int {
	if techo <= 0 {
		return 0
	}
	return techo * (100 - margenSeguridadPct) / 100
}
func EstimarTokens(texto string) int {
	n := len([]rune(texto))
	if n == 0 {
		return 0
	}
	return (n*10 + 34) / 35
}

// recortar deja el texto dentro de su techo. Corta en el último
// salto de línea o punto que quepa y lo marca: un resumen forzado
// se declara, nunca se disfraza.
func recortar(texto string, techoTokens int) string {
	if techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
		return texto
	}
	// Presupuesto de caracteres aproximado para el techo dado.
	maxRunas := techoTokens * 35 / 10
	runas := []rune(texto)
	if len(runas) <= maxRunas {
		return texto
	}
	corte := maxRunas
	for corte > 0 && runas[corte-1] != '\n' && runas[corte-1] != '.' {
		corte--
	}
	if corte < maxRunas/2 {
		corte = maxRunas
	}
	return string(runas[:corte]) + "\n[recortado: no cabía en su región de la ventana]"
}

// Ensamblar reparte las partes en la arena y devuelve el mensaje de
// sistema y los mensajes de la petición, cada inquilino dentro de
// su techo y la reserva de respuesta intacta. La arena se cumple
// entera (R-7): la reserva y la contingencia se apartan antes de
// repartir, los techos llevan el margen del estimador, y la
// ventana valida el conjunto al final.
func (p Presupuesto) Ensamblar(partes Partes) (sistema string, mensajes []Mensaje) {
	// Lo disponible: la ventana menos la reserva de respuesta y
	// menos la contingencia, apartadas antes de meter nada.
	contingencia := p.Regiones[RegionContingencia]
	disponible := p.VentanaTotal - p.Reserva - contingencia

	// Techos por región con el margen del estimador. La reserva
	// y la contingencia no son inquilinos: ya están apartadas.
	techos := map[string]int{}
	suma := 0
	for nombre, techo := range p.Regiones {
		if nombre == RegionContingencia || nombre == RegionReserva {
			continue
		}
		t := techoEfectivo(techo)
		techos[nombre] = t
		suma += t
	}
	// Si los techos suman más que lo disponible (una arena mal
	// configurada), se reparten a proporción: la ventana manda.
	if disponible > 0 && suma > disponible {
		for nombre, t := range techos {
			techos[nombre] = t * disponible / suma
		}
		suma = disponible
	}

	identidad := recortar(partes.Identidad, techos[RegionIdentidad])
	tarea := recortar(partes.Tarea, techos[RegionTarea])
	memoria := recortar(partes.Memoria, techos[RegionMemoria])
	observacion := recortar(partes.Observacion, techos[RegionObservacion])

	var sb strings.Builder
	sb.WriteString(identidad)
	if memoria != "" {
		sb.WriteString("\n\n## Memoria recuperada\n")
		sb.WriteString(memoria)
	}
	if observacion != "" {
		sb.WriteString("\n\n## Observación\n")
		sb.WriteString(observacion)
	}
	sistema = sb.String()

	// La conversación reciente entra del mensaje más nuevo al más
	// viejo hasta agotar su región; el orden final es cronológico.
	// Un mensaje único mayor que la región se recorta con marca:
	// no desborda en silencio (R-7).
	techoConv := techos[RegionConversacion]
	var recientes []Mensaje
	usados := 0
	for i := len(partes.Conversacion) - 1; i >= 0; i-- {
		if techoConv <= 0 {
			break
		}
		contenido := partes.Conversacion[i].Contenido
		t := EstimarTokens(contenido)
		if t > techoConv {
			if len(recientes) > 0 {
				break
			}
			contenido = recortar(contenido, techoConv)
			t = EstimarTokens(contenido)
		}
		if usados+t > techoConv && len(recientes) > 0 {
			break
		}
		usados += t
		recientes = append(recientes, Mensaje{Papel: partes.Conversacion[i].Papel, Contenido: contenido})
	}
	for i, j := 0, len(recientes)-1; i < j; i, j = i+1, j-1 {
		recientes[i], recientes[j] = recientes[j], recientes[i]
	}
	mensajes = append(mensajes, recientes...)
	if tarea != "" {
		mensajes = append(mensajes, Mensaje{Papel: "user", Contenido: tarea})
	}

	// La ventana valida el conjunto ensamblado (R-7): si el
	// total estimado pasa de lo disponible — los encabezados de
	// sección y las marcas de recorte también ocupan — se
	// sueltan los mensajes más viejos de la conversación hasta
	// caber. La tarea nunca se suelta: es la pregunta de hoy.
	if disponible > 0 {
		total := EstimarTokens(sistema)
		for _, m := range mensajes {
			total += EstimarTokens(m.Contenido)
		}
		for total > disponible && len(mensajes) > 1 {
			total -= EstimarTokens(mensajes[0].Contenido)
			mensajes = mensajes[1:]
		}
	}
	return sistema, mensajes
}
