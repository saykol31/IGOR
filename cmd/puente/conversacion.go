// La conversación del puente: hablar con un par y escuchar lo que llega.
//
// Con -par puesto, el puente puede presentarse (petición de contacto),
// abrir el chat 1:1 — cuyo id ES la clave pública del otro — y enviar un
// mensaje. Y siempre escucha: cada mensaje que llega se imprime, y con
// -aceptar las peticiones de contacto se aceptan solas — las del par
// señalado con -par, o las de quien escriba si no se señaló ninguno.
//
// Es la rebanada 2: el circuito puente a puente, sin app y sin familia.
package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"igor/internal/utilidades"
)

// mensajeEntrante es lo que el puente entiende de un mensaje recibido.
type mensajeEntrante struct {
	ID          string `json:"id"`
	ChatID      string `json:"chatId"`
	De          string `json:"from"`
	Texto       string `json:"text"`
	ContentType int64  `json:"contentType"`
}

// mensajesDeSenal extrae los mensajes de una señal messages.new.
func mensajesDeSenal(crudo []byte) []mensajeEntrante {
	var s struct {
		Type  string `json:"type"`
		Event struct {
			Messages []mensajeEntrante `json:"messages"`
		} `json:"event"`
	}
	if err := json.Unmarshal(crudo, &s); err != nil || s.Type != "messages.new" {
		return nil
	}
	return s.Event.Messages
}

// tipoContenidoPeticion es el contentType CONTACT_REQUEST
// de status-go (protobuf ChatMessage_ContentType = 11).
const tipoContenidoPeticion = 11

// esPeticionContacto dice si el mensaje ES una petición de
// contacto, no un texto cualquiera: aceptar por descarte
// cualquier mensaje del par era aceptar sin que hubiera
// petición (medias repasada 2026-12-15).
func esPeticionContacto(m mensajeEntrante) bool {
	return m.ContentType == tipoContenidoPeticion
}

// corto abrevia una clave pública para imprimirla sin inundar la terminal.
func corto(clave string) string {
	// Lo que se imprime de un par remoto va saneado: un
	// remitente con ESC o saltos no pinta la consola ni
	// forja líneas del puente (bajas familia 1).
	if len(clave) <= 16 {
		return utilidades.SanearUnaLinea(clave)
	}
	return utilidades.SanearUnaLinea(clave[:10] + "…" + clave[len(clave)-4:])
}

// lineaMensajePuente es la línea de consola de un mensaje
// recibido, con remitente y texto saneados a una línea.
func lineaMensajePuente(de, texto string) string {
	return fmt.Sprintf("puente: mensaje de %s: %s",
		corto(de), utilidades.SanearUnaLinea(texto))
}

// presentarseYEnviar hace la parte activa de la conversación: petición
// de contacto (si se pidió), apertura del chat 1:1 y el mensaje (si hay).
func presentarseYEnviar(cli *cliente, par, peticion, mensaje string) error {
	if peticion != "" {
		if err := cli.llamarRPC("wakuext_sendContactRequest", []any{map[string]any{"id": par, "message": peticion}}); err != nil {
			return fmt.Errorf("enviando la petición de contacto: %w", err)
		}
		fmt.Println("puente: petición de contacto enviada a", corto(par))
	}
	if err := cli.llamarRPC("wakuext_createOneToOneChat", []any{map[string]any{"id": par}}); err != nil {
		return fmt.Errorf("abriendo el chat con el par: %w", err)
	}
	if mensaje != "" {
		if err := enviarTroceado(mensaje, func(parte string) error {
			return cli.llamarRPC("wakuext_sendChatMessage", []any{map[string]any{"chatId": par, "text": parte, "contentType": 1}})
		}); err != nil {
			return fmt.Errorf("enviando el mensaje: %w", err)
		}
		fmt.Println("puente: mensaje enviado a", corto(par))
	}
	return nil
}

// esParAutorizado es la puerta de identidad de la costura: solo
// el par señalado habla con Igor. Comparación exacta salvo
// mayúsculas del hex; vacío nunca pasa. El rechazo se registra
// (2026-12-16: el «Hola» de Ezekiel se descartó en silencio
// porque el par aún era otra cuenta, y pareció que Igor no
// respondía).
func esParAutorizado(de, par string) bool {
	de = strings.TrimSpace(de)
	par = strings.TrimSpace(par)
	return de != "" && par != "" && strings.EqualFold(de, par)
}

// consumirSenales escucha las señales tras el login hasta que el canal
// se cierra: imprime los mensajes recibidos y los sobres enviados, y
// acepta peticiones de contacto si aceptar está activo.
//
// A quién aceptar: al par señalado con -par; si no se señaló ninguno,
// a quien escriba — el puente que escucha aprende a su par del primer
// mensaje que le llega. La aceptación se intenta con el id de los
// mensajes del candidato (la petición viaja como mensaje y su id es el
// que la aceptación pide), y cada intento fallido se imprime: en la
// rebanada 2 los intentos ni siquiera corrieron — la terminal que
// escuchaba no llevaba -par y la condición lo exigía — y el silencio
// lo disfrazó de fallo de la aceptación.
func consumirSenales(senales *conexionSenales, cli *cliente, par, propia string, aceptar bool, costura *costuraIgor) {
	aceptado := false
	intentos := 0
	for crudo := range senales.mensajes {
		var tipo struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(crudo, &tipo); err != nil {
			continue
		}
		switch tipo.Type {
		case "envelope.sent":
			fmt.Println("puente: sobre enviado — entregado al menos a un par de la red")
		case "messages.new":
			candidatos := mensajesDeSenal(crudo)
			candidatos = append(candidatos, peticionesDeSenal(crudo)...)
			for _, m := range candidatos {
				if m.Texto != "" {
					fmt.Println(lineaMensajePuente(m.De, m.Texto))
				}
				// La costura: lo que el par autorizado escribe se le
				// pasa a Igor como petición; su acuse y su respuesta
				// vuelven solos por el WebSocket de Igor.
				if costura != nil && m.ContentType == 1 && m.Texto != "" {
					if esParAutorizado(m.De, par) {
						costura.preguntar(m.Texto)
					} else if !esParAutorizado(m.De, propia) {
						fmt.Println("puente: mensaje de", corto(m.De), "no pasa a Igor: no es el par autorizado")
					}
				}
				if aceptar && !aceptado && intentos < 6 && esPeticionContacto(m) && m.De != "" && (par == "" || esParAutorizado(m.De, par)) {
					intentos++
					if err := cli.llamarRPC("wakuext_acceptContactRequest", []any{map[string]any{"id": m.ID, "contactId": m.De}}); err == nil {
						aceptado = true
						fmt.Println("puente: petición de contacto de", corto(m.De), "aceptada")
					} else {
						fmt.Println("puente: aceptación no lograda con un mensaje de", corto(m.De), "—", utilidades.SanearUnaLinea(err.Error()))
					}
				}
			}
		}
	}
}
