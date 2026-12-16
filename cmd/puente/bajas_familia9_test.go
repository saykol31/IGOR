// Bajas familia 9 (zona puente): apretón WS flojo, barrido
// del centro sin paginar, mensajes pre-login perdidos,
// config null que panica y LD_LIBRARY_PATH con vacío.
package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// servidorApreton contesta el apretón WS con la respuesta que
// arme respuesta a partir del Sec-WebSocket-Key recibido.
func servidorApreton(t *testing.T, respuesta func(clave string) string) (net.Conn, *bufio.Reader) {
	t.Helper()
	cliente, servidor := net.Pipe()
	go func() {
		defer servidor.Close()
		lector := bufio.NewReader(servidor)
		clave := ""
		for {
			linea, err := lector.ReadString('\n')
			if err != nil {
				return
			}
			if strings.HasPrefix(linea, "Sec-WebSocket-Key:") {
				clave = strings.TrimSpace(strings.TrimPrefix(linea, "Sec-WebSocket-Key:"))
			}
			if linea == "\r\n" {
				break
			}
		}
		fmt.Fprint(servidor, respuesta(clave))
	}()
	return cliente, bufio.NewReader(cliente)
}

func acceptCorrecto(clave string) string {
	suma := sha1.Sum([]byte(clave + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(suma[:])
}

// Un «101» en cualquier parte de la línea de estado no abre
// el WebSocket: el estado debe ser HTTP 101 al inicio.
func TestApretonEstado101Exacto(t *testing.T) {
	u := &url.URL{Scheme: "ws", Host: "127.0.0.1:1", Path: "/signals"}
	conn, lector := servidorApreton(t, func(clave string) string {
		return "HTTP/1.1 200 OK 101\r\nSec-WebSocket-Accept: " + acceptCorrecto(clave) + "\r\n\r\n"
	})
	defer conn.Close()
	if err := apretónDeManos(conn, lector, u); err == nil {
		t.Fatal("un 200 con «101» en el texto pasó el apretón")
	}
}

// Sin Sec-WebSocket-Accept no hay apretón, en señales ni en
// la costura de Igor.
func TestApretonSinAcceptRechazado(t *testing.T) {
	u := &url.URL{Scheme: "ws", Host: "127.0.0.1:1", Path: "/signals"}
	conn, lector := servidorApreton(t, func(string) string {
		return "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n\r\n"
	})
	defer conn.Close()
	if err := apretónDeManos(conn, lector, u); err == nil {
		t.Fatal("apretón de señales sin Sec-WebSocket-Accept pasó")
	}
	conn2, lector2 := servidorApreton(t, func(string) string {
		return "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\n\r\n"
	})
	defer conn2.Close()
	if err := apretónDeManosIgor(conn2, lector2, u, "llave"); err == nil {
		t.Fatal("apretón de Igor sin Sec-WebSocket-Accept pasó")
	}
}

// Las cabeceras de respuesta tienen techo: un servidor que
// inunda cabeceras no mete memoria sin cota en el puente.
func TestApretonCabecerasConTecho(t *testing.T) {
	u := &url.URL{Scheme: "ws", Host: "127.0.0.1:1", Path: "/signals"}
	conn, lector := servidorApreton(t, func(clave string) string {
		var b strings.Builder
		b.WriteString("HTTP/1.1 101 Switching Protocols\r\nSec-WebSocket-Accept: " + acceptCorrecto(clave) + "\r\n")
		for i := 0; i < 2000; i++ {
			fmt.Fprintf(&b, "X-Relleno-%d: %s\r\n", i, strings.Repeat("x", 100))
		}
		b.WriteString("\r\n")
		return b.String()
	})
	defer conn.Close()
	// net.Pipe no tiene búfer: sin techo el cliente lee las
	// 2000 cabeceras y acepta; con techo corta y el servidor
	// queda bloqueado escribiendo, así que el plazo manda.
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	if err := apretónDeManos(conn, lector, u); err == nil {
		t.Fatal("200 KB de cabeceras pasaron sin techo")
	}
}

// Guarda: el apretón sano sigue pasando en ambos canales.
func TestApretonSanoPasa(t *testing.T) {
	u := &url.URL{Scheme: "ws", Host: "127.0.0.1:1", Path: "/signals"}
	sana := func(clave string) string {
		return "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " + acceptCorrecto(clave) + "\r\n\r\n"
	}
	conn, lector := servidorApreton(t, sana)
	defer conn.Close()
	if err := apretónDeManos(conn, lector, u); err != nil {
		t.Fatalf("apretón sano de señales rechazado: %v", err)
	}
	conn2, lector2 := servidorApreton(t, sana)
	defer conn2.Close()
	if err := apretónDeManosIgor(conn2, lector2, u, "llave"); err != nil {
		t.Fatalf("apretón sano de Igor rechazado: %v", err)
	}
}

// El barrido del centro pagina con el cursor de la
// respuesta: la petición 21 también se acepta.
func TestBarrerPeticionesPaginaConCursor(t *testing.T) {
	aceptadas := []string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var pet struct {
			Method string `json:"method"`
			Params []struct {
				Cursor string `json:"cursor"`
				ID     string `json:"id"`
			} `json:"params"`
		}
		_ = json.NewDecoder(r.Body).Decode(&pet)
		switch pet.Method {
		case "wakuext_activityCenterNotifications":
			if len(pet.Params) > 0 && pet.Params[0].Cursor == "c2" {
				fmt.Fprint(w, `{"result":{"cursor":"","notifications":[
					{"type":5,"message":{"id":"peti21","from":"0x04par","contentType":11}}]}}`)
				return
			}
			var b strings.Builder
			b.WriteString(`{"result":{"cursor":"c2","notifications":[`)
			for i := 0; i < 20; i++ {
				if i > 0 {
					b.WriteString(",")
				}
				fmt.Fprintf(&b, `{"type":1,"message":{"id":"m%d","from":"0x04otro","contentType":1}}`, i)
			}
			b.WriteString(`]}}`)
			fmt.Fprint(w, b.String())
		case "wakuext_acceptContactRequest":
			if len(pet.Params) > 0 {
				aceptadas = append(aceptadas, pet.Params[0].ID)
			}
			fmt.Fprint(w, `{"result":{}}`)
		default:
			fmt.Fprint(w, `{"result":{}}`)
		}
	}))
	defer srv.Close()
	barrerPeticiones(nuevoCliente(srv.URL), "")
	if len(aceptadas) != 1 || aceptadas[0] != "peti21" {
		t.Fatalf("aceptadas = %v, quiero [peti21] (la 21, tras el cursor)", aceptadas)
	}
}

// Un cursor que nunca se agota no cuelga el barrido: hay un
// techo de páginas declarado.
func TestBarrerPeticionesTechoDePaginas(t *testing.T) {
	paginas := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paginas++
		fmt.Fprintf(w, `{"result":{"cursor":"c%d","notifications":[]}}`, paginas)
	}))
	defer srv.Close()
	barrerPeticiones(nuevoCliente(srv.URL), "")
	if paginas > 50 {
		t.Fatalf("el barrido pidió %d páginas sin techo", paginas)
	}
}

// Una configuración null no es un mapa vacío: aplicarFlota
// debe fallar declarado, no panicar por mapa nil.
func TestConfigNullNoPanica(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `null`)
	}))
	defer srv.Close()
	if err := nuevoCliente(srv.URL).aplicarFlota("casa.penabarro"); err == nil {
		t.Fatal("aplicarFlota con config null debió fallar, no seguir")
	}
}

// La plantilla null tampoco panica al repararla.
func TestPlantillaNullNoPanica(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "plantilla.json")
	if err := os.WriteFile(ruta, []byte(`null`), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"error":""}`)
	}))
	defer srv.Close()
	if err := nuevoCliente(srv.URL).repararConPlantilla(ruta, "/datos", "casa.penabarro"); err == nil {
		t.Fatal("repararConPlantilla con plantilla null debió fallar, no seguir")
	}
}

// LD_LIBRARY_PATH sin elementos vacíos ni «.»: un vacío en la
// ruta de bibliotecas significa «el directorio actual».
func TestEntornoHijoSinVaciosEnLDLibrary(t *testing.T) {
	t.Setenv("LD_LIBRARY_PATH", ":/usr/lib::.:/opt/lib:")
	env := entornoHijo("/carpeta", "", "casa.penabarro")
	encontradas := []string{}
	for _, e := range env {
		if strings.HasPrefix(e, "LD_LIBRARY_PATH=") {
			encontradas = append(encontradas, e)
		}
	}
	if len(encontradas) != 1 || encontradas[0] != "LD_LIBRARY_PATH=/carpeta:/usr/lib:/opt/lib" {
		t.Fatalf("LD_LIBRARY_PATH = %v, quiero una sola: /carpeta:/usr/lib:/opt/lib", encontradas)
	}
	// Sin variable previa tampoco queda el «:» final vacío.
	t.Setenv("LD_LIBRARY_PATH", "")
	env = entornoHijo("/carpeta", "", "casa.penabarro")
	for _, e := range env {
		if strings.HasPrefix(e, "LD_LIBRARY_PATH=") && e != "LD_LIBRARY_PATH=/carpeta" {
			t.Fatalf("sin previa, LD_LIBRARY_PATH = %q, quiero /carpeta a secas", e)
		}
	}
}

// Lo que llega antes del node.login no se pierde: esperarLogin
// lo devuelve en orden para que la conversación lo consuma.
func TestEsperarLoginDevuelvePrevias(t *testing.T) {
	senales := &conexionSenales{mensajes: make(chan []byte, 4)}
	senales.mensajes <- []byte(`{"type":"messages.new","event":{}}`)
	senales.mensajes <- []byte(`{"type":"envelope.sent","event":{}}`)
	senales.mensajes <- []byte(`{"type":"node.login","event":{"account":{"key-uid":"k1"}}}`)
	login, previas, err := esperarLogin(senales, 5*time.Second)
	if err != nil {
		t.Fatalf("esperarLogin: %v", err)
	}
	if login.Account.KeyUID != "k1" {
		t.Fatalf("login mal leído: %+v", login)
	}
	if len(previas) != 2 ||
		!strings.Contains(string(previas[0]), "messages.new") ||
		!strings.Contains(string(previas[1]), "envelope.sent") {
		t.Fatalf("previas = %q, quiero las dos señales pre-login en orden", previas)
	}
}
