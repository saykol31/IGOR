package api

import (
	"bufio"
	"bytes"
	"testing"
)

// Bajas 2026-12-15, candidata a media 2: una conexión sana pero
// ociosa contesta pong al ping del servidor. Cada trama recibida
// —pong incluido— debe renovar el plazo de lectura; si solo lo
// renueva un mensaje completo, muere a los tres minutos.
func TestPongRenuevaActividadDeLecturaWS(t *testing.T) {
	var crudo []byte
	crudo = append(crudo, tramaCliente(true, 0xA, []byte("vida"))...)
	crudo = append(crudo, tramaCliente(true, 0x9, []byte("hb"))...)
	crudo = append(crudo, tramaCliente(true, 0x1, []byte("hola"))...)

	actividad := 0
	msg, err := leerMensajeConActividad(
		bufio.NewReader(bytes.NewReader(crudo)),
		func(byte, []byte) {},
		func() { actividad++ },
	)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg) != "hola" {
		t.Fatalf("mensaje inesperado: %q", msg)
	}
	if actividad != 3 {
		t.Fatalf("pong, ping y texto debían renovar actividad 3 veces; renovaron %d", actividad)
	}
}
