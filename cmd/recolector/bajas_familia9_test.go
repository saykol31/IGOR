package main

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
)

// Bajas familia 9: una consulta DNS colgada no cuelga el censo.
// El buscador de mentira solo despierta cuando su contexto muere:
// sin plazo en nombrarCon, esta prueba no termina nunca.
func TestNombrarConPlazoNoCuelga(t *testing.T) {
	disp := []contrato.DispositivoRed{{IP: "192.168.1.10"}, {IP: "192.168.1.11"}}
	colgado := func(ctx context.Context, ip string) ([]string, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		nombrarCon(context.Background(), disp, 50*time.Millisecond, colgado)
	}()
	select {
	case <-hecho:
	case <-time.After(5 * time.Second):
		t.Fatal("nombrarCon quedó colgado: el DNS no tiene plazo")
	}
	for _, d := range disp {
		if d.Nombre != "" {
			t.Fatalf("sin respuesta DNS el nombre queda vacío, no inventado: %+v", d)
		}
	}
}

// Bajas familia 9: con respuesta, el nombre se asigna; con error,
// el vecino queda con su MAC por identidad (conducta de siempre).
func TestNombrarConAsignaYSigue(t *testing.T) {
	disp := []contrato.DispositivoRed{{IP: "192.168.1.1"}, {IP: "192.168.1.99"}}
	buscar := func(ctx context.Context, ip string) ([]string, error) {
		if ip == "192.168.1.1" {
			return []string{"gateway.lan."}, nil
		}
		return nil, fmt.Errorf("sin nombre")
	}
	nombrarCon(context.Background(), disp, time.Second, buscar)
	if disp[0].Nombre != "gateway.lan." {
		t.Fatalf("debió asignar el nombre del DNS: %+v", disp[0])
	}
	if disp[1].Nombre != "" {
		t.Fatalf("con error DNS el nombre queda vacío: %+v", disp[1])
	}
}

// Bajas familia 9: dentro de la interfaz de la ruta por defecto
// no manda la primera IPv4 que enumere el sistema: una
// link-local (169.254/16) delante de la de la LAN haría barrer
// el bloque equivocado. Manda la privada; la link-local solo
// vale si es la única.
func TestElegirInterfazVariasIPv4(t *testing.T) {
	cands := []candidataLAN{
		{nombre: "enp8s0", propia: "169.254.1.5"},
		{nombre: "enp8s0", propia: "192.168.1.72"},
	}
	nombre, propia, bloque, err := elegirInterfaz(cands, "enp8s0")
	if err != nil || nombre != "enp8s0" || propia != "192.168.1.72" || bloque != "192.168.1.0/24" {
		t.Fatalf("debió elegir la IPv4 privada de la LAN: %s %s %s %v", nombre, propia, bloque, err)
	}
	// Privada también gana a una pública en la misma interfaz.
	cands = []candidataLAN{
		{nombre: "enp8s0", propia: "203.0.113.5"},
		{nombre: "enp8s0", propia: "10.0.0.5"},
	}
	if _, propia, _, err = elegirInterfaz(cands, "enp8s0"); err != nil || propia != "10.0.0.5" {
		t.Fatalf("la privada debió ganar a la pública: %s %v", propia, err)
	}
	// Si la link-local es la única, se usa: es lo que hay.
	cands = []candidataLAN{{nombre: "enp8s0", propia: "169.254.1.5"}}
	if _, propia, bloque, err = elegirInterfaz(cands, "enp8s0"); err != nil || propia != "169.254.1.5" || bloque != "169.254.1.0/24" {
		t.Fatalf("la única IPv4 debió valer: %s %s %v", propia, bloque, err)
	}
}

// Bajas familia 9: dos modos a la vez no se resuelven por
// precedencia silenciosa; es error nombrado.
func TestValidarModosCombinados(t *testing.T) {
	err := validarModos(modosRecolector{red: true, servicios: true}, nil)
	if err == nil || !strings.Contains(err.Error(), "-red") || !strings.Contains(err.Error(), "-servicios") {
		t.Fatalf("combinar -red y -servicios debió ser error nombrado: %v", err)
	}
	err = validarModos(modosRecolector{fotos: true, ingresar: true, contador: true}, nil)
	if err == nil || !strings.Contains(err.Error(), "-fotos") || !strings.Contains(err.Error(), "-ingresar") || !strings.Contains(err.Error(), "-contador") {
		t.Fatalf("el error debió nombrar los tres modos: %v", err)
	}
}

// Bajas familia 9: un argumento posicional no se ignora en
// silencio; es error nombrado. Y -larga con un modo también:
// larga solo modifica la instantánea sin modo.
func TestValidarModosPosicionalYLarga(t *testing.T) {
	err := validarModos(modosRecolector{red: true}, []string{"sobra"})
	if err == nil || !strings.Contains(err.Error(), "sobra") {
		t.Fatalf("el posicional debió ser error nombrado: %v", err)
	}
	err = validarModos(modosRecolector{}, []string{"sobra"})
	if err == nil || !strings.Contains(err.Error(), "sobra") {
		t.Fatalf("el posicional sin modo también debió ser error: %v", err)
	}
	err = validarModos(modosRecolector{red: true, larga: true}, nil)
	if err == nil || !strings.Contains(err.Error(), "-larga") || !strings.Contains(err.Error(), "-red") {
		t.Fatalf("-larga con -red debió ser error nombrado: %v", err)
	}
}

// Bajas familia 9: las corridas legítimas de siempre siguen
// valiendo: sin modo (instantánea), -larga sola y cada modo solo.
func TestValidarModosLegitimos(t *testing.T) {
	legitimos := []modosRecolector{
		{},
		{larga: true},
		{fotos: true},
		{ingresar: true},
		{red: true},
		{multimedia: true},
		{servicios: true},
		{contador: true},
	}
	for _, m := range legitimos {
		if err := validarModos(m, nil); err != nil {
			t.Fatalf("corrida legítima rechazada: %+v: %v", m, err)
		}
	}
}

// Bajas familia 9: el diario se recorta a 50 líneas y el recorte
// se declara en la propia salida; sin recorte, nada cambia.
func TestCerrarLineasDiarioDeclaraRecorte(t *testing.T) {
	if got := cerrarLineasDiario(nil); len(got) != 1 || got[0] != "sin errores en la ventana" {
		t.Fatalf("sin líneas debió declarar que no hay errores: %v", got)
	}
	tres := []string{"uno", "dos", "tres"}
	if got := cerrarLineasDiario(tres); len(got) != 3 || got[0] != "uno" || got[2] != "tres" {
		t.Fatalf("sin recorte las líneas van tal cual: %v", got)
	}
	lineas := make([]string, 0, topeLineasDiario+1)
	for i := 1; i <= topeLineasDiario+1; i++ {
		lineas = append(lineas, fmt.Sprintf("linea-%02d", i))
	}
	// Exactamente el tope: no hubo recorte que declarar.
	if got := cerrarLineasDiario(lineas[:topeLineasDiario]); len(got) != topeLineasDiario || got[0] != "linea-01" {
		t.Fatalf("con el tope justo no hay recorte: %d líneas, primera %q", len(got), got[0])
	}
	// Una más que el tope (la centinela que pide journalctl):
	// quedan las últimas 50 y la primera línea declara el recorte.
	got := cerrarLineasDiario(lineas)
	if len(got) != topeLineasDiario+1 {
		t.Fatalf("debieron quedar la nota y %d líneas: %d", topeLineasDiario, len(got))
	}
	if !strings.Contains(got[0], "últimas 50") || !strings.Contains(got[0], "había más") {
		t.Fatalf("la primera línea debió declarar el recorte: %q", got[0])
	}
	if got[1] != "linea-02" || got[len(got)-1] != "linea-51" {
		t.Fatalf("debieron quedar las últimas 50: de %q a %q", got[1], got[len(got)-1])
	}
}
