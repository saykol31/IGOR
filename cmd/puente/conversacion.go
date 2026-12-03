// La conversación del puente: hablar con un par y escuchar lo que llega.
//
// Con -par puesto, el puente puede presentarse (petición de contacto),
// abrir el chat 1:1 — cuyo id ES la clave pública del otro — y enviar un
// mensaje. Y siempre escucha: cada mensaje que llega se imprime, y con
// -aceptar las peticiones de contacto del par se aceptan solas.
//
// Es la rebanada 2: el circuito puente a puente, sin app y sin familia.
package main

import (
	"encoding/json"
	"fmt"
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

// corto abrevia una clave pública para imprimirla sin inundar la terminal.
func corto(clave string) string {
	if len(clave) <= 16 {
		return clave
	}
	return clave[:10] + "…" + clave[len(clave)-4:]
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
		if err := cli.llamarRPC("wakuext_sendChatMessage", []any{map[string]any{"chatId": par, "text": mensaje, "contentType": 1}}); err != nil {
			return fmt.Errorf("enviando el mensaje: %w", err)
		}
		fmt.Println("puente: mensaje enviado a", corto(par))
	}
	return nil
}

// consumirSenales escucha las señales tras el login hasta que el canal
// se cierra: imprime los mensajes recibidos y los sobres enviados, y
// acepta las peticiones de contacto del par si aceptar está activo.
// La aceptación se intenta con el id de los primeros mensajes del par:
// la petición viaja como mensaje y su id es el que la aceptación pide.
func consumirSenales(senales *conexionSenales, cli *cliente, par string, aceptar bool) {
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
			for _, m := range mensajesDeSenal(crudo) {
				if m.Texto != "" {
					fmt.Printf("puente: mensaje de %s: %s\n", corto(m.De), m.Texto)
				}
				if aceptar && !aceptado && intentos < 3 && par != "" && m.De == par {
					intentos++
					err := cli.llamarRPC("wakuext_acceptContactRequest", []any{map[string]any{"id": m.ID, "contactId": m.De}})
					if err == nil {
						aceptado = true
						fmt.Println("puente: petición de contacto de", corto(par), "aceptada")
					}
				}
			}
		}
	}
}
