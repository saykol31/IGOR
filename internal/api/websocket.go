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
	"unicode/utf8"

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

// Los demás cierres con código del RFC (familia 5: antes
// estos errores cortaban la conexión sin trama de cierre, o
// ni se detectaban): mensaje demasiado grande 1009, texto
// que no es UTF-8 válido 1007 y binario donde solo se
// acepta texto 1003 — un binario no se lee como texto.
var (
	errDemasiadoGrandeWS = errors.New("mensaje websocket demasiado grande")
	errUTF8WS            = errors.New("texto websocket sin UTF-8 válido")
	errBinarioWS         = errors.New("mensaje binario no aceptado: solo texto")
)

// codigoCierreWS dice con qué código RFC se cierra la
// conexión ante un error de lectura, si es de los que
// merecen trama de cierre.
func codigoCierreWS(err error) (int, bool) {
	switch {
	case errors.Is(err, errProtocoloWS):
		return 1002, true
	case errors.Is(err, errBinarioWS):
		return 1003, true
	case errors.Is(err, errUTF8WS):
		return 1007, true
	case errors.Is(err, errDemasiadoGrandeWS):
		return 1009, true
	}
	return 0, false
}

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
		// Si el escritor muere, la conexión entera muere
		// con él (alta 26): cerrar el socket despierta la
		// lectura y nadie queda colgado hasta el plazo.
		defer func() {
			close(salidaMuerta)
			conn.Close()
		}()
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
	// queda detrás de lo nuevo. La suscripción ya está hecha,
	// así que un evento publicado entre suscribir y consultar
	// los pendientes viaja por los dos cauces: hastaRepuesto
	// marca lo ya entregado por la reposición y el bombeo en
	// vivo descarta esos ID (medias repasada), para que cada
	// evento salga una sola vez.
	// enviarError declara un fallo al cliente como evento de
	// error (familia 5: los silencios de la reposición, la
	// confirmación y el mensaje ilegible dejaban al cliente
	// creyendo que todo fue bien). Lleva tipo para no
	// disfrazarse de respuesta de una petición en vuelo.
	// Devuelve false si la conexión ya murió.
	enviarError := func(titulo string, err error) bool {
		b, merr := json.Marshal(communication.Evento{
			Tipo: "error", Titulo: titulo, Detalle: err.Error(), Cuando: time.Now(),
		})
		if merr != nil {
			b = []byte(`{"tipo":"error","titulo":"error sin serializar","detalle":""}`)
		}
		select {
		case salida <- tramaWS{op: 0x1, datos: b}:
			return true
		case <-done:
			return false
		case <-salidaMuerta:
			return false
		}
	}

	var hastaRepuesto int64
	if crudo, presente := r.URL.Query()["desde"]; presente && len(crudo) > 0 {
		desde, err := strconv.ParseInt(crudo[0], 10, 64)
		switch {
		case err != nil || desde < 0:
			if !enviarError("reposición no pedida: desde ilegible",
				fmt.Errorf("desde=%q no es una marca válida", crudo[0])) {
				return
			}
		default:
			// Drenar todos los lotes en esta conexión: cada
			// llamada repone hasta mil, pero la marca no debe
			// necesitar una reconexión por lote para avanzar
			// (inundación de acuses, 2026-12-16). Cada evento
			// repuesto viaja marcado como tal.
			for {
				pendientes, err := s.difusor.PendientesPara(identidadDe(r), desde)
				if err != nil {
					if !enviarError("la reposición de eventos falló", err) {
						return
					}
					break
				}
				for _, ev := range pendientes {
					ev.Repuesto = true
					if ev.ID > hastaRepuesto {
						hastaRepuesto = ev.ID
					}
					b, merr := json.Marshal(ev)
					if merr != nil {
						if !enviarError("un evento repuesto no se pudo serializar", merr) {
							return
						}
						continue
					}
					select {
					case salida <- tramaWS{op: 0x1, datos: b}:
					case <-done:
						return
					case <-salidaMuerta:
						return
					}
				}
				if len(pendientes) == 0 {
					break
				}
				ultimo := pendientes[len(pendientes)-1].ID
				if ultimo <= desde {
					break
				}
				desde = ultimo
			}
		}
	}
	go bombearEnVivo(canal, salida, done, salidaMuerta, hastaRepuesto)

	// Las respuestas de control (pong, cierre) salen por el
	// mismo escritor único que todo lo demás.
	responder := func(op byte, datos []byte) {
		select {
		case salida <- tramaWS{op: op, datos: datos}:
		case <-done:
		case <-salidaMuerta:
		}
	}

	// Lectura: peticiones del cliente en mensajes de texto.
	// Cada trama recibida renueva el plazo de lectura, pong
	// incluido: una conexión sana pero ociosa contesta pong
	// al ping del servidor y no debe morir a los tres minutos
	// por no mandar mensajes (bajas 2026-12-15, candidata a
	// media). Sin ni una trama en tres minutos, muerta.
	for {
		_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaWS))
		texto, err := leerMensajeConActividad(lector, responder, func() {
			_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaWS))
		})
		if err != nil {
			if codigo, ok := codigoCierreWS(err); ok {
				// El cliente rompió el protocolo o mandó
				// lo que no se acepta: la conexión se
				// cierra con su código RFC (1002, 1003,
				// 1007 o 1009) y se espera a que el
				// escritor lo empuje antes de soltarla.
				responder(0x8, []byte{byte(codigo >> 8), byte(codigo)})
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
			if !enviarError("mensaje ilegible", err) {
				return
			}
			continue
		}
		// Confirmación de entrega de la outbox: anota la
		// marca del cliente y, si el mismo mensaje trae
		// texto, el texto también se atiende (familia 5:
		// antes confirmar descartaba la petición). Un
		// fallo al confirmar se declara, no se traga.
		if entrada.ConfirmarHasta != nil {
			if err := s.difusor.ConfirmarPara(identidadDe(r), *entrada.ConfirmarHasta); err != nil {
				if !enviarError("la confirmación de entrega falló", err) {
					return
				}
			}
		}
		if entrada.Texto == "" {
			// Sin texto no hay petición: es el pulso del
			// puente renovando el plazo, y su silencio es
			// por diseño.
			continue
		}
		resp := s.enrutador.Atender(r.Context(), communication.PeticionEntrante{
			ID: entrada.ID, Quien: identidadDe(r), Canal: "telefono", Texto: entrada.Texto,
		})
		b, err := json.Marshal(resp)
		if err != nil {
			if !enviarError("la respuesta no se pudo serializar", err) {
				return
			}
			continue
		}
		select {
		case salida <- tramaWS{op: 0x1, datos: b}:
		case <-done:
			return
		case <-salidaMuerta:
			return
		}
	}
}

// bombearEnVivo empuja los eventos del canal suscrito al
// escritor único, descartando los que la reposición ya
// entregó (ID <= hastaRepuesto): nacieron entre la
// suscripción y la consulta de pendientes y llegaron por
// los dos cauces. Lo no persistido (ID 0) nunca estuvo en
// la reposición y siempre pasa.
func bombearEnVivo(canal <-chan communication.Evento, salida chan<- tramaWS, done, salidaMuerta <-chan struct{}, hastaRepuesto int64) {
	for ev := range canal {
		if ev.ID != 0 && ev.ID <= hastaRepuesto {
			continue
		}
		b, err := json.Marshal(ev)
		if err != nil {
			b = []byte(`{"tipo":"error","titulo":"un evento no se pudo serializar","detalle":""}`)
		}
		select {
		case salida <- tramaWS{op: 0x1, datos: b}:
		case <-done:
			return
		case <-salidaMuerta:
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
		if longitud < 126 {
			// La longitud va en su forma mínima (RFC
			// 6455 §5.2); la que no, es protocolo roto.
			return false, 0, nil, fmt.Errorf("%w: longitud no mínima", errProtocoloWS)
		}
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(lector, ext[:]); err != nil {
			return false, 0, nil, err
		}
		longitud = binary.BigEndian.Uint64(ext[:])
		if longitud < 65536 {
			return false, 0, nil, fmt.Errorf("%w: longitud no mínima", errProtocoloWS)
		}
	}
	var mascara [4]byte
	if enmascarada {
		if _, err := io.ReadFull(lector, mascara[:]); err != nil {
			return false, 0, nil, err
		}
	}
	if longitud > 1<<20 {
		return false, 0, nil, fmt.Errorf("%w: trama de %d bytes", errDemasiadoGrandeWS, longitud)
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

// leerMensaje lee un mensaje completo del cliente (T-03).
func leerMensaje(lector *bufio.Reader, responder func(op byte, datos []byte)) ([]byte, error) {
	return leerMensajeConActividad(lector, responder, nil)
}

// leerMensajeConActividad lee un mensaje completo del cliente:
// las tramas fragmentadas se reensamblan, el ping se contesta
// con pong por el respondedor y el cierre se contesta con
// cierre y termina la lectura. Un mensaje entero no pasa de
// 1 MiB. actividad, si viene, se llama tras cada trama física
// recibida —pong incluido— para renovar el plazo de lectura.
func leerMensajeConActividad(lector *bufio.Reader, responder func(op byte, datos []byte), actividad func()) ([]byte, error) {
	var mensaje []byte
	enCurso := false
	for {
		fin, op, datos, err := leerUnaTrama(lector)
		if err != nil {
			return nil, err
		}
		if actividad != nil {
			actividad()
		}
		if op >= 0x8 && (!fin || len(datos) > 125) {
			// Las tramas de control no se fragmentan y su
			// cuerpo no pasa de 125 bytes (I).
			return nil, fmt.Errorf("%w: trama de control ilegal (fin=%v, %d bytes)", errProtocoloWS, fin, len(datos))
		}
		switch op {
		case 0x8: // cierre: se contesta con cierre y se acaba
			if len(datos) == 1 || (len(datos) > 2 && !utf8.Valid(datos[2:])) {
				// Cuerpo de cierre ilegal: un byte suelto
				// o un motivo que no es UTF-8 (RFC 6455
				// §5.5.1).
				return nil, fmt.Errorf("%w: cuerpo de cierre ilegal", errProtocoloWS)
			}
			if responder != nil {
				responder(0x8, datos)
			}
			return nil, io.EOF
		case 0x9: // ping: pong con el mismo cuerpo (RFC 6455)
			if responder != nil {
				responder(0xA, datos)
			}
		case 0xA: // pong: señal de vida; nada que hacer
		case 0x2: // binario: aquí solo se acepta texto
			return nil, errBinarioWS
		case 0x1: // texto
			if enCurso {
				return nil, fmt.Errorf("%w: trama de datos dentro de un mensaje fragmentado", errProtocoloWS)
			}
			if fin {
				if !utf8.Valid(datos) {
					return nil, errUTF8WS
				}
				return datos, nil
			}
			enCurso = true
			mensaje = append(mensaje[:0], datos...)
		case 0x0: // continuación
			if !enCurso {
				return nil, fmt.Errorf("%w: continuación sin mensaje en curso", errProtocoloWS)
			}
			mensaje = append(mensaje, datos...)
			if len(mensaje) > 1<<20 {
				return nil, errDemasiadoGrandeWS
			}
			if fin {
				// El UTF-8 se valida sobre el mensaje
				// entero: un carácter puede venir
				// partido entre fragmentos.
				if !utf8.Valid(mensaje) {
					return nil, errUTF8WS
				}
				return mensaje, nil
			}
		default:
			// Un código desconocido no se ignora: el RFC
			// manda fallar la conexión (I).
			return nil, fmt.Errorf("%w: código de operación desconocido %d", errProtocoloWS, op)
		}
	}
}
