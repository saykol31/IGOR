// El centro de actividad del puente: las peticiones que esperan.
//
// Una petición de contacto que llega con el puente apagado no vuelve a
// pasar por las señales al arrancar — pero sigue viva en el centro de
// actividad del mensajero, con su mensaje y su id verdadero, que es el
// que wakuext_acceptContactRequest pide (así lo usan las propias
// pruebas de status-go). Al arrancar con -aceptar, el puente barre el
// centro y acepta las que hubiera.
package main

import (
	"encoding/json"
	"fmt"

	"igor/internal/utilidades"
)

// tipoNotificacionPeticion es ActivityCenterType
// ContactRequest en status-go.
const tipoNotificacionPeticion = 5

// peticionesDeSenal extrae los mensajes que un evento messages.new trae
// dentro de sus notificaciones del centro de actividad.
func peticionesDeSenal(crudo []byte) []mensajeEntrante {
	var s struct {
		Type  string `json:"type"`
		Event struct {
			Notifications []struct {
				Tipo    int64            `json:"type"`
				Message *mensajeEntrante `json:"message"`
			} `json:"activityCenterNotifications"`
		} `json:"event"`
	}
	if err := json.Unmarshal(crudo, &s); err != nil || s.Type != "messages.new" {
		return nil
	}
	var salida []mensajeEntrante
	for _, n := range s.Event.Notifications {
		// Solo la notificación de petición de contacto
		// (tipo 5 en status-go) o el mensaje-petición
		// mismo; otra notificación no se acepta por
		// descarte (medias repasada 2026-12-15).
		if n.Message != nil && (n.Tipo == tipoNotificacionPeticion || esPeticionContacto(*n.Message)) {
			salida = append(salida, *n.Message)
		}
	}
	return salida
}

// paginasMaximasCentro acota el barrido del centro: 50 páginas
// de 20 son 1.000 notificaciones; pasado eso se declara y se
// para, no se persigue un cursor que nunca se agota.
const paginasMaximasCentro = 50

// barrerPeticiones revisa el centro de actividad y acepta las
// peticiones de contacto que ya estuvieran esperando. Pagina
// con el cursor de la respuesta hasta agotarlo (bajas familia
// 9): con limit 20 a secas, la petición 21 nunca se aceptaba.
func barrerPeticiones(cli *cliente, par string) {
	cursor := ""
	for pagina := 0; ; pagina++ {
		if pagina >= paginasMaximasCentro {
			fmt.Println("puente: centro de actividad — techo de", paginasMaximasCentro, "páginas alcanzado, pueden quedar peticiones sin barrer")
			return
		}
		siguiente, seguir := barrerPaginaCentro(cli, par, cursor)
		if !seguir || siguiente == "" || siguiente == cursor {
			return
		}
		cursor = siguiente
	}
}

// barrerPaginaCentro barre una página y devuelve el cursor de
// la siguiente; seguir=false si la página no se pudo leer.
func barrerPaginaCentro(cli *cliente, par, cursor string) (siguiente string, seguir bool) {
	crudo, err := cli.llamarRPCResultado("wakuext_activityCenterNotifications", []any{map[string]any{
		"cursor": cursor,
		"limit":  20,
	}})
	if err != nil {
		fmt.Println("puente: no se pudo revisar el centro de actividad —", utilidades.SanearUnaLinea(err.Error()))
		return "", false
	}
	var r struct {
		Cursor        string `json:"cursor"`
		Notifications []struct {
			Tipo    int64            `json:"type"`
			Message *mensajeEntrante `json:"message"`
		} `json:"notifications"`
	}
	if err := json.Unmarshal(crudo, &r); err != nil {
		fmt.Println("puente: centro de actividad ilegible —", utilidades.SanearUnaLinea(err.Error()))
		return "", false
	}
	fmt.Println("puente: centro de actividad —", len(r.Notifications), "notificaciones")
	for _, n := range r.Notifications {
		if n.Message == nil || n.Message.De == "" {
			continue
		}
		if n.Tipo != tipoNotificacionPeticion && !esPeticionContacto(*n.Message) {
			continue
		}
		m := n.Message
		if par != "" && m.De != par {
			continue
		}
		if err := cli.llamarRPC("wakuext_acceptContactRequest", []any{map[string]any{"id": m.ID, "contactId": m.De}}); err == nil {
			fmt.Println("puente: petición de contacto de", corto(m.De), "aceptada (estaba esperando)")
		} else {
			fmt.Println("puente: aceptación no lograda con la petición de", corto(m.De), "—", err)
		}
	}
	return r.Cursor, true
}
