package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/services"
)

// Medias repasada: docker a medias no es «activo».
func TestEstadoDockerAMedias(t *testing.T) {
	diez := make([]services.Contenedor, 10)
	for i := range diez {
		diez[i].Estado = "Exited (0) hace una hora"
	}
	diez[0].Estado = "Up 2 horas"
	if s := estadoDocker(diez); s.Estado != "degradado" {
		t.Fatalf("1 de 10 debió ser degradado: %+v", s)
	}
	if s := estadoDocker(nil); s.Estado != "desconocido" {
		t.Fatalf("0 de 0 debió ser desconocido: %+v", s)
	}
	for i := range diez {
		diez[i].Estado = "Up 2 horas"
	}
	if s := estadoDocker(diez); s.Estado != "activo" {
		t.Fatalf("10 de 10 debió ser activo: %+v", s)
	}
	for i := range diez {
		diez[i].Estado = "Exited (1)"
	}
	if s := estadoDocker(diez); s.Estado != "caido" {
		t.Fatalf("0 de 10 debió ser caido: %+v", s)
	}
}

// Medias repasada: la interfaz del censo es la de la ruta por
// defecto, no la primera que enumera el sistema.
func TestElegirInterfazRutaDefecto(t *testing.T) {
	cands := []candidataLAN{
		{nombre: "docker0", propia: "172.17.0.1"},
		{nombre: "enp8s0", propia: "192.168.1.72"},
	}
	nombre, propia, bloque, err := elegirInterfaz(cands, "enp8s0")
	if err != nil || nombre != "enp8s0" || propia != "192.168.1.72" || bloque != "192.168.1.0/24" {
		t.Fatalf("debió elegir la LAN: %s %s %s %v", nombre, propia, bloque, err)
	}
	if _, _, _, err := elegirInterfaz(cands, ""); err == nil {
		t.Fatal("sin ruta por defecto no se adivina la interfaz")
	}
	tabla := "Iface\tDestination\tGateway\tFlags\tRefCnt\tUse\tMetric\tMask\n" +
		"docker0\t000011AC\t00000000\t0001\t0\t0\t0\t0000FFFF\n" +
		"enp8s0\t00000000\tFE01A8C0\t0003\t0\t0\t100\t00000000\n"
	if dev, ok := parseRutaDefecto(tabla); !ok || dev != "enp8s0" {
		t.Fatalf("ruta por defecto mal leída: %q %v", dev, ok)
	}
}

type transporteMentira struct {
	responder func(*http.Request) (*http.Response, error)
}

func (t transporteMentira) RoundTrip(r *http.Request) (*http.Response, error) {
	return t.responder(r)
}

func respuestaMentira(codigo int, cuerpo string) *http.Response {
	return &http.Response{StatusCode: codigo, Body: io.NopCloser(strings.NewReader(cuerpo)),
		Header: make(http.Header)}
}

// Medias repasada: un 201 sin consumir el cuerpo no es éxito si
// el archivo no terminó de enviarse, y la goroutine del tubo no
// queda fugada.
func TestSubirArchivoNoFingeExitoNiFuga(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "grande.jpg")
	if err := os.WriteFile(ruta, make([]byte, 1<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(ruta)
	c := nuevoClienteImmich("http://immich.invalid", "llave")
	c.http = &http.Client{Transport: transporteMentira{responder: func(r *http.Request) (*http.Response, error) {
		// No lee el cuerpo: responde created de inmediato.
		return respuestaMentira(http.StatusCreated, `{"status":"created"}`), nil
	}}}
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	hecho := make(chan error, 1)
	go func() {
		_, err := c.SubirArchivo(context.Background(), f, info)
		hecho <- err
	}()
	select {
	case err := <-hecho:
		if err == nil {
			t.Fatal("created sin enviar el archivo no debió ser éxito")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("SubirArchivo quedó colgado: fuga del io.Pipe")
	}
}
