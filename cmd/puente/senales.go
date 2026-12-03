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
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
)

// topeMarco acota un mensaje de señales: el node.login con sus settings
// es lo más grande que cruza, y queda muy por debajo de este techo.
const topeMarco = 32 << 20

type conexionSenales struct {
	conn     net.Conn
	mensajes chan []byte
}

func conectarSenales(direccion string) (*conexionSenales, error) {
	u, err := url.Parse(direccion)
	if err != nil {
		return nil, fmt.Errorf("dirección de señales ilegible: %w", err)
	}
	conn, err := net.Dial("tcp", u.Host)
	if err != nil {
		return nil, fmt.Errorf("conectando las señales: %w", err)
	}
	lector := bufio.NewReader(conn)
	if err := apretónDeManos(conn, lector, u); err != nil {
		conn.Close()
		return nil, err
	}
	c := &conexionSenales{conn: conn, mensajes: make(chan []byte, 16)}
	go func() {
		defer close(c.mensajes)
		for {
			carga, err := leerMensaje(lector, func(marco []byte) error {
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

	estado, err := lector.ReadString('\n')
	if err != nil {
		return fmt.Errorf("sin respuesta al abrir el WebSocket: %w", err)
	}
	if !strings.Contains(estado, "101") {
		return fmt.Errorf("el WebSocket no se abrió: %s", strings.TrimSpace(estado))
	}
	suma := sha1.Sum([]byte(clave + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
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
			return fmt.Errorf("Sec-WebSocket-Accept no coincide")
		}
	}
}

// leerMarco lee un marco WebSocket: (fin, opcode, carga).
// Opcodes: 0 continuación, 1 texto, 2 binario, 8 cierre, 9 ping, 10 pong.
func leerMarco(r *bufio.Reader) (bool, byte, []byte, error) {
	cab, err := r.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	fin := cab&0x80 != 0
	op := cab & 0x0F

	b, err := r.ReadByte()
	if err != nil {
		return false, 0, nil, err
	}
	enmascarado := b&0x80 != 0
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
	var mascara [4]byte
	if enmascarado {
		if _, err := io.ReadFull(r, mascara[:]); err != nil {
			return false, 0, nil, err
		}
	}
	carga := make([]byte, largo)
	if _, err := io.ReadFull(r, carga); err != nil {
		return false, 0, nil, err
	}
	if enmascarado {
		for i := range carga {
			carga[i] ^= mascara[i%4]
		}
	}
	return fin, op, carga, nil
}

// leerMensaje junta los marcos de un mensaje (texto o binario, entero o
// fragmentado) y lo devuelve. Los ping se contestan con pong a través de
// escribir; un marco de cierre termina con error de fin.
func leerMensaje(r *bufio.Reader, escribir func([]byte) error) ([]byte, error) {
	var junto []byte
	for {
		fin, op, carga, err := leerMarco(r)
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
