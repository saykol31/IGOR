package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// TestCosturaAcuseYRespuesta: con una petición en vuelo, el acuse se
// pasa al chat y la respuesta cierra el ciclo por su ID.
func TestCosturaAcuseYRespuesta(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) error { dichos = append(dichos, s); return nil },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","id":1,"peticion_id":"p-1","titulo":"Sí, amo.","detalle":"recibo"}`))
	c.procesar([]byte(`{"id":"p-1","texto":"La casa está bien."}`))
	if len(dichos) != 2 || dichos[0] != "Sí, amo." || dichos[1] != "La casa está bien." {
		t.Fatalf("dichos = %v", dichos)
	}
	if len(c.pendientes) != 0 {
		t.Fatalf("pendientes = %v, quiero ninguno", c.pendientes)
	}
	if c.marca != 1 {
		t.Fatalf("marca = %d, quiero 1 (el acuse también es evento de la outbox)", c.marca)
	}
}

// TestCosturaAcuseDeOtraPeticion: el acuse de una petición que no
// está en vuelo en esta costura no se cuela en el chat, aunque haya
// otra en vuelo — la correlación es por ID, no por contador.
func TestCosturaAcuseDeOtraPeticion(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","id":3,"peticion_id":"p-9","titulo":"Sí, amo.","detalle":"recibo"}`))
	if dichos != 0 {
		t.Fatalf("se pasaron %d acuses de otra petición", dichos)
	}
}

// TestCosturaAcuseSinVuelo: un acuse sin petición en vuelo no se
// cuela en el chat.
func TestCosturaAcuseSinVuelo(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","peticion_id":"p-1","titulo":"Sí, amo.","detalle":"recibo"}`))
	if dichos != 0 {
		t.Fatalf("se pasaron %d acuses sin vuelo", dichos)
	}
}

// TestCosturaEvento: un evento de Igor llamando (una alerta) sí pasa.
func TestCosturaEvento(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) error { dichos = append(dichos, s); return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","titulo":"Disco al 87%","detalle":"G-DRIVE"}`))
	if len(dichos) != 1 || dichos[0] != "Disco al 87% — G-DRIVE" {
		t.Fatalf("dichos = %v", dichos)
	}
}

// TestCosturaMarcaContigua: la marca de agua solo avanza por
// terreno contiguo; un evento adelantado espera en vistos hasta
// que el hueco llega, y un repetido no mueve nada.
func TestCosturaMarcaContigua(t *testing.T) {
	c := &costuraIgor{responder: func(string) error { return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos"}`))
	if c.marca != 0 {
		t.Fatalf("marca = %d con el 1 sin llegar, quiero 0", c.marca)
	}
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	if c.marca != 2 {
		t.Fatalf("marca = %d al cerrar el hueco, quiero 2", c.marca)
	}
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos otra vez"}`))
	if c.marca != 2 {
		t.Fatalf("marca = %d tras un repetido, quiero 2", c.marca)
	}
}

// V: la costura nota el corte y cose de nuevo — el servidor
// falso corta la primera conexión y acepta la segunda.
func TestCosturaReconecta(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var mu sync.Mutex
	var conns []net.Conn
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if err := apretónServidorFalso(conn); err != nil {
				conn.Close()
				continue
			}
			mu.Lock()
			conns = append(conns, conn)
			mu.Unlock()
		}
	}()

	c := nuevaCostura("http://"+ln.Addr().String(), "clave", "", func(string) error { return nil })
	if err := c.conectar(); err != nil {
		t.Fatalf("la primera costura: %v", err)
	}
	// El alta en la lista corre en la goroutine del
	// servidor: se espera a que la primera conexión conste.
	tope1 := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		hay := len(conns)
		mu.Unlock()
		if hay >= 1 {
			break
		}
		if time.Now().After(tope1) {
			t.Fatal("el servidor no registró la primera conexión")
		}
		time.Sleep(10 * time.Millisecond)
	}
	mu.Lock()
	primera := conns[0]
	mu.Unlock()
	primera.Close() // el corte
	select {
	case <-c.muertaActual():
	case <-time.After(3 * time.Second):
		t.Fatal("la costura no notó el corte")
	}
	if err := c.conectar(); err != nil {
		t.Fatalf("la reconexión: %v", err)
	}
	// El alta en la lista del servidor corre en su goroutine:
	// se espera a que la segunda conexión conste, con plazo.
	tope := time.Now().Add(3 * time.Second)
	for {
		mu.Lock()
		n := len(conns)
		mu.Unlock()
		if n == 2 {
			break
		}
		if time.Now().After(tope) {
			t.Fatalf("el servidor debió ver dos conexiones; vio %d", n)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// apretónServidorFalso responde el 101 que el cliente espera.
func apretónServidorFalso(conn net.Conn) error {
	lector := bufio.NewReader(conn)
	clave := ""
	for {
		linea, err := lector.ReadString('\n')
		if err != nil {
			return err
		}
		if strings.HasPrefix(strings.ToLower(linea), "sec-websocket-key:") {
			clave = strings.TrimSpace(linea[len("Sec-WebSocket-Key:"):])
		}
		if linea == "\r\n" {
			break
		}
	}
	suma := sha1.Sum([]byte(clave + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	aceptar := base64.StdEncoding.EncodeToString(suma[:])
	_, err := fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", aceptar)
	return err
}

// V: la espera de la supervisora dobla y se queda en el techo.
func TestSiguienteEspera(t *testing.T) {
	if e := siguienteEspera(5*time.Second, time.Minute); e != 10*time.Second {
		t.Fatalf("5s debía doblar a 10s; dio %s", e)
	}
	if e := siguienteEspera(40*time.Second, time.Minute); e != time.Minute {
		t.Fatalf("40s debía quedarse en el techo de 1m; dio %s", e)
	}
}
