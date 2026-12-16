package main

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Bajas familia 5: si la marca de agua no se puede guardar en
// disco, no se confirma a Igor. Confirmar sin persistir declara
// guardado lo que un reinicio perdería; el evento se queda sin
// confirmar y la reposición lo traerá de nuevo.
func TestMarcaQueNoSeGuardaNoSeConfirma(t *testing.T) {
	cliente, servidor := net.Pipe()
	defer cliente.Close()
	defer servidor.Close()
	c := &costuraIgor{
		responder:  func(string) error { return nil },
		pendientes: map[string]bool{},
		vistos:     map[int64]bool{},
		// Carpeta inexistente: la escritura atómica falla.
		rutaMarca: filepath.Join(t.TempDir(), "no-existe", "marca"),
		conn:      cliente,
	}
	hecho := make(chan struct{})
	go func() {
		c.registrarEvento(1)
		close(hecho)
	}()
	_ = servidor.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
	buf := make([]byte, 128)
	if n, err := servidor.Read(buf); n != 0 {
		t.Fatalf("se confirmó a Igor sin guardar la marca: %d bytes (%v)", n, err)
	}
	select {
	case <-hecho:
	case <-time.After(2 * time.Second):
		t.Fatal("registrarEvento no terminó")
	}
	if c.marca != 1 {
		t.Fatalf("la marca en memoria debió avanzar igual: %d", c.marca)
	}
}

// Bajas familia 5 (guarda): con la marca guardada, la
// confirmación sí sale y el archivo lleva la marca.
func TestMarcaGuardadaSeConfirma(t *testing.T) {
	cliente, servidor := net.Pipe()
	defer cliente.Close()
	defer servidor.Close()
	ruta := filepath.Join(t.TempDir(), "marca")
	c := &costuraIgor{
		responder:  func(string) error { return nil },
		pendientes: map[string]bool{},
		vistos:     map[int64]bool{},
		rutaMarca:  ruta,
		conn:       cliente,
	}
	go c.registrarEvento(1)
	_ = servidor.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 128)
	n, err := servidor.Read(buf)
	if err != nil || n == 0 {
		t.Fatalf("la confirmación debió salir: n=%d err=%v", n, err)
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatalf("leer la marca guardada: %v", err)
	}
	if strings.TrimSpace(string(datos)) != "1" {
		t.Fatalf("marca guardada = %q, quiero 1", datos)
	}
}
