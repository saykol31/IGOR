package api

import (
	"bufio"
	"bytes"
	"errors"
	"testing"
)

// I: una trama de cliente sin máscara viola el RFC y
// cierra la conexión, no se lee como si nada.
func TestTramaSinMascaraEsProtocolo(t *testing.T) {
	cruda := []byte{0x81, 0x02, 'h', 'i'}
	_, err := leerMensaje(bufio.NewReader(bytes.NewReader(cruda)), nil)
	if !errors.Is(err, errProtocoloWS) {
		t.Fatalf("la trama sin máscara debió ser violación de protocolo: %v", err)
	}
}

// I: las tramas de control no se fragmentan ni pasan de
// 125 bytes.
func TestControlIlegalEsProtocolo(t *testing.T) {
	fragmentado := tramaCliente(false, 0x9, []byte("x"))
	if _, err := leerMensaje(bufio.NewReader(bytes.NewReader(fragmentado)), nil); !errors.Is(err, errProtocoloWS) {
		t.Fatalf("el ping fragmentado debió ser violación: %v", err)
	}
	largo := tramaCliente(true, 0x9, make([]byte, 200))
	if _, err := leerMensaje(bufio.NewReader(bytes.NewReader(largo)), nil); !errors.Is(err, errProtocoloWS) {
		t.Fatalf("el ping de 200 bytes debió ser violación: %v", err)
	}
}

// I: la trama enmascarada de siempre sigue leyéndose.
func TestTramaEnmascaradaSigue(t *testing.T) {
	ok := tramaCliente(true, 0x1, []byte("hola"))
	msg, err := leerMensaje(bufio.NewReader(bytes.NewReader(ok)), nil)
	if err != nil || string(msg) != "hola" {
		t.Fatalf("la trama enmascarada debió leerse: %q, %v", msg, err)
	}
}
