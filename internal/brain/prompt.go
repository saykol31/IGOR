// Construcción del prompt: reglas de la casa y contexto de la memoria.
// Este archivo es el administrador de la arena de la ventana: reparte el
// presupuesto de contexto de config.json entre sus inquilinos (identidad,
// tarea, memoria recuperada, observación, conversación) y aparta primero
// la reserva de respuesta. Lo que no cabe en su región se resume
// (B-01): con el resumidor del cerebro cuando lo hay; sin cerebro,
// se recorta con marca — el corte se declara, nunca se disfraza.
package brain

import (
	"math"
	"strings"
	"sync/atomic"
	"time"
)

// Presupuesto es la arena: ventana total y techo por región.
type Presupuesto struct {
	VentanaTotal int
	Reserva      int // la reserva de respuesta: se aparta primero, es intocable
	Regiones     map[string]int
	// Resumidor resume lo que no cabe en su región (B-01): lo
	// pone quien tiene cerebro (ResumidorConCerebro). Sin él,
	// la arena recorta con marca: el corte se declara.
	Resumidor func(texto string, techoTokens int) string
	// Ahora es el reloj de la casa: lo lee el ensamblador en
	// cada armado, nunca el modelo. Inyectable para las
	// pruebas; nil = el reloj del sistema (time.Now).
	Ahora func() time.Time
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
// declarado, no el tokenizador: nace en ~3,5 caracteres por
// token para español y se calibra con los conteos reales que
// llama.cpp devuelve en cada respuesta (B-02). El número que
// manda es el del campo; este sirve para repartir la arena
// antes de preguntar. Como es una estimación, los techos se
// aplican con margen de seguridad (margenSeguridadPct): no se
// promete exactitud, se promete no pasarse (R-7).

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

// factorCalibrado es el factor caracteres-por-token vigente,
// en bits de float64 (0 = aún sin calibrar). Es estado del
// paquete porque la ventana y el cliente son el mismo cerebro
// lógico: quien estima y quien pregunta comparten el factor,
// y cada respuesta real lo corrige (B-02).
var factorCalibrado atomic.Uint64

// factorInicial es el factor declarado antes de toda muestra:
// ~3,5 caracteres por token para el español.
const factorInicial = 3.5

func factorActual() float64 {
	bits := factorCalibrado.Load()
	if bits == 0 {
		return factorInicial
	}
	return math.Float64frombits(bits)
}

// CalibrarTokens corrige el factor con una muestra real: los
// caracteres enviados contra los tokens que llama.cpp contó
// en su respuesta. La muestra se acota a una banda sana y se
// mezcla con el factor vigente (media móvil): una sola
// respuesta no reescribe el estimador, lo va enseñando.
func CalibrarTokens(caracteres, tokens int) {
	if caracteres <= 0 || tokens <= 0 {
		return
	}
	muestra := float64(caracteres) / float64(tokens)
	if muestra < 2.0 {
		muestra = 2.0
	}
	if muestra > 6.0 {
		muestra = 6.0
	}
	for {
		actual := factorCalibrado.Load()
		var nuevo float64
		if actual == 0 {
			nuevo = muestra
		} else {
			nuevo = math.Float64frombits(actual)*0.75 + muestra*0.25
		}
		if factorCalibrado.CompareAndSwap(actual, math.Float64bits(nuevo)) {
			return
		}
	}
}

func EstimarTokens(texto string) int {
	n := len([]rune(texto))
	if n == 0 {
		return 0
	}
	return int(math.Ceil(float64(n) / factorActual()))
}

// recortar deja el texto dentro de su techo cortándolo. Es
// el último recurso de ajustar(): corta en el último salto de
// línea o punto que quepa y lo marca — un corte se declara,
// nunca se disfraza de resumen.
func recortar(texto string, techoTokens int) string {
	if techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
		return texto
	}
	// Presupuesto de caracteres aproximado para el techo dado.
	maxRunas := int(float64(techoTokens) * factorActual())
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

// ajustar deja el texto dentro de su techo como manda la ley
// de la ventana (B-01): si cabe, tal cual; si no cabe y hay
// resumidor, se resume — y si ni el resumen cabe, se recorta
// el resumen, con su marca —; si no hay resumidor (modo
// script, sin cerebro), se recorta con marca. Resumir cuando
// se puede; cortar solo cuando no queda otra, y declarándolo.
func ajustar(texto string, techoTokens int, resumidor func(string, int) string) string {
	if techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
		return texto
	}
	if resumidor != nil {
		if resumen := resumidor(texto, techoTokens); resumen != "" {
			if EstimarTokens(resumen) <= techoTokens {
				return resumen
			}
			return recortar(resumen, techoTokens)
		}
	}
	return recortar(texto, techoTokens)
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

	identidad := ajustar(partes.Identidad, techos[RegionIdentidad], p.Resumidor)
	tarea := ajustar(partes.Tarea, techos[RegionTarea], p.Resumidor)
	memoria := ajustar(partes.Memoria, techos[RegionMemoria], p.Resumidor)
	observacion := ajustar(partes.Observacion, techos[RegionObservacion], p.Resumidor)

	var sb strings.Builder
	sb.WriteString(identidad)
	sb.WriteString("\n\n## Ahora\n")
	sb.WriteString(p.lineaAhora())
	if memoria != "" {
		sb.WriteString("\n\n## Memoria recuperada\n")
		sb.WriteString(memoria)
	}
	if observacion != "" {
		sb.WriteString("\n\n## Observación\n")
		sb.WriteString(observacion)
	}
	sistema = sb.String()

	// El mensaje actual no entra dos veces (B-03): la
	// conversación cargada ya lo trae — se anotó antes de
	// pensar la respuesta — y la tarea lo lleva como su propio
	// mensaje al final. Si el último de la historia ES la
	// tarea, se retira de la historia: su sitio es la tarea.
	conv := partes.Conversacion
	if n := len(conv); n > 0 && partes.Tarea != "" &&
		conv[n-1].Papel == "user" &&
		strings.TrimSpace(conv[n-1].Contenido) == strings.TrimSpace(partes.Tarea) {
		conv = conv[:n-1]
	}

	// La conversación reciente entra del mensaje más nuevo al más
	// viejo hasta agotar su región; el orden final es cronológico.
	// Un mensaje único mayor que la región se resume o se recorta
	// con marca: no desborda en silencio (R-7).
	techoConv := techos[RegionConversacion]
	var recientes []Mensaje
	usados := 0
	for i := len(conv) - 1; i >= 0; i-- {
		if techoConv <= 0 {
			break
		}
		contenido := conv[i].Contenido
		t := EstimarTokens(contenido)
		if t > techoConv {
			if len(recientes) > 0 {
				break
			}
			contenido = ajustar(contenido, techoConv, p.Resumidor)
			t = EstimarTokens(contenido)
		}
		if usados+t > techoConv && len(recientes) > 0 {
			break
		}
		usados += t
		recientes = append(recientes, Mensaje{Papel: conv[i].Papel, Contenido: contenido})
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
