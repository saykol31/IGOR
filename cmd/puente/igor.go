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
//
// La correlación va por ID, no por contador: cada petición sale
// con su ID y la respuesta y el acuse lo traen de vuelta. Y los
// eventos viajan con la outbox de Igor: al conectar, la costura
// declara su marca de agua (?desde=N) y recibe lo no confirmado;
// al procesar cada evento, confirma la marca contigua
// ({"confirmar_hasta": N}) y la guarda en disco, para que una
// reconexión recupere lo pendiente en vez de perderlo.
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
	"os"
	"strings"
	"sync"
	"time"
)

// mensajeIgor es lo que baja por el WebSocket de Igor: un evento de
// su difusor (con tipo) o la respuesta de una petición (con texto o
// error). Las dos formas se distinguen por el campo tipo. El campo
// id es de dos naturalezas: en un evento es su ID de outbox
// (número); en una respuesta es el ID de la petición (texto). Se
// lee crudo y cada forma lo interpreta.
type mensajeIgor struct {
	Tipo       string          `json:"tipo"`
	Titulo     string          `json:"titulo"`
	Detalle    string          `json:"detalle"`
	Texto      string          `json:"texto"`
	Error      string          `json:"error"`
	PeticionID string          `json:"peticion_id"`
	IDCrudo    json.RawMessage `json:"id"`
}

// idEvento interpreta el id como ID de outbox (solo en eventos).
func (m mensajeIgor) idEvento() int64 {
	var n int64
	_ = json.Unmarshal(m.IDCrudo, &n)
	return n
}

// idRespuesta interpreta el id como ID de petición (solo en
// respuestas).
func (m mensajeIgor) idRespuesta() string {
	var s string
	_ = json.Unmarshal(m.IDCrudo, &s)
	return s
}

// costuraIgor es la costura con Igor y el paso de mensajes
// entre su WebSocket y el chat del par. La costura es un
// solo objeto en toda la vida del puente: su conexión va
// y viene por dentro (V) — cuando Igor cae o la conexión
// se corta, la supervisora cose de nuevo con espera
// creciente, y la marca de agua de la outbox hace que la
// reconexión recupere lo pendiente en vez de perderlo.
type costuraIgor struct {
	base      string
	clave     string
	responder func(texto string)

	muConn sync.Mutex
	conn   net.Conn
	muerta chan struct{} // se cierra cuando la conexión viva cae

	mu         sync.Mutex
	pendientes map[string]bool // peticiones en vuelo, por su ID
	secuencia  uint64
	marca      int64 // marca de agua de la outbox: confirmada hasta aquí, sin huecos
	vistos     map[int64]bool
	rutaMarca  string

	esperaBase time.Duration
	esperaMax  time.Duration
}

// nuevaCostura compone la costura, sin conectar: la
// supervisora cose la primera vez y cose de nuevo tras
// cada corte.
func nuevaCostura(base, clave, rutaMarca string, responder func(texto string)) *costuraIgor {
	return &costuraIgor{
		base: base, clave: clave, responder: responder,
		pendientes: map[string]bool{}, vistos: map[int64]bool{},
		marca: leerMarca(rutaMarca), rutaMarca: rutaMarca,
		esperaBase: 5 * time.Second, esperaMax: time.Minute,
	}
}

// conectar abre el WebSocket de Igor y deja la escucha y
// el pulso corriendo sobre esa conexión.
func (c *costuraIgor) conectar() error {
	u, err := url.Parse(strings.TrimSuffix(c.base, "/") + "/eventos")
	if err != nil {
		return fmt.Errorf("dirección de Igor ilegible: %w", err)
	}
	c.mu.Lock()
	marca := c.marca
	c.mu.Unlock()
	if marca > 0 {
		u.RawQuery = fmt.Sprintf("desde=%d", marca)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		return fmt.Errorf("conectando con Igor: %w", err)
	}
	lector := bufio.NewReader(conn)
	if err := apretónDeManosIgor(conn, lector, u, c.clave); err != nil {
		conn.Close()
		return err
	}
	muerta := make(chan struct{})
	c.muConn.Lock()
	c.conn = conn
	c.muerta = muerta
	c.muConn.Unlock()
	go c.escuchar(lector, conn, muerta)
	go c.pulso(conn, muerta)
	return nil
}

// muertaActual devuelve el canal de caída de la conexión
// viva (nil si no hay ninguna).
func (c *costuraIgor) muertaActual() <-chan struct{} {
	c.muConn.Lock()
	defer c.muConn.Unlock()
	return c.muerta
}

// siguienteEspera dobla la espera tras un fallo, con
// techo: la supervisora insiste sin martillear.
func siguienteEspera(actual, tope time.Duration) time.Duration {
	if actual *= 2; actual > tope {
		return tope
	}
	return actual
}

// supervisar mantiene la costura cosida para siempre:
// conecta, espera la caída, y cose de nuevo — con la
// espera creciendo entre fallos seguidos y volviendo a
// la base tras cada costura lograda.
func (c *costuraIgor) supervisar() {
	espera := c.esperaBase
	for {
		if err := c.conectar(); err != nil {
			fmt.Println("puente: no pude coser con Igor:", err, "— reintento en", espera)
			time.Sleep(espera)
			espera = siguienteEspera(espera, c.esperaMax)
			continue
		}
		fmt.Println("puente: costura con Igor en", c.base)
		espera = c.esperaBase
		<-c.muertaActual()
		fmt.Println("puente: la costura con Igor se cortó — coso de nuevo")
		time.Sleep(espera)
	}
}

// escribir manda un marco por la conexión viva; sin
// conexión o con ella rota, devuelve false.
func (c *costuraIgor) escribir(marco []byte) bool {
	c.muConn.Lock()
	defer c.muConn.Unlock()
	if c.conn == nil {
		return false
	}
	_, err := c.conn.Write(marco)
	return err == nil
}

// leerMarca lee la marca de agua guardada; sin archivo o ilegible,
// cero: la reposición pedirá todo lo no confirmado.
func leerMarca(ruta string) int64 {
	if ruta == "" {
		return 0
	}
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return 0
	}
	var n int64
	if _, err := fmt.Sscanf(strings.TrimSpace(string(datos)), "%d", &n); err != nil || n < 0 {
		return 0
	}
	return n
}

// guardarMarca persiste la marca de agua (temporal y renombre:
// un corte a mitad de escritura no deja una marca ilegible).
func (c *costuraIgor) guardarMarca() {
	if c.rutaMarca == "" {
		return
	}
	tmp := c.rutaMarca + ".tmp"
	if err := os.WriteFile(tmp, []byte(fmt.Sprintf("%d\n", c.marca)), 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, c.rutaMarca)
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

// preguntar le pasa una petición a Igor por el WebSocket, con
// su ID propio: el acuse y la respuesta lo traerán de vuelta y
// la costura los casa por él, no por orden de llegada.
func (c *costuraIgor) preguntar(texto string) {
	c.mu.Lock()
	c.secuencia++
	id := fmt.Sprintf("p-%d-%d", time.Now().UnixNano(), c.secuencia)
	c.pendientes[id] = true
	c.mu.Unlock()
	b, err := json.Marshal(map[string]string{"id": id, "texto": texto})
	if err != nil {
		return
	}
	if !c.escribir(marcoCliente(1, b)) {
		c.mu.Lock()
		delete(c.pendientes, id)
		c.mu.Unlock()
		c.responder("Igor no está al otro lado de la costura ahora mismo.")
	}
}

// registrarEvento anota un evento recibido de la outbox: avanza
// la marca de agua solo por terreno contiguo (un evento que
// llega por delante de un hueco espera en vistos), la persiste
// y la confirma a Igor. Sin ID (un Igor sin outbox) no hay nada
// que confirmar.
func (c *costuraIgor) registrarEvento(id int64) {
	if id <= 0 {
		return
	}
	c.mu.Lock()
	if c.vistos == nil {
		c.vistos = map[int64]bool{}
	}
	if id <= c.marca {
		c.mu.Unlock()
		return
	}
	if id == c.marca+1 {
		c.marca = id
		for c.vistos[c.marca+1] {
			delete(c.vistos, c.marca+1)
			c.marca++
		}
	} else {
		c.vistos[id] = true
		c.mu.Unlock()
		return
	}
	marca := c.marca
	c.mu.Unlock()
	c.guardarMarca()
	b, _ := json.Marshal(map[string]int64{"confirmar_hasta": marca})
	c.escribir(marcoCliente(1, b))
}

// pulso mantiene viva su conexión: el servidor da por muerta una
// conexión sin mensajes del cliente en tres minutos; un texto vacío
// cada dos la renueva (el servidor lo ignora: no es una petición).
// Muere con su conexión: cada costura nueva trae su pulso.
func (c *costuraIgor) pulso(conn net.Conn, muerta <-chan struct{}) {
	t := time.NewTicker(2 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-muerta:
			return
		case <-t.C:
			if _, err := conn.Write(marcoCliente(1, []byte(`{"texto":""}`))); err != nil {
				return
			}
		}
	}
}

// escuchar lee el cauce de Igor hasta que se cierra; al
// salir, marca la caída para que la supervisora cosa de
// nuevo y suelta la conexión si aún es la viva.
func (c *costuraIgor) escuchar(lector *bufio.Reader, conn net.Conn, muerta chan struct{}) {
	defer func() {
		c.muConn.Lock()
		if c.conn == conn {
			c.conn = nil
		}
		c.muConn.Unlock()
		conn.Close()
		close(muerta)
	}()
	for {
		carga, err := leerMensaje(lector, func(marco []byte) error {
			_, err := conn.Write(marco)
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
		c.registrarEvento(m.idEvento())
		// El acuse solo se dice si es de una petición en vuelo:
		// por su ID; sin ID (un Igor viejo), vale que haya alguna.
		c.mu.Lock()
		vuela := len(c.pendientes) > 0
		if m.PeticionID != "" {
			vuela = c.pendientes[m.PeticionID]
		}
		c.mu.Unlock()
		if vuela && m.Titulo != "" {
			c.responder(m.Titulo)
		}
	case m.Tipo != "":
		c.registrarEvento(m.idEvento())
		texto := m.Titulo
		if m.Detalle != "" && m.Detalle != m.Titulo {
			texto += " — " + m.Detalle
		}
		if texto != "" {
			c.responder(texto)
		}
	default:
		// La respuesta cierra su petición: sale del registro
		// por su ID; sin ID, cierra cualquiera en vuelo.
		c.mu.Lock()
		if id := m.idRespuesta(); id != "" {
			delete(c.pendientes, id)
		} else {
			for k := range c.pendientes {
				delete(c.pendientes, k)
				break
			}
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
