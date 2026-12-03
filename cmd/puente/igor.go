// La costura con Igor: el puente como cliente de su WebSocket.
//
// Igor expone GET /eventos, con su llave en la cabecera X-Igor-Key:
// por ese cauce empuja los eventos de su difusor y acepta peticiones
// {"texto": ...}. Su enrutador acusa recibo al instante por el
// difusor (un evento de tipo "acuse" con la frase en el título) y la
// respuesta de la petición vuelve por el mismo cauce cuando el ciclo
// cierra: el patrón de los dos carriles lo sirve el propio Igor.
//
// La costura pasa al chat los dos carriles y, de paso, los demás
// eventos (alertas, trabajos): es el flujo 2, Igor llamando.
package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"
)

// mensajeIgor es lo que baja por el WebSocket de Igor: un evento de
// su difusor (con tipo) o la respuesta de una petición (con texto o
// error). Las dos formas se distinguen por el campo tipo.
type mensajeIgor struct {
	Tipo    string `json:"tipo"`
	Titulo  string `json:"titulo"`
	Detalle string `json:"detalle"`
	Texto   string `json:"texto"`
	Error   string `json:"error"`
}

// costuraIgor es la conexión viva con Igor y el paso de mensajes
// entre su WebSocket y el chat del par.
type costuraIgor struct {
	conn      net.Conn
	responder func(texto string)

	mu      sync.Mutex
	enVuelo int
}

// conectarIgor abre el WebSocket de Igor y deja la escucha corriendo.
func conectarIgor(base, clave string, responder func(texto string)) (*costuraIgor, error) {
	u, err := url.Parse(strings.TrimSuffix(base, "/") + "/eventos")
	if err != nil {
		return nil, fmt.Errorf("dirección de Igor ilegible: %w", err)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		return nil, fmt.Errorf("conectando con Igor: %w", err)
	}
	lector := bufio.NewReader(conn)
	if err := apretónDeManosIgor(conn, lector, u, clave); err != nil {
		conn.Close()
		return nil, err
	}
	c := &costuraIgor{conn: conn, responder: responder}
	go c.escuchar(lector)
	go c.pulso()
	return c, nil
}

// apretónDeManosIgor es el apretón de senales.go con la cabecera de
// la llave de Igor añadida.
func apretónDeManosIgor(conn net.Conn, lector *bufio.Reader, u *url.URL, clave string) error {
	var semilla [16]byte
	if _, err := rand.Read(semilla[:]); err != nil {
		return err
	}
	claveWS := base64.StdEncoding.EncodeToString(semilla[:])
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nX-Igor-Key: %s\r\n\r\n", u.RequestURI(), u.Host, claveWS, clave)

	estado, err := lector.ReadString('\n')
	if err != nil {
		return fmt.Errorf("sin respuesta al abrir el WebSocket de Igor: %w", err)
	}
	if !strings.Contains(estado, "101") {
		return fmt.Errorf("el WebSocket de Igor no se abrió: %s", strings.TrimSpace(estado))
	}
	suma := sha1.Sum([]byte(claveWS + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	esperado := base64.StdEncoding.EncodeToString(suma[:])
	for {
		linea, err := lector.ReadString('\n')
		if err != nil {
			return err
		}
		if linea == "\r\n" {
			return nil
		}
		if strings.HasPrefix(strings.ToLower(linea), "sec-websocket-accept:") &&
			!strings.Contains(linea, esperado) {
			return fmt.Errorf("Sec-WebSocket-Accept de Igor no coincide")
		}
	}
}

// preguntar le pasa una petición a Igor por el WebSocket.
func (c *costuraIgor) preguntar(texto string) {
	b, err := json.Marshal(map[string]string{"texto": texto})
	if err != nil {
		return
	}
	c.mu.Lock()
	c.enVuelo++
	c.mu.Unlock()
	if _, err := c.conn.Write(marcoCliente(1, b)); err != nil {
		fmt.Println("puente: no pude preguntar a Igor:", err)
		c.mu.Lock()
		c.enVuelo--
		c.mu.Unlock()
	}
}

// pulso mantiene viva la conexión: el servidor da por muerta una
// conexión sin mensajes del cliente en tres minutos; un texto vacío
// cada dos la renueva (el servidor lo ignora: no es una petición).
func (c *costuraIgor) pulso() {
	t := time.NewTicker(2 * time.Minute)
	defer t.Stop()
	for range t.C {
		if _, err := c.conn.Write(marcoCliente(1, []byte(`{"texto":""}`))); err != nil {
			return
		}
	}
}

// escuchar lee el cauce de Igor hasta que se cierra.
func (c *costuraIgor) escuchar(lector *bufio.Reader) {
	for {
		carga, err := leerMensaje(lector, func(marco []byte) error {
			_, err := c.conn.Write(marco)
			return err
		})
		if err != nil {
			fmt.Println("puente: la costura con Igor se cerró:", err)
			return
		}
		c.procesar(carga)
	}
}

// procesar lleva un mensaje de Igor al chat, según su clase: el
// acuse de una petición en vuelo, un evento de Igor llamando, o la
// respuesta que cierra el ciclo.
func (c *costuraIgor) procesar(carga []byte) {
	var m mensajeIgor
	if err := json.Unmarshal(carga, &m); err != nil {
		return
	}
	switch {
	case m.Tipo == "acuse":
		c.mu.Lock()
		vuela := c.enVuelo > 0
		c.mu.Unlock()
		if vuela && m.Titulo != "" {
			c.responder(m.Titulo)
		}
	case m.Tipo != "":
		texto := m.Titulo
		if m.Detalle != "" && m.Detalle != m.Titulo {
			texto += " — " + m.Detalle
		}
		if texto != "" {
			c.responder(texto)
		}
	default:
		c.mu.Lock()
		if c.enVuelo > 0 {
			c.enVuelo--
		}
		c.mu.Unlock()
		texto := m.Texto
		if texto == "" {
			texto = m.Error
		}
		if texto != "" {
			c.responder(texto)
		}
	}
}
