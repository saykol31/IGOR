package main

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// Medias repasada: un 500 con cuerpo {} no es éxito.
func TestPuenteRespetaEstadoHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprint(w, `{}`)
	}))
	defer srv.Close()
	cli := nuevoCliente(srv.URL)
	if _, err := cli.post("/statusgo/LoginAccount", map[string]any{}); err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("post debió fallar con 500: %v", err)
	}
	if err := cli.llamarRPC("wakuext_loQueSea", nil); err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("RPC debió fallar con 500: %v", err)
	}
	if _, err := cli.configNodo(); err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("configNodo debió fallar con 500: %v", err)
	}
}

// Medias repasada: solo una petición de contacto de verdad
// (contentType 11, o notificación tipo 5 del centro) se
// acepta; un mensaje de texto no dispara la aceptación.
func TestSoloPeticionDeContactoSeAcepta(t *testing.T) {
	if esPeticionContacto(mensajeEntrante{ContentType: 1, Texto: "hola"}) {
		t.Fatal("un texto no es petición de contacto")
	}
	if !esPeticionContacto(mensajeEntrante{ContentType: 11}) {
		t.Fatal("contentType 11 sí es petición de contacto")
	}
	senal := []byte(`{"type":"messages.new","event":{"activityCenterNotifications":[` +
		`{"type":1,"message":{"id":"0x1","from":"0xpar","text":"hola","contentType":1}},` +
		`{"type":5,"message":{"id":"0x2","from":"0xpar","text":"","contentType":11}}]}}`)
	peticiones := peticionesDeSenal(senal)
	if len(peticiones) != 1 || peticiones[0].ID != "0x2" {
		t.Fatalf("solo la tipo 5 debió salir: %+v", peticiones)
	}
}

// Medias repasada: con https la llave de Igor no viaja en
// claro: o TLS de verdad o error, nunca HTTP plano.
func TestCosturaHTTPSNoMandaLlaveEnClaro(t *testing.T) {
	var vioLlave atomic.Bool
	var pedidos atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos.Add(1)
		if r.Header.Get("X-Igor-Key") != "" {
			vioLlave.Store(true)
		}
	}))
	defer srv.Close()
	base := "https://" + strings.TrimPrefix(srv.URL, "http://")
	c := nuevaCostura(base, "llave-secreta", "", func(string) error { return nil })
	if err := c.conectar(); err == nil {
		t.Fatal("https contra servidor plano debió fallar el TLS")
	}
	if vioLlave.Load() || pedidos.Load() != 0 {
		t.Fatalf("la llave viajó en claro: llave=%v pedidos=%d", vioLlave.Load(), pedidos.Load())
	}
}

// Medias repasada: un apretón de manos que nunca responde
// vence por plazo, no cuelga el puente.
func TestApretonSinRespuestaVence(t *testing.T) {
	viejo := plazoApreton
	plazoApreton = 300 * time.Millisecond
	defer func() { plazoApreton = viejo }()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		conn, err := ln.Accept()
		if err == nil {
			defer conn.Close()
			time.Sleep(5 * time.Second)
		}
	}()
	inicio := time.Now()
	if _, err := conectarSenales("ws://" + ln.Addr().String() + "/signals"); err == nil {
		t.Fatal("sin respuesta debió fallar")
	}
	if paso := time.Since(inicio); paso > 3*time.Second {
		t.Fatalf("tardó %s: sin plazo de apretón", paso)
	}
}
