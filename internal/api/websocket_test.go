package api

import (
	"bufio"
	"bytes"
	"io"
	"testing"
)

// tramaCliente construye una trama de cliente (enmascarada)
// para las pruebas del lector.
func tramaCliente(fin bool, op byte, datos []byte) []byte {
	var b []byte
	primero := op
	if fin {
		primero |= 0x80
	}
	b = append(b, primero)
	mascara := [4]byte{0x11, 0x22, 0x33, 0x44}
	if len(datos) < 126 {
		b = append(b, 0x80|byte(len(datos)))
	} else {
		b = append(b, 0x80|126, byte(len(datos)>>8), byte(len(datos)))
	}
	b = append(b, mascara[:]...)
	for i, d := range datos {
		b = append(b, d^mascara[i%4])
	}
	return b
}

// T-03: un mensaje fragmentado se reensambla entero, y un
// ping en medio se contesta con un pong del mismo cuerpo.
func TestLeerMensajeFragmentadoYPing(t *testing.T) {
	var crudo []byte
	crudo = append(crudo, tramaCliente(false, 0x1, []byte("hola "))...)
	crudo = append(crudo, tramaCliente(true, 0x9, []byte("hb"))...)
	crudo = append(crudo, tramaCliente(true, 0x0, []byte("mundo"))...)
	var pongs [][]byte
	responder := func(op byte, datos []byte) {
		if op == 0xA {
			pongs = append(pongs, datos)
		}
	}
	msg, err := leerMensaje(bufio.NewReader(bytes.NewReader(crudo)), responder)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg) != "hola mundo" {
		t.Fatalf("el mensaje debía reensamblarse: %q", msg)
	}
	if len(pongs) != 1 || string(pongs[0]) != "hb" {
		t.Fatalf("el ping debía contestarse con un pong del mismo cuerpo: %v", pongs)
	}
}

// T-03: el cierre se contesta con cierre y termina la lectura.
func TestLeerMensajeCierre(t *testing.T) {
	crudo := tramaCliente(true, 0x8, []byte{})
	cierres := 0
	responder := func(op byte, _ []byte) {
		if op == 0x8 {
			cierres++
		}
	}
	_, err := leerMensaje(bufio.NewReader(bytes.NewReader(crudo)), responder)
	if err != io.EOF {
		t.Fatalf("el cierre debía terminar con EOF: %v", err)
	}
	if cierres != 1 {
		t.Fatalf("el cierre debía contestarse con cierre: %d", cierres)
	}
}
