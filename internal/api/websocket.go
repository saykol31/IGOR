// La conexión abierta para respuestas y avisos en tiempo real.
package api

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"igor/internal/communication"
)

// WebSocket (RFC 6455) para el flujo 2: Igor empuja sus
// eventos al cliente conectado y acepta peticiones por el
// mismo cauce. El protocolo va completo (T-03): los mensajes
// fragmentados se reensamblan, el ping se contesta con pong,
// el cierre se contesta con cierre, un ping de mantenimiento
// sale cada minuto y hay un plazo de lectura: una conexión
// sin ni una trama en tres minutos se da por muerta. La
// letra del RFC se exige también al cliente (I): trama sin
// máscara, trama de control fragmentada o larga, bits
// reservados o código desconocido cierran la conexión con
// el código 1002; el apretón de manos valida método,
// cabeceras, versión y llave; y toda escritura lleva su
// propio plazo, para que una conexión larga no se cuelgue
// en una escritura que nadie lee.
const guiaWS = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const plazoLecturaWS = 3 * time.Minute

const plazoEscrituraWS = 30 * time.Second

// errProtocoloWS marca las violaciones del RFC 6455 por
// parte del cliente: la conexión se cierra con el código
// 1002, no se corta sin más (I).
var errProtocoloWS = errors.New("protocolo websocket violado")

// manejarEventos acepta la conexión abierta.
func (s *Servidor) manejarEventos(w http.ResponseWriter, r *http.Request) {
	// El apretón de manos se valida entero (I): método,
	// cabeceras de ascenso, versión 13 y una llave que sea
	// de verdad la base64 de 16 bytes que el RFC manda.
	if r.Method != http.MethodGet ||
		!strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		!strings.Contains(strings.ToLower(r.Header.Get("Connection")), "upgrade") ||
		r.Header.Get("Sec-WebSocket-Version") != "13" {
		escribirError(w, http.StatusBadRequest, "esta ruta exige WebSocket (RFC 6455)")
		return
	}
	clave := r.Header.Get("Sec-WebSocket-Key")
	if cruda, err := base64.StdEncoding.DecodeString(clave); err != nil || len(cruda) != 16 {
		escribirError(w, http.StatusBadRequest, "falta una Sec-WebSocket-Key válida")
		return
	}
	secuestrador, ok := w.(http.Hijacker)
	if !ok {
		escribirError(w, http.StatusInternalServerError, "el servidor no puede abrir la conexión")
		return
	}
	conn, bufrw, err := secuestrador.Hijack()
	if err != nil {
		return
	}
	suma := sha1.Sum([]byte(clave + guiaWS))
	aceptacion := base64.StdEncoding.EncodeToString(suma[:])
	fmt.Fprintf(bufrw, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", aceptacion)
	if err := bufrw.Flush(); err != nil {
		conn.Close()
		return
	}
	s.servirEventos(r, conn, bufrw.Reader)
}

// servirEventos empuja los eventos del difusor y atiende las
// peticiones que lleguen por la misma conexión.
func (s *Servidor) servirEventos(r *http.Request, conn net.Conn, lector *bufio.Reader) {
	defer conn.Close()
	canal := s.difusor.Suscribir()
	defer s.difusor.Desuscribir(canal)

	// Escritor único: todo lo que sale — eventos, respuestas,
	// pongs, cierres y el ping de mantenimiento — pasa por
	// este canal para no pisarse las tramas.
	salida := make(chan tramaWS, 32)
	done := make(chan struct{})
	defer close(done)
	salidaMuerta := make(chan struct{})
	go func() {
		defer close(salidaMuerta)
		pulso := time.NewTicker(time.Minute)
		defer pulso.Stop()
		for {
			select {
			case t := <-salida:
				if err := escribirTramaOp(conn, t.op, t.datos); err != nil {
					return
				}
				if t.op == 0x8 {
					// Tras un cierre, la conexión se
					// acaba (I): no queda nada que empujar.
					return
				}
			case <-pulso.C:
				if err := escribirTramaOp(conn, 0x9, nil); err != nil {
					return
				}
			case <-done:
				return
			}
		}
	}()

	// Reposición desde la outbox: el cliente declara su marca
	// (?desde=N) y recibe primero lo no confirmado, en orden,
	// antes de que el bombeo en vivo arranque — lo viejo nunca
	// queda detrás de lo nuevo.
	if desde, err := strconv.ParseInt(r.URL.Query().Get("desde"), 10, 64); err == nil && desde >= 0 {
		if pendientes, err := s.difusor.Pendientes(desde); err == nil {
			for _, ev := range pendientes {
				b, _ := json.Marshal(ev)
				select {
				case salida <- tramaWS{op: 0x1, datos: b}:
				case <-done:
					return
				case <-salidaMuerta:
					return
				}
			}
		}
	}
	go func() {
		for ev := range canal {
			b, _ := json.Marshal(ev)
			select {
			case salida <- tramaWS{op: 0x1, datos: b}:
			case <-done:
				return
			}
		}
	}()

	// Las respuestas de control (pong, cierre) salen por el
	// mismo escritor único que todo lo demás.
	responder := func(op byte, datos []byte) {
		select {
		case salida <- tramaWS{op: op, datos: datos}:
		case <-done:
		}
	}

	// Lectura: peticiones del cliente en mensajes de texto.
	// Cada mensaje renueva el plazo de lectura.
	for {
		_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaWS))
		texto, err := leerMensaje(lector, responder)
		if err != nil {
			if errors.Is(err, errProtocoloWS) {
				// El cliente rompió el protocolo (I): la
				// conexión se cierra con su código, 1002,
				// y se espera a que el escritor lo empuje
				// antes de soltar la conexión.
				responder(0x8, []byte{0x03, 0xEA})
				select {
				case <-salidaMuerta:
				case <-time.After(time.Second):
				}
			}
			return
		}
		var entrada struct {
			ID             string `json:"id"`
			Texto          string `json:"texto"`
			ConfirmarHasta *int64 `json:"confirmar_hasta"`
		}
		if err := json.Unmarshal(texto, &entrada); err != nil {
			continue
		}
		// Confirmación de entrega de la outbox: no es una
		// petición; anota la marca del cliente y sigue.
		if entrada.ConfirmarHasta != nil {
			_ = s.difusor.Confirmar(*entrada.ConfirmarHasta)
			continue
		}
		if entrada.Texto == "" {
			continue
		}
		resp := s.enrutador.Atender(r.Context(), communication.PeticionEntrante{
			ID: entrada.ID, Quien: identidadDe(r), Canal: "telefono", Texto: entrada.Texto,
		})
		b, _ := json.Marshal(resp)
		select {
		case salida <- tramaWS{op: 0x1, datos: b}:
		case <-done:
			return
		}
	}
}

// tramaWS es una trama lista para salir: su código de
// operación (texto, ping, pong, cierre) y su cuerpo.
type tramaWS struct {
	op    byte
	datos []byte
}

// escribirTramaOp escribe una trama sin enmascarar (servidor)
// con el código de operación dado.
func escribirTramaOp(conn net.Conn, op byte, datos []byte) error {
	// Toda escritura lleva su plazo (I): una conexión que
	// puede vivir horas no se cuelga en un cliente que
	// dejó de leer.
	_ = conn.SetWriteDeadline(time.Now().Add(plazoEscrituraWS))
	primero := 0x80 | op
	var cabecera []byte
	switch {
	case len(datos) < 126:
		cabecera = []byte{primero, byte(len(datos))}
	case len(datos) < 65536:
		cabecera = []byte{primero, 126, byte(len(datos) >> 8), byte(len(datos))}
	default:
		cabecera = make([]byte, 10)
		cabecera[0] = primero
		cabecera[1] = 127
		binary.BigEndian.PutUint64(cabecera[2:], uint64(len(datos)))
	}
	if _, err := conn.Write(cabecera); err != nil {
		return err
	}
	_, err := conn.Write(datos)
	return err
}

// leerUnaTrama lee UNA trama física del cliente (siempre
// enmascarada): devuelve si es la última de su mensaje, su
// código de operación y su cuerpo ya desenmascarado.
func leerUnaTrama(lector *bufio.Reader) (bool, byte, []byte, error) {
	cab, err := lector.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	fin := cab&0x80 != 0
	if cab&0x70 != 0 {
		// Sin extensiones negociadas, los bits reservados
		// deben venir a cero (I).
		return false, 0, nil, fmt.Errorf("%w: bits reservados sin extensión negociada", errProtocoloWS)
	}
	op := cab & 0x0f
	b2, err := lector.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	enmascarada := b2&0x80 != 0
	if !enmascarada {
		// RFC 6455 §5.3: toda trama de cliente viene
		// enmascarada; la que no, cierra la conexión (I).
		return false, 0, nil, fmt.Errorf("%w: trama de cliente sin máscara", errProtocoloWS)
	}
	longitud := uint64(b2 & 0x7f)
	switch longitud {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(lector, ext[:]); err != nil {
			return false, 0, nil, err
		}
		longitud = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(lector, ext[:]); err != nil {
			return false, 0, nil, err
		}
		longitud = binary.BigEndian.Uint64(ext[:])
	}
	var mascara [4]byte
	if enmascarada {
		if _, err := io.ReadFull(lector, mascara[:]); err != nil {
			return false, 0, nil, err
		}
	}
	if longitud > 1<<20 {
		return false, 0, nil, fmt.Errorf("trama demasiado grande")
	}
	datos := make([]byte, longitud)
	if _, err := io.ReadFull(lector, datos); err != nil {
		return false, 0, nil, err
	}
	if enmascarada {
		for i := range datos {
			datos[i] ^= mascara[i%4]
		}
	}
	return fin, op, datos, nil
}

// leerMensaje lee un mensaje completo del cliente (T-03): las
// tramas fragmentadas se reensamblan, el ping se contesta con
// pong por el respondedor y el cierre se contesta con cierre
// y termina la lectura. Un mensaje entero no pasa de 1 MiB.
func leerMensaje(lector *bufio.Reader, responder func(op byte, datos []byte)) ([]byte, error) {
	var mensaje []byte
	enCurso := false
	for {
		fin, op, datos, err := leerUnaTrama(lector)
		if err != nil {
			return nil, err
		}
		if op >= 0x8 && (!fin || len(datos) > 125) {
			// Las tramas de control no se fragmentan y su
			// cuerpo no pasa de 125 bytes (I).
			return nil, fmt.Errorf("%w: trama de control ilegal (fin=%v, %d bytes)", errProtocoloWS, fin, len(datos))
		}
		switch op {
		case 0x8: // cierre: se contesta con cierre y se acaba
			if responder != nil {
				responder(0x8, datos)
			}
			return nil, io.EOF
		case 0x9: // ping: pong con el mismo cuerpo (RFC 6455)
			if responder != nil {
				responder(0xA, datos)
			}
		case 0xA: // pong: señal de vida; nada que hacer
		case 0x1, 0x2: // texto / binario
			if enCurso {
				return nil, fmt.Errorf("trama de datos dentro de un mensaje fragmentado")
			}
			if fin {
				return datos, nil
			}
			enCurso = true
			mensaje = append(mensaje[:0], datos...)
		case 0x0: // continuación
			if !enCurso {
				return nil, fmt.Errorf("continuación sin mensaje en curso")
			}
			mensaje = append(mensaje, datos...)
			if len(mensaje) > 1<<20 {
				return nil, fmt.Errorf("mensaje demasiado grande")
			}
			if fin {
				return mensaje, nil
			}
		default:
			// Un código desconocido no se ignora: el RFC
			// manda fallar la conexión (I).
			return nil, fmt.Errorf("%w: código de operación desconocido %d", errProtocoloWS, op)
		}
	}
}
