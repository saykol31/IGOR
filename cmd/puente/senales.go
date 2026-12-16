// El canal de señales de status-backend: WebSocket de solo lectura.
//
// status-backend publica sus eventos (node.login, messages.new, ...) en
// ws://<dirección>/signals. El puente solo escucha: nunca envía mensajes
// por este canal, así que basta un lector de marcos mínimo con la
// biblioteca estándar — sin dependencias nuevas para el repo.
//
// Dos notas del propio status-backend: no responde a pings del cliente
// (este cliente no los envía) y el resultado del login llega SOLO por
// aquí, asíncrono.
package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"time"
)

// topeMarco acota un mensaje de señales: el node.login con sus settings
// es lo más grande que cruza, y queda muy por debajo de este techo.
const topeMarco = 32 << 20

// Plazos de los WebSockets del puente (medias repasada
// 2026-12-15): marcar y apretón vencen; la escritura
// también. La lectura de señales NO lleva plazo: el
// servidor no responde pings y el silencio puede ser
// legítimo.
var (
	plazoMarcar   = 10 * time.Second
	plazoApreton  = 15 * time.Second
	plazoEscribir = 15 * time.Second
	// plazoLecturaIgor: Igor pinga cada minuto; tres
	// minutos sin ningún marco es conexión muerta.
	plazoLecturaIgor = 3 * time.Minute
)

// marcarWS abre el socket según el esquema: ws/http en
// claro, wss/https con TLS de verdad — antes un https
// marcaba en plano y la llave de Igor viajaba en claro —
// y cualquier otro esquema se rechaza.
func marcarWS(u *url.URL) (net.Conn, error) {
	host := u.Host
	switch u.Scheme {
	case "ws", "http":
		if u.Port() == "" {
			host = net.JoinHostPort(u.Hostname(), "80")
		}
		return net.DialTimeout("tcp", host, plazoMarcar)
	case "wss", "https":
		if u.Port() == "" {
			host = net.JoinHostPort(u.Hostname(), "443")
		}
		d := &tls.Dialer{
			NetDialer: &net.Dialer{Timeout: plazoMarcar},
			Config:    &tls.Config{ServerName: u.Hostname(), MinVersion: tls.VersionTLS12},
		}
		return d.Dial("tcp", host)
	default:
		return nil, fmt.Errorf("esquema %q no es de WebSocket", u.Scheme)
	}
}

type conexionSenales struct {
	conn     net.Conn
	mensajes chan []byte
}

func conectarSenales(direccion string) (*conexionSenales, error) {
	u, err := url.Parse(direccion)
	if err != nil {
		return nil, fmt.Errorf("dirección de señales ilegible: %w", err)
	}
	conn, err := marcarWS(u)
	if err != nil {
		return nil, fmt.Errorf("conectando las señales: %w", err)
	}
	lector := bufio.NewReader(conn)
	_ = conn.SetDeadline(time.Now().Add(plazoApreton))
	if err := apretónDeManos(conn, lector, u); err != nil {
		conn.Close()
		return nil, err
	}
	_ = conn.SetDeadline(time.Time{})
	c := &conexionSenales{conn: conn, mensajes: make(chan []byte, 16)}
	go func() {
		defer close(c.mensajes)
		for {
			carga, err := leerMensaje(lector, func(marco []byte) error {
				_ = conn.SetWriteDeadline(time.Now().Add(plazoEscribir))
				_, err := conn.Write(marco)
				return err
			})
			if err != nil {
				return
			}
			c.mensajes <- carga
		}
	}()
	return c, nil
}

func (c *conexionSenales) Close() error { return c.conn.Close() }

// apretónDeManos hace la apertura HTTP del WebSocket y verifica el 101
// y el Sec-WebSocket-Accept del servidor.
func apretónDeManos(conn net.Conn, lector *bufio.Reader, u *url.URL) error {
	var semilla [16]byte
	if _, err := rand.Read(semilla[:]); err != nil {
		return err
	}
	clave := base64.StdEncoding.EncodeToString(semilla[:])
	ruta := u.RequestURI()
	fmt.Fprintf(conn, "GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n", ruta, u.Host, clave)
	return verificarRespuestaApreton(lector, clave, "")
}

// techoCabecerasApreton acota la respuesta HTTP del apretón
// (línea de estado más cabeceras): un servidor desbocado o
// suplantado no mete memoria sin cota antes del primer marco
// (bajas familia 9).
const techoCabecerasApreton = 64 << 10

// leerLineaConTecho lee una línea sin pasar el techo: ReadSlice
// entrega trozos y el corte llega antes de acumular de más.
func leerLineaConTecho(lector *bufio.Reader, techo int) (string, error) {
	var linea []byte
	for {
		trozo, err := lector.ReadSlice('\n')
		linea = append(linea, trozo...)
		if len(linea) > techo {
			return "", fmt.Errorf("línea de cabecera pasa el techo de %d bytes", techo)
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			return "", err
		}
		return string(linea), nil
	}
}

// verificarRespuestaApreton exige la apertura exacta: línea de
// estado HTTP/1.1 101 al inicio (un «101» suelto en el texto de
// un 200 no abre nada), Sec-WebSocket-Accept presente y exacto
// contra la clave enviada (ausente no pasa) y cabeceras bajo
// techo. quien nombra el canal en los errores ("" o " de Igor").
func verificarRespuestaApreton(lector *bufio.Reader, claveWS, quien string) error {
	estado, err := leerLineaConTecho(lector, techoCabecerasApreton)
	if err != nil {
		return fmt.Errorf("sin respuesta al abrir el WebSocket%s: %w", quien, err)
	}
	recortado := strings.TrimRight(estado, "\r\n")
	if recortado != "HTTP/1.1 101" && !strings.HasPrefix(recortado, "HTTP/1.1 101 ") {
		return fmt.Errorf("el WebSocket%s no se abrió: %s", quien, strings.TrimSpace(estado))
	}
	suma := sha1.Sum([]byte(claveWS + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	esperado := base64.StdEncoding.EncodeToString(suma[:])
	total := len(estado)
	visto := false
	for {
		linea, err := leerLineaConTecho(lector, techoCabecerasApreton)
		if err != nil {
			return err
		}
		total += len(linea)
		if total > techoCabecerasApreton {
			return fmt.Errorf("cabeceras del apretón%s pasan el techo de %d bytes", quien, techoCabecerasApreton)
		}
		if linea == "\r\n" || linea == "\n" {
			break
		}
		nombre, valor, ok := strings.Cut(linea, ":")
		if ok && strings.EqualFold(strings.TrimSpace(nombre), "Sec-WebSocket-Accept") {
			if strings.TrimSpace(valor) != esperado {
				return fmt.Errorf("Sec-WebSocket-Accept%s no coincide", quien)
			}
			visto = true
		}
	}
	if !visto {
		return fmt.Errorf("sin Sec-WebSocket-Accept%s en el apretón", quien)
	}
	return nil
}

// leerMarco lee un marco WebSocket: (fin, opcode, carga).
// Opcodes: 0 continuación, 1 texto, 2 binario, 8 cierre, 9 ping, 10 pong.
func leerMarco(r *bufio.Reader) (bool, byte, []byte, error) {
	cab, err := r.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	fin := cab&0x80 != 0
	if cab&0x70 != 0 {
		// Sin extensiones negociadas, los bits reservados
		// deben venir a cero, igual que en la api.
		return false, 0, nil, fmt.Errorf("bits reservados sin extensión negociada")
	}
	op := cab & 0x0F

	b, err := r.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	if b&0x80 != 0 {
		// RFC 6455 §5.1: el servidor nunca enmascara. Este
		// lector es cliente; un marco enmascarado es violación
		// de protocolo (en la api, que lee clientes, es al revés).
		return false, 0, nil, fmt.Errorf("marco de servidor enmascarado")
	}
	largo := uint64(b & 0x7F)
	switch largo {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return false, 0, nil, err
		}
		largo = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(r, ext[:]); err != nil {
			return false, 0, nil, err
		}
		largo = binary.BigEndian.Uint64(ext[:])
	}
	if largo > topeMarco {
		return false, 0, nil, fmt.Errorf("marco de señales demasiado grande: %d bytes", largo)
	}
	carga := make([]byte, largo)
	if _, err := io.ReadFull(r, carga); err != nil {
		return false, 0, nil, err
	}
	return fin, op, carga, nil
}

// leerMensaje junta los marcos de un mensaje (texto o binario, entero o
// fragmentado) y lo devuelve. Los ping se contestan con pong a través de
// escribir; un marco de cierre termina con error de fin.
func leerMensaje(r *bufio.Reader, escribir func([]byte) error) ([]byte, error) {
	return leerMensajeRenovando(r, escribir, nil)
}

// leerMensajeRenovando es leerMensaje llamando a renovar
// tras cada marco leído (ping incluido): la costura de
// Igor renueva así su plazo de lectura, porque el servidor
// pinga cada minuto y una conexión sana en reposo no debe
// morir por silencio de datos (medias repasada).
func leerMensajeRenovando(r *bufio.Reader, escribir func([]byte) error, renovar func()) ([]byte, error) {
	var junto []byte
	for {
		fin, op, carga, err := leerMarco(r)
		if err == nil && renovar != nil {
			renovar()
		}
		if err != nil {
			return nil, err
		}
		switch op {
		case 8: // cierre
			return nil, io.EOF
		case 9: // ping -> pong
			if escribir != nil {
				if err := escribir(marcoCliente(10, carga)); err != nil {
					return nil, err
				}
			}
		case 10: // pong: se ignora
		default: // 0, 1, 2: datos
			junto = append(junto, carga...)
			if len(junto) > topeMarco {
				return nil, fmt.Errorf("mensaje de señales demasiado grande")
			}
			if fin {
				return junto, nil
			}
		}
	}
}

// marcoCliente arma un marco de control del cliente (pong), que por
// protocolo sale siempre enmascarado.
func marcoCliente(op byte, carga []byte) []byte {
	var mascara [4]byte
	_, _ = rand.Read(mascara[:])
	marco := []byte{0x80 | op}
	switch {
	case len(carga) < 126:
		marco = append(marco, 0x80|byte(len(carga)))
	case len(carga) <= 0xFFFF:
		marco = append(marco, 0x80|126, byte(len(carga)>>8), byte(len(carga)))
	default:
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(len(carga)))
		marco = append(marco, 0x80|127)
		marco = append(marco, ext[:]...)
	}
	marco = append(marco, mascara[:]...)
	for i, b := range carga {
		marco = append(marco, b^mascara[i%4])
	}
	return marco
}
