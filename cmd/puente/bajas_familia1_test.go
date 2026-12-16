package main

import (
	"bufio"
	"net"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestApretonIgorRechazaLlaveConCRLF(t *testing.T) {
	cliente, servidor := net.Pipe()
	defer cliente.Close()
	defer servidor.Close()
	_ = cliente.SetDeadline(time.Now().Add(2 * time.Second))
	u, _ := url.Parse("ws://127.0.0.1:8471/eventos")
	err := apretónDeManosIgor(cliente, bufio.NewReader(cliente), u, "llave\r\nX-Inyectada: 1")
	if err == nil {
		t.Fatal("llave con CRLF aceptada")
	}
	// Nada debió salir por el cable.
	_ = servidor.SetReadDeadline(time.Now().Add(100 * time.Millisecond))
	buf := make([]byte, 64)
	if n, _ := servidor.Read(buf); n != 0 {
		t.Fatalf("salieron %d bytes con la llave inyectada: %q", n, buf[:n])
	}
}

func TestLineaMensajePuenteSaneaANSIYSaltos(t *testing.T) {
	linea := lineaMensajePuente("0x04par", "hola\npuente: forjado\x1b[31m")
	if strings.ContainsAny(linea, "\n\x1b") {
		t.Fatalf("línea de consola sin sanear: %q", linea)
	}
}
