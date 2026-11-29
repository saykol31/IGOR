// La conexión abierta para respuestas y avisos en tiempo real.
package api

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"

	"igor/internal/communication"
)

// WebSocket mínimo (RFC 6455) para el flujo 2: Igor empuja sus
// eventos al cliente conectado y acepta peticiones por el mismo
// cauce. Solo tramas de texto, sin fragmentación: lo que Igor
// dice cabe en una trama, y lo que no cabe no es un evento.
const guiaWS = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// manejarEventos acepta la conexión abierta.
func (s *Servidor) manejarEventos(w http.ResponseWriter, r *http.Request) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		escribirError(w, http.StatusBadRequest, "esta ruta exige WebSocket")
		return
	}
	clave := r.Header.Get("Sec-WebSocket-Key")
	if clave == "" {
		escribirError(w, http.StatusBadRequest, "falta Sec-WebSocket-Key")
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

	// Escritor único: los eventos salen por una goroutine y las
	// respuestas de petición por otra vía — ambas pasan por este
	// canal de salida para no pisarse las tramas.
	salida := make(chan []byte, 32)
	done := make(chan struct{})
	defer close(done)
	go func() {
		for {
			select {
			case b := <-salida:
				if err := escribirTrama(conn, b); err != nil {
					return
				}
			case <-done:
				return
			}
		}
	}()
	go func() {
		for ev := range canal {
			b, _ := json.Marshal(ev)
			select {
			case salida <- b:
			case <-done:
				return
			}
		}
	}()

	// Lectura: peticiones del cliente en tramas de texto.
	for {
		texto, err := leerTrama(lector)
		if err != nil {
			return
		}
		var entrada struct {
			Texto    string `json:"texto"`
			Aprobada bool   `json:"aprobada"`
		}
		if err := json.Unmarshal(texto, &entrada); err != nil || entrada.Texto == "" {
			continue
		}
		resp := s.enrutador.Atender(r.Context(), communication.PeticionEntrante{
			Quien: quienDe(r), Canal: "telefono", Texto: entrada.Texto, Aprobada: entrada.Aprobada,
		})
		b, _ := json.Marshal(resp)
		select {
		case salida <- b:
		case <-done:
			return
		}
	}
}

// escribirTrama escribe una trama de texto sin enmascarar (servidor).
func escribirTrama(conn net.Conn, datos []byte) error {
	var cabecera []byte
	switch {
	case len(datos) < 126:
		cabecera = []byte{0x81, byte(len(datos))}
	case len(datos) < 65536:
		cabecera = []byte{0x81, 126, byte(len(datos) >> 8), byte(len(datos))}
	default:
		cabecera = make([]byte, 10)
		cabecera[0] = 0x81
		cabecera[1] = 127
		binary.BigEndian.PutUint64(cabecera[2:], uint64(len(datos)))
	}
	if _, err := conn.Write(cabecera); err != nil {
		return err
	}
	_, err := conn.Write(datos)
	return err
}

// leerTrama lee una trama del cliente (siempre enmascarada) y
// devuelve su texto. Las tramas de control se atienden en sitio.
func leerTrama(lector *bufio.Reader) ([]byte, error) {
	for {
		cab, err := lector.ReadByte()
		if err != nil {
			return nil, err
		}
		op := cab & 0x0f
		b2, err := lector.ReadByte()
		if err != nil {
			return nil, err
		}
		enmascarada := b2&0x80 != 0
		longitud := uint64(b2 & 0x7f)
		switch longitud {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(lector, ext[:]); err != nil {
				return nil, err
			}
			longitud = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(lector, ext[:]); err != nil {
				return nil, err
			}
			longitud = binary.BigEndian.Uint64(ext[:])
		}
		var mascara [4]byte
		if enmascarada {
			if _, err := io.ReadFull(lector, mascara[:]); err != nil {
				return nil, err
			}
		}
		if longitud > 1<<20 {
			return nil, fmt.Errorf("trama demasiado grande")
		}
		datos := make([]byte, longitud)
		if _, err := io.ReadFull(lector, datos); err != nil {
			return nil, err
		}
		if enmascarada {
			for i := range datos {
				datos[i] ^= mascara[i%4]
			}
		}
		switch op {
		case 0x8: // cierre
			return nil, io.EOF
		case 0x9, 0xA: // ping / pong: se ignoran en esta capa mínima
			continue
		case 0x1, 0x2: // texto / binario
			return datos, nil
		default:
			continue
		}
	}
}
