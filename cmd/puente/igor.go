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
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"igor/internal/utilidades"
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
	Repuesto   bool            `json:"repuesto"`
	Nivel      int             `json:"nivel"`
	Cuando     time.Time       `json:"cuando"`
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
// plazoPendiente es lo que una petición en vuelo puede
// esperar su respuesta antes de caducar: el cerebro admite
// llamadas de diez minutos y un ciclo puede encadenar
// varias; una hora no corta ningún ciclo real y el registro
// deja de crecer sin cota (bajas familia 8).
const plazoPendiente = time.Hour

// techoVistos acota los eventos que esperan tras un hueco:
// pasado, el hueco se da por permanente y la marca lo salta
// (el mismo margen que la poda de la outbox conserva).
const techoVistos = 1000

type costuraIgor struct {
	base      string
	clave     string
	responder func(texto string) error

	muConn sync.Mutex
	conn   net.Conn
	muerta chan struct{} // se cierra cuando la conexión viva cae

	mu         sync.Mutex
	pendientes map[string]bool // peticiones en vuelo, por su ID
	secuencia  uint64
	marca      int64 // marca de agua de la outbox: confirmada hasta aquí, sin huecos
	vistos     map[int64]bool
	rutaMarca  string
	// reposicionPendiente: la conexión viva aún no trajo su
	// primer evento; si ese llega tras un hueco, el hueco ya
	// no está en la outbox y saltoHasta lo marca para que
	// registrarEvento lo salte solo si ese evento se entrega.
	reposicionPendiente bool
	saltoHasta          int64

	esperaBase time.Duration
	esperaMax  time.Duration
}

// nuevaCostura compone la costura, sin conectar: la
// supervisora cose la primera vez y cose de nuevo tras
// cada corte.
func nuevaCostura(base, clave, rutaMarca string, responder func(texto string) error) *costuraIgor {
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
	direccion, err := utilidades.UnirURLBase(c.base, "/eventos")
	if err != nil {
		return fmt.Errorf("dirección de Igor ilegible: %w", err)
	}
	u, err := url.Parse(direccion)
	if err != nil {
		return fmt.Errorf("dirección de Igor ilegible: %w", err)
	}
	c.mu.Lock()
	marca := c.marca
	c.mu.Unlock()
	// La reposición se pide siempre, también desde cero:
	// sin desde, el primer evento en vivo caía tras un hueco
	// y la marca no avanzaba jamás (bajas familia 8).
	u.RawQuery = fmt.Sprintf("desde=%d", marca)
	conn, err := marcarWS(u)
	if err != nil {
		return fmt.Errorf("conectando con Igor: %w", err)
	}
	lector := bufio.NewReader(conn)
	_ = conn.SetDeadline(time.Now().Add(plazoApreton))
	if err := apretónDeManosIgor(conn, lector, u, c.clave); err != nil {
		conn.Close()
		return err
	}
	_ = conn.SetDeadline(time.Time{})
	c.mu.Lock()
	c.reposicionPendiente = true
	c.saltoHasta = 0
	c.mu.Unlock()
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
			fmt.Println("puente: no pude coser con Igor:", utilidades.SanearUnaLinea(err.Error()), "— reintento en", espera)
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
	_ = c.conn.SetWriteDeadline(time.Now().Add(plazoEscribir))
	_, err := c.conn.Write(marco)
	return err == nil
}

// escribirEn es el único escritor de una conexión concreta:
// pulso y pongs pasan por la misma llave que los mensajes.
func (c *costuraIgor) escribirEn(conn net.Conn, marco []byte) error {
	c.muConn.Lock()
	defer c.muConn.Unlock()
	if c.conn != conn {
		return fmt.Errorf("costura ya reemplazada")
	}
	_ = conn.SetWriteDeadline(time.Now().Add(plazoEscribir))
	_, err := conn.Write(marco)
	return err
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
// Sin ruta no hay nada que guardar y no es fallo; con ruta, el
// error vuelve a quien llama (bajas familia 5).
func (c *costuraIgor) guardarMarca(marca int64) error {
	if c.rutaMarca == "" {
		return nil
	}
	return utilidades.EscribirAtomico(c.rutaMarca, []byte(fmt.Sprintf("%d\n", marca)), 0o640)
}

// apretónDeManosIgor es el apretón de senales.go con la cabecera de
// la llave de Igor añadida.
func apretónDeManosIgor(conn net.Conn, lector *bufio.Reader, u *url.URL, clave string) error {
	// La llave viaja cruda en la cabecera: un CRLF dentro
	// inyectaría una segunda cabecera. Se valida antes de
	// que salga un byte.
	if err := utilidades.ValidarValorCabecera(clave); err != nil {
		return fmt.Errorf("llave de Igor no apta para cabecera: %w", err)
	}
	var semilla [16]byte
	if _, err := rand.Read(semilla[:]); err != nil {
		return err
	}
	claveWS := base64.StdEncoding.EncodeToString(semilla[:])
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\nX-Igor-Key: %s\r\n\r\n", u.RequestURI(), u.Host, claveWS, clave)
	return verificarRespuestaApreton(lector, claveWS, " de Igor")
}

// preguntar le pasa una petición a Igor por el WebSocket, con
// su ID propio: el acuse y la respuesta lo traerán de vuelta y
// la costura los casa por él, no por orden de llegada.
func (c *costuraIgor) preguntar(texto string) {
	c.caducarPendientes()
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
		if err := c.responder("Igor no está al otro lado de la costura ahora mismo."); err != nil {
			fmt.Println("puente: no pude avisar en el chat:", utilidades.SanearUnaLinea(err.Error()))
		}
	}
}

// caducarPendientes saca del registro las peticiones en
// vuelo que pasaron su plazo: su acuse tardío ya no se
// cuela en el chat. El nacimiento viaja en el propio ID
// (p-<unixnano>-<secuencia>); un ID sin esa forma no caduca.
func (c *costuraIgor) caducarPendientes() {
	c.mu.Lock()
	defer c.mu.Unlock()
	ahora := time.Now()
	for id := range c.pendientes {
		resto, ok := strings.CutPrefix(id, "p-")
		if !ok {
			continue
		}
		corte := strings.IndexByte(resto, '-')
		if corte < 0 {
			continue
		}
		nano, err := strconv.ParseInt(resto[:corte], 10, 64)
		if err != nil {
			continue
		}
		if ahora.Sub(time.Unix(0, nano)) > plazoPendiente {
			delete(c.pendientes, id)
		}
	}
}

// prepararSalto mira el primer evento de la conexión viva:
// la reposición llega en orden antes que lo vivo, así que
// si ese evento cae tras un hueco, lo del hueco ya no está
// en la outbox (podado o nunca existió). El salto solo se
// aplica si ese mismo evento se entrega y se registra.
func (c *costuraIgor) prepararSalto(id int64) {
	if id <= 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.reposicionPendiente {
		return
	}
	c.reposicionPendiente = false
	if id > c.marca+1 {
		c.saltoHasta = id - 1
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
		c.saltoHasta = 0
		c.mu.Unlock()
		return
	}
	aviso := ""
	if c.saltoHasta > c.marca && id == c.saltoHasta+1 {
		// El hueco de la reposición ya no existe en la
		// outbox: la marca lo salta o no avanza jamás.
		aviso = fmt.Sprintf("puente: salto el hueco de la outbox hasta %d, ya no está para reponer", c.saltoHasta)
		c.marca = c.saltoHasta
	}
	c.saltoHasta = 0
	if id == c.marca+1 {
		c.marca = id
		for c.vistos[c.marca+1] {
			delete(c.vistos, c.marca+1)
			c.marca++
		}
	} else {
		c.vistos[id] = true
		if len(c.vistos) <= techoVistos {
			c.mu.Unlock()
			return
		}
		// Hueco permanente en plena conexión (la entrega de
		// lo que falta falló y no vuelve hasta reconectar):
		// pasado el techo de vistos, la marca salta al menor
		// visto y confirma lo contiguo, en vez de crecer sin
		// cota sin confirmar nada.
		menor := id
		for visto := range c.vistos {
			if visto < menor {
				menor = visto
			}
		}
		aviso = fmt.Sprintf("puente: %d eventos tras un hueco, salto la marca hasta %d", len(c.vistos), menor-1)
		c.marca = menor - 1
		for c.vistos[c.marca+1] {
			delete(c.vistos, c.marca+1)
			c.marca++
		}
	}
	marca := c.marca
	c.mu.Unlock()
	if aviso != "" {
		fmt.Println(aviso)
	}
	if err := c.guardarMarca(marca); err != nil {
		// Sin marca en disco no se confirma a Igor (bajas
		// familia 5): confirmar declararía guardado lo que un
		// reinicio perdería. La marca en memoria ya avanzó
		// (no se repite en esta vida) y al reconectar la
		// reposición traerá lo no confirmado.
		fmt.Println("puente: no pude guardar la marca de agua", marca, "— no confirmo a Igor:", utilidades.SanearUnaLinea(err.Error()))
		return
	}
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
			if err := c.escribirEn(conn, marcoCliente(1, []byte(`{"texto":""}`))); err != nil {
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
		_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaIgor))
		carga, err := leerMensajeRenovando(lector, func(marco []byte) error {
			return c.escribirEn(conn, marco)
		}, func() {
			_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaIgor))
		})
		if err != nil {
			fmt.Println("puente: la costura con Igor se cerró:", utilidades.SanearUnaLinea(err.Error()))
			return
		}
		c.procesar(carga)
	}
}

// yaVisto dice si un evento de la outbox ya se entregó: su id
// quedó bajo la marca contigua o espera en vistos tras un
// hueco. Lo ya visto no se dice otra vez (alta 23).
func (c *costuraIgor) yaVisto(id int64) bool {
	if id <= 0 {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return id <= c.marca || c.vistos[id]
}

// entregar pasa un texto al chat y dice si llegó. Sin texto no
// hay nada que entregar y cuenta como entregado: el evento se
// puede confirmar para que la marca avance.
func (c *costuraIgor) entregar(texto string) bool {
	if texto == "" {
		return true
	}
	if err := c.responder(texto); err != nil {
		fmt.Println("puente: no pude entregar en el chat:", utilidades.SanearUnaLinea(err.Error()))
		return false
	}
	return true
}

// repuestoQueCalla decide si un evento no-acuse repuesto se
// registra en silencio: solo la alerta informativa vieja.
// Preguntas, trabajos, errores, nivel de actuar, el parte
// de correo de las 8:30 y lo de las últimas dos horas se
// dicen igual que en vivo: reponer no debe perder lo que
// todavía llama, solo dejar de inundar con rutina vieja.
func repuestoQueCalla(m mensajeIgor, ahora time.Time) bool {
	if !m.Repuesto || m.Tipo != "alerta" || m.Nivel > 0 {
		return false
	}
	if m.Titulo == "Parte de correo de las 8:30" {
		return false
	}
	return m.Cuando.IsZero() || ahora.Sub(m.Cuando) > 2*time.Hour
}

// procesar lleva un mensaje de Igor al chat, según su clase: el
// acuse de una petición en vuelo, un evento de Igor llamando, o la
// respuesta que cierra el ciclo. La confirmación de outbox va
// DESPUÉS de entregar (alta 23): confirmar antes perdía el
// evento si el chat fallaba, y sin mirar lo ya visto la
// reposición lo decía dos veces.
func (c *costuraIgor) procesar(carga []byte) {
	c.caducarPendientes()
	var m mensajeIgor
	if err := json.Unmarshal(carga, &m); err != nil {
		return
	}
	switch {
	case m.Tipo == "acuse":
		id := m.idEvento()
		c.prepararSalto(id)
		if c.yaVisto(id) {
			return
		}
		// El acuse solo se dice en vivo y con peticion_id
		// exacto de una petición en vuelo. Sin ID no vale que
		// haya alguna: así se colaron miles de acuses viejos
		// al reconectar (2026-12-16). El repuesto nunca se
		// dice; solo registra y avanza la marca.
		c.mu.Lock()
		vuela := !m.Repuesto && m.PeticionID != "" && c.pendientes[m.PeticionID]
		c.mu.Unlock()
		if vuela && !c.entregar(m.Titulo) {
			return // sin entregar no se confirma
		}
		c.registrarEvento(id)
	case m.Tipo != "":
		id := m.idEvento()
		c.prepararSalto(id)
		if c.yaVisto(id) {
			return
		}
		if repuestoQueCalla(m, time.Now()) {
			// Alerta informativa vieja repuesta: se registra
			// y la marca avanza, sin inundar el chat con la
			// rutina de días atrás. Lo reciente, lo que pide
			// actuar y el parte de las 8:30 sí se dicen.
			c.registrarEvento(id)
			return
		}
		texto := m.Titulo
		if m.Detalle != "" && m.Detalle != m.Titulo {
			texto += " — " + m.Detalle
		}
		if !c.entregar(texto) {
			return // sin entregar no se confirma
		}
		c.registrarEvento(id)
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
		c.entregar(texto)
	}
}
