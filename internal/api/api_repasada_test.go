package api

import (
	"bufio"
	"errors"
	"io"
	"net"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"igor/internal/communication"
)

// connMuerta: escribe siempre con error; leer bloquea hasta cerrar.
type connMuerta struct {
	cerrada  chan struct{}
	unaVez   sync.Once
	alCerrar func()
}

func (c *connMuerta) Read([]byte) (int, error)  { <-c.cerrada; return 0, io.EOF }
func (c *connMuerta) Write([]byte) (int, error) { return 0, errors.New("escritor muerto") }
func (c *connMuerta) Close() error {
	c.unaVez.Do(func() {
		close(c.cerrada)
		if c.alCerrar != nil {
			c.alCerrar()
		}
	})
	return nil
}
func (c *connMuerta) LocalAddr() net.Addr              { return nil }
func (c *connMuerta) RemoteAddr() net.Addr             { return nil }
func (c *connMuerta) SetDeadline(time.Time) error      { return nil }
func (c *connMuerta) SetReadDeadline(time.Time) error  { return nil }
func (c *connMuerta) SetWriteDeadline(time.Time) error { return nil }

// Alta 26: si el escritor muere, la conexión entera se cierra y
// servirEventos vuelve; no queda colgada hasta el plazo de lectura.
func TestServirEventosEscritorMuertoCierra(t *testing.T) {
	difusor := communication.NuevoDifusor()
	s := &Servidor{difusor: difusor}
	lectorTubo, escritorTubo := io.Pipe()
	conn := &connMuerta{cerrada: make(chan struct{}), alCerrar: func() { escritorTubo.Close() }}
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.servirEventos(httptest.NewRequest("GET", "/eventos", nil), conn, bufio.NewReader(lectorTubo))
	}()
	// Dar tiempo a la suscripción y publicar: el escritor
	// intenta salir y muere.
	time.Sleep(50 * time.Millisecond)
	difusor.Publicar(communication.Evento{Tipo: "alerta", Titulo: "prueba"})
	select {
	case <-hecho:
	case <-time.After(2 * time.Second):
		escritorTubo.Close()
		t.Fatal("servirEventos quedó colgado con el escritor muerto")
	}
}
