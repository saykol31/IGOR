// Pruebas del lector de marcos WebSocket del puente: marcos cortos, con
// largo extendido de 16 y de 64 bits, enmascarados y mensajes partidos.
package main

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// marcoServidor arma un marco como los que manda status-backend
// (sin enmascarar, que es lo que hace un servidor).
func marcoServidor(fin bool, op byte, carga []byte) []byte {
	var b bytes.Buffer
	primero := op
	if fin {
		primero |= 0x80
	}
	b.WriteByte(primero)
	switch {
	case len(carga) < 126:
		b.WriteByte(byte(len(carga)))
	case len(carga) <= 0xFFFF:
		b.WriteByte(126)
		var ext [2]byte
		binary.BigEndian.PutUint16(ext[:], uint16(len(carga)))
		b.Write(ext[:])
	default:
		b.WriteByte(127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(len(carga)))
		b.Write(ext[:])
	}
	b.Write(carga)
	return b.Bytes()
}

func TestMarcoCorto(t *testing.T) {
	r := bufio.NewReader(bytes.NewReader(marcoServidor(true, 1, []byte("hola"))))
	msg, err := leerMensaje(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg) != "hola" {
		t.Fatalf("mensaje = %q, quiero %q", msg, "hola")
	}
}

func TestMarcoLargo16(t *testing.T) {
	carga := []byte(strings.Repeat("a", 300))
	r := bufio.NewReader(bytes.NewReader(marcoServidor(true, 1, carga)))
	msg, err := leerMensaje(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg, carga) {
		t.Fatalf("mensaje de %d bytes no coincide", len(msg))
	}
}

func TestMarcoLargo64(t *testing.T) {
	carga := []byte(strings.Repeat("b", 70_000))
	r := bufio.NewReader(bytes.NewReader(marcoServidor(true, 1, carga)))
	msg, err := leerMensaje(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(msg, carga) {
		t.Fatalf("mensaje de %d bytes no coincide", len(msg))
	}
}

func TestMensajeFragmentado(t *testing.T) {
	var b bytes.Buffer
	b.Write(marcoServidor(false, 1, []byte("pri")))
	b.Write(marcoServidor(false, 0, []byte("me")))
	b.Write(marcoServidor(true, 0, []byte("ro")))
	r := bufio.NewReader(&b)
	msg, err := leerMensaje(r, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(msg) != "primero" {
		t.Fatalf("mensaje = %q, quiero %q", msg, "primero")
	}
}

func TestHashClave(t *testing.T) {
	// SHA-256 de "password" con el prefijo de la convención de status-go.
	if got := hashClave("password"); got != "0x5e884898da28047151d0e56f8dc6292773603d0d6aabbdd62a11ef721d1542d8" {
		t.Fatalf("hashClave = %s", got)
	}
}

func TestMarcoBitsReservadosRechazado(t *testing.T) {
	for _, rsv := range []byte{0x40, 0x20, 0x10} {
		marco := marcoServidor(true, 1, []byte("hola"))
		marco[0] |= rsv
		r := bufio.NewReader(bytes.NewReader(marco))
		if _, err := leerMensaje(r, nil); err == nil {
			t.Fatalf("bit reservado %#x aceptado", rsv)
		}
	}
}

func TestMarcoServidorEnmascaradoRechazado(t *testing.T) {
	// RFC 6455: el servidor nunca enmascara; un marco enmascarado
	// llegando al cliente es violación de protocolo.
	carga := []byte("hola")
	mascara := [4]byte{1, 2, 3, 4}
	var b bytes.Buffer
	b.WriteByte(0x81)
	b.WriteByte(0x80 | byte(len(carga)))
	b.Write(mascara[:])
	for i, c := range carga {
		b.WriteByte(c ^ mascara[i%4])
	}
	r := bufio.NewReader(&b)
	if _, err := leerMensaje(r, nil); err == nil {
		t.Fatal("marco de servidor enmascarado aceptado")
	}
}
