// Pruebas de la lectura de señales de conversación del puente.
package main

import "testing"

func TestMensajesDeSenal(t *testing.T) {
	crudo := []byte(`{"type":"messages.new","event":{"messages":[
		{"id":"0xabc","chatId":"0x04par","from":"0x04par","text":"hola, soy la prueba","contentType":1},
		{"id":"0xdef","chatId":"0x04par","from":"0x04par","text":"","contentType":0}
	]}}`)
	msgs := mensajesDeSenal(crudo)
	if len(msgs) != 2 {
		t.Fatalf("mensajes = %d, quiero 2", len(msgs))
	}
	if msgs[0].Texto != "hola, soy la prueba" || msgs[0].De != "0x04par" {
		t.Fatalf("primer mensaje mal leído: %+v", msgs[0])
	}
}

func TestMensajesDeSenalAjena(t *testing.T) {
	if msgs := mensajesDeSenal([]byte(`{"type":"node.login","event":{}}`)); msgs != nil {
		t.Fatalf("una señal ajena rindió mensajes: %v", msgs)
	}
	if msgs := mensajesDeSenal([]byte(`no es json`)); msgs != nil {
		t.Fatalf("basura rindió mensajes: %v", msgs)
	}
}

func TestCorto(t *testing.T) {
	if got := corto("0x043a26f0c52d2aa9969db8c6d785b5325ba6e9b186d22f887f2b411096a990ee26"); got != "0x043a26f0…ee26" {
		t.Fatalf("corto = %q", got)
	}
	if got := corto("corta"); got != "corta" {
		t.Fatalf("corto de una corta = %q", got)
	}
}
