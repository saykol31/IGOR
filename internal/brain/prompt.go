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
)

// Partes es lo que el coordinador quiere meter en la ventana.
type Partes struct {
	Identidad    string
	Tarea        string
	Memoria      string
	Observacion  string
	Conversacion []Mensaje
}

// EstimarTokens estima los tokens de un texto. Es un estimador, no
// el tokenizador: para español, ~3,5 caracteres por token. El número
// que manda es el que llama.cpp reporte en el campo; este sirve
// para repartir la arena antes de preguntar.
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
// su techo y la reserva de respuesta intacta.
func (p Presupuesto) Ensamblar(partes Partes) (sistema string, mensajes []Mensaje) {
	identidad := recortar(partes.Identidad, p.Regiones[RegionIdentidad])
	tarea := recortar(partes.Tarea, p.Regiones[RegionTarea])
	memoria := recortar(partes.Memoria, p.Regiones[RegionMemoria])
	observacion := recortar(partes.Observacion, p.Regiones[RegionObservacion])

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
	techoConv := p.Regiones[RegionConversacion]
	var recientes []Mensaje
	usados := 0
	for i := len(partes.Conversacion) - 1; i >= 0; i-- {
		t := EstimarTokens(partes.Conversacion[i].Contenido)
		if usados+t > techoConv && len(recientes) > 0 {
			break
		}
		usados += t
		recientes = append(recientes, partes.Conversacion[i])
	}
	for i, j := 0, len(recientes)-1; i < j; i, j = i+1, j-1 {
		recientes[i], recientes[j] = recientes[j], recientes[i]
	}
	mensajes = append(mensajes, recientes...)
	if tarea != "" {
		mensajes = append(mensajes, Mensaje{Papel: "user", Contenido: tarea})
	}
	return sistema, mensajes
}
