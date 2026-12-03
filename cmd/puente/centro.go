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
)

// peticionesDeSenal extrae los mensajes que un evento messages.new trae
// dentro de sus notificaciones del centro de actividad.
func peticionesDeSenal(crudo []byte) []mensajeEntrante {
	var s struct {
		Type  string `json:"type"`
		Event struct {
			Notifications []struct {
				Message *mensajeEntrante `json:"message"`
			} `json:"activityCenterNotifications"`
		} `json:"event"`
	}
	if err := json.Unmarshal(crudo, &s); err != nil || s.Type != "messages.new" {
		return nil
	}
	var salida []mensajeEntrante
	for _, n := range s.Event.Notifications {
		if n.Message != nil {
			salida = append(salida, *n.Message)
		}
	}
	return salida
}

// barrerPeticiones revisa el centro de actividad y acepta las
// peticiones de contacto que ya estuvieran esperando.
func barrerPeticiones(cli *cliente, par string) {
	crudo, err := cli.llamarRPCResultado("wakuext_activityCenterNotifications", []any{map[string]any{
		"cursor": "",
		"limit":  20,
	}})
	if err != nil {
		fmt.Println("puente: no se pudo revisar el centro de actividad —", err)
		return
	}
	var r struct {
		Notifications []struct {
			Message *mensajeEntrante `json:"message"`
		} `json:"notifications"`
	}
	if err := json.Unmarshal(crudo, &r); err != nil {
		fmt.Println("puente: centro de actividad ilegible —", err)
		return
	}
	fmt.Println("puente: centro de actividad —", len(r.Notifications), "notificaciones")
	for _, n := range r.Notifications {
		if n.Message == nil || n.Message.De == "" {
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
}
