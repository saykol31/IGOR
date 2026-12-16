// Pruebas de la lectura del centro de actividad del puente.
package main

import "testing"

func TestPeticionesDeSenal(t *testing.T) {
	crudo := []byte(`{"type":"messages.new","event":{"messages":[],"activityCenterNotifications":[
		{"id":"0x01","type":5,"message":{"id":"0xpeti","from":"0x04app","text":"soy yo desde la app","contentType":11}},
		{"id":"0x02","message":null}
	]}}`)
	ps := peticionesDeSenal(crudo)
	if len(ps) != 1 {
		t.Fatalf("peticiones = %d, quiero 1", len(ps))
	}
	if ps[0].ID != "0xpeti" || ps[0].De != "0x04app" {
		t.Fatalf("petición mal leída: %+v", ps[0])
	}
	if ps := peticionesDeSenal([]byte(`{"type":"node.ready","event":{}}`)); ps != nil {
		t.Fatalf("una señal ajena rindió peticiones: %v", ps)
	}
}
