package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Bajas familia 8 (zona C): el cliente de status-backend leía
// los cuerpos HTTP sin techo; un servidor local desbocado
// (o suplantado) podía meter la respuesta entera en memoria.
// Pasado el techo, error declarado; lo normal sigue igual.
func TestClientePuenteTechoLectura(t *testing.T) {
	relleno := strings.Repeat("x", 33<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/statusgo/InitializeApplication":
			fmt.Fprintf(w, `{"accounts":[],"relleno":%q}`, relleno)
		case "/statusgo/CallRPC":
			fmt.Fprintf(w, `{"result":%q}`, relleno)
		case "/statusgo/GetNodeConfig":
			fmt.Fprintf(w, `{"relleno":%q}`, relleno)
		default:
			fmt.Fprint(w, `{"accounts":[]}`)
		}
	}))
	defer srv.Close()
	cli := nuevoCliente(srv.URL)
	if _, err := cli.inicializar("/datos"); err == nil || !strings.Contains(err.Error(), "techo") {
		t.Errorf("inicializar con cuerpo desbocado: err=%v, quiero error de techo", err)
	}
	if _, err := cli.llamarRPCResultado("wakuext_x", nil); err == nil || !strings.Contains(err.Error(), "techo") {
		t.Errorf("CallRPC con cuerpo desbocado: err=%v, quiero error de techo", err)
	}
	if _, err := cli.configNodo(); err == nil || !strings.Contains(err.Error(), "techo") {
		t.Errorf("GetNodeConfig con cuerpo desbocado: err=%v, quiero error de techo", err)
	}
}

// Bajas familia 8 (guarda): una respuesta normal sigue
// entrando tal cual.
func TestClientePuenteRespuestaNormal(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"accounts":[]}`)
	}))
	defer srv.Close()
	if _, err := nuevoCliente(srv.URL).inicializar("/datos"); err != nil {
		t.Fatalf("respuesta normal rechazada: %v", err)
	}
}

// Bajas familia 8: una petición en vuelo que Igor nunca
// contesta no caducaba nunca: su acuse tardío se colaba en
// el chat horas después y el registro crecía sin cota. El
// ID lleva su nacimiento (p-<unixnano>-<secuencia>): pasado
// el plazo, el pendiente caduca y su acuse ya no vuela.
func TestPendienteCaducadoNoVuela(t *testing.T) {
	dichos := 0
	viejo := fmt.Sprintf("p-%d-1", time.Now().Add(-2*time.Hour).UnixNano())
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{viejo: true}, vistos: map[int64]bool{}}
	c.procesar([]byte(fmt.Sprintf(
		`{"tipo":"acuse","id":1,"peticion_id":%q,"titulo":"tarde"}`, viejo)))
	if dichos != 0 {
		t.Fatalf("el acuse de un pendiente caducado se coló en el chat")
	}
	if len(c.pendientes) != 0 {
		t.Fatalf("pendientes = %v, el caducado debió salir del registro", c.pendientes)
	}
}

// Bajas familia 8 (guarda): un pendiente recién nacido sí
// vuela y su acuse se dice.
func TestPendienteFrescoVuela(t *testing.T) {
	dichos := 0
	fresco := fmt.Sprintf("p-%d-1", time.Now().UnixNano())
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{fresco: true}, vistos: map[int64]bool{}}
	c.procesar([]byte(fmt.Sprintf(
		`{"tipo":"acuse","id":1,"peticion_id":%q,"titulo":"sí"}`, fresco)))
	if dichos != 1 {
		t.Fatalf("el acuse fresco debió decirse: dichos=%d", dichos)
	}
}

// Bajas familia 8: tras un hueco permanente (eventos podados
// de la outbox o IDs que nunca existieron) la marca no
// avanzaba nunca y vistos crecía sin cota. Pasado el techo
// de vistos, la marca salta el hueco y confirma lo contiguo.
func TestMarcaSaltaHuecoTrasTechoVistos(t *testing.T) {
	c := &costuraIgor{responder: func(string) error { return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	for id := int64(2); id <= 1010; id++ {
		c.registrarEvento(id)
	}
	if c.marca != 1010 {
		t.Fatalf("marca = %d tras el hueco, quiero 1010", c.marca)
	}
	if len(c.vistos) != 0 {
		t.Fatalf("vistos = %d tras el salto, quiero 0", len(c.vistos))
	}
}

// Bajas familia 8: con la marca a cero la costura no pedía
// reposición (desde solo viajaba si marca > 0), así que el
// primer evento en vivo caía tras un hueco y la marca no
// avanzaba jamás. La reposición se pide siempre, desde la
// marca que haya, y si lo primero repuesto llega tras un
// hueco, ese hueco ya no existe en la outbox: la marca lo
// salta y confirma.
func TestReposicionDesdeCeroYSaltoDeHueco(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	peticion := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		lector := bufio.NewReader(conn)
		clave := ""
		primera := ""
		for {
			linea, err := lector.ReadString('\n')
			if err != nil {
				return
			}
			if primera == "" {
				primera = strings.TrimSpace(linea)
			}
			if strings.HasPrefix(strings.ToLower(linea), "sec-websocket-key:") {
				clave = strings.TrimSpace(linea[len("Sec-WebSocket-Key:"):])
			}
			if linea == "\r\n" {
				break
			}
		}
		peticion <- primera
		suma := sha1.Sum([]byte(clave + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		fmt.Fprintf(conn, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n",
			base64.StdEncoding.EncodeToString(suma[:]))
		// Lo primero repuesto: el 500. Del 1 al 499 ya no hay
		// nada en la outbox para esta costura.
		carga := []byte(`{"tipo":"alerta","id":500,"titulo":"tras el hueco"}`)
		marco := append([]byte{0x81, byte(len(carga))}, carga...)
		_, _ = conn.Write(marco)
		// Aguantar la conexión hasta que el test cierre.
		buf := make([]byte, 256)
		for {
			if _, err := conn.Read(buf); err != nil {
				return
			}
		}
	}()
	c := nuevaCostura("http://"+ln.Addr().String(), "clave", "",
		func(string) error { return nil })
	if err := c.conectar(); err != nil {
		t.Fatalf("conectar: %v", err)
	}
	select {
	case primera := <-peticion:
		if !strings.Contains(primera, "desde=0") {
			t.Fatalf("la reposición no se pidió desde cero: %q", primera)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("el servidor no vio la conexión")
	}
	tope := time.Now().Add(3 * time.Second)
	for time.Now().Before(tope) {
		c.mu.Lock()
		marca := c.marca
		c.mu.Unlock()
		if marca == 500 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	t.Fatalf("marca = %d tras la reposición con hueco, quiero 500", c.marca)
}
