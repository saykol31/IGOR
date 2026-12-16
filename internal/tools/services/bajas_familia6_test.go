package services

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
)

// Familia 6: cualquier 200 no es Jellyfin. Su /health responde
// «Healthy»; un portal cautivo u otro servicio en ese puerto
// responde 200 con otra cosa y no puede salir «activo».
func TestBajasJellyfin200SinHealthy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("<html>portal cautivo</html>"))
	}))
	defer srv.Close()
	e := EstadoJellyfin(context.Background(), srv.URL)
	if e.Estado == "activo" {
		t.Fatalf("200 sin Healthy no es Jellyfin activo: %+v", e)
	}
	if e.Estado != "desconocido" || e.Detalle == "" {
		t.Fatalf("200 ajeno debe declararse desconocido con detalle: %+v", e)
	}
}

func TestBajasJellyfinHealthyActivo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("Healthy\n"))
	}))
	defer srv.Close()
	if e := EstadoJellyfin(context.Background(), srv.URL); e.Estado != "activo" {
		t.Fatalf("Healthy debe ser activo: %+v", e)
	}
}

// Familia 6: una línea ilegible de docker ps no se salta en
// silencio — el contenedor desaparecía de la cuenta y el resto
// podía salir «todos en pie».
func TestBajasDockerLineaIlegible(t *testing.T) {
	salida := []byte("{\"Names\":\"jellyfin\",\"Image\":\"jellyfin/jellyfin\",\"State\":\"running\",\"Status\":\"Up 2 hours (healthy)\"}\nesto no es json\n")
	if _, err := parsearContenedores(salida); err == nil {
		t.Fatal("línea ilegible aceptada en silencio")
	}
}

// Familia 6: el estado es el de máquina (State), no el humano
// crudo (Status: «Up 2 hours», «Exited (0) 3 days ago»); el
// humano queda como detalle, no como estado que otros parsean.
func TestBajasDockerEstadoMaquina(t *testing.T) {
	salida := []byte(strings.Join([]string{
		`{"Names":"jellyfin","Image":"img","State":"running","Status":"Up 2 hours (healthy)"}`,
		`{"Names":"viejo","Image":"img","State":"exited","Status":"Exited (0) 3 days ago"}`,
		`{"Names":"raro","Image":"img","State":"inventado","Status":"???"}`,
	}, "\n"))
	cs, err := parsearContenedores(salida)
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 3 || cs[0].Estado != "running" || cs[1].Estado != "exited" {
		t.Fatalf("estados no son de máquina: %+v", cs)
	}
	if !strings.Contains(cs[0].Detalle, "Up 2 hours") {
		t.Fatalf("el detalle humano se perdió: %+v", cs[0])
	}
	if cs[2].Estado != "desconocido" {
		t.Fatalf("estado no reconocido debe declararse desconocido: %+v", cs[2])
	}
}

func TestBajasDockerVacioYFantasma(t *testing.T) {
	cs, err := parsearContenedores([]byte(""))
	if err != nil || cs == nil || len(cs) != 0 {
		t.Fatalf("salida vacía debe ser lista vacía, no nil: %v %v", cs, err)
	}
	if _, err := parsearContenedores([]byte(`{"Names":"","Image":"img","State":"","Status":""}`)); err == nil {
		t.Fatal("contenedor fantasma sin nombre ni estado aceptado")
	}
}

// Familia 6: unidad inexistente no es «inactive». systemctl
// is-active imprime inactive también para la que no existe,
// pero sale con código 4; la inactiva de verdad sale con 3.
func TestBajasUnidadInexistente(t *testing.T) {
	if got := interpretarEstadoUnidad("inactive\n", 4); got != "no existe" {
		t.Fatalf("código 4 debe ser «no existe», no %q", got)
	}
	if got := interpretarEstadoUnidad("inactive\n", 3); got != "inactivo" {
		t.Fatalf("inactiva real: %q", got)
	}
	if _, err := exec.LookPath("systemctl"); err == nil {
		estado := EstadoUnidad(context.Background(), "unidad-que-no-existe-xyz.service")
		if estado != "no existe" {
			t.Fatalf("unidad inexistente en campo: %q", estado)
		}
	}
}

// Familia 6: el estado humano/inglés crudo no pasa tal cual;
// lo no reconocido se declara desconocido, no se reenvía.
func TestBajasUnidadEstados(t *testing.T) {
	casos := map[string]string{
		"active": "activo", "failed": "fallido", "activating": "activando",
		"deactivating": "desactivando", "reloading": "recargando",
		"unknown": "desconocido", "": "desconocido", "basura rara": "desconocido",
	}
	for salida, esperado := range casos {
		if got := interpretarEstadoUnidad(salida, 0); got != esperado {
			t.Errorf("interpretarEstadoUnidad(%q) = %q, esperaba %q", salida, got, esperado)
		}
	}
}

// Familia 6: los nombres escapados de systemd (dev-disk-by\x2d…)
// son unidades reales; se acepta el escape \xHH y nada más.
func TestBajasUnidadEscapada(t *testing.T) {
	for _, u := range []string{`dev-disk-by\x2duuid-1234.device`, `run-user-1000.mount`, `foo@bar.service`} {
		if !validarUnidad(u) {
			t.Errorf("rechazó unidad real %q", u)
		}
	}
	for _, u := range []string{`dev\xZZ.device`, `dev\`, `dev\nombre.service`, "--help", "docker;id", ""} {
		if validarUnidad(u) {
			t.Errorf("aceptó %q", u)
		}
	}
}
