package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/tools/remote"
)

// El parte vigente de fotos (fallo del 2026-12-04): la
// pregunta por el conteo se responde del estado fijado por
// el ciclo, no de la pila de informes de la memoria. Desde
// la cirugía del 2026-12-05 la respuesta es el parte tal
// cual — ruta medular, como el reloj — y el ciclo lo
// refresca en cada pasada, no solo al presentarlo.

func coordinadorConParte(t *testing.T, cerebro *cerebroCapturador) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	if err := mem.FijarEstado(context.Background(), "fotos",
		"Fotos en la casa — parte vigente del inventario del 2026-12-01: 12487 registradas en Immich, 0 huérfanas en disco."); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		arena: brain.Presupuesto{
			VentanaTotal: 4096,
			Reserva:      256,
			Regiones: map[string]int{
				brain.RegionIdentidad:    384,
				brain.RegionTarea:        192,
				brain.RegionMemoria:      1920,
				brain.RegionObservacion:  768,
				brain.RegionConversacion: 384,
				brain.RegionContingencia: 192,
			},
		},
	}
	if cerebro != nil {
		c.cerebro = cerebro
	}
	return c
}

// Cirugía del reloj (2026-12-05) y rebanada 3
// (2026-12-14): el conteo ya no se enseña crudo con
// motor presente; el parte sube como ficha-dato con
// fuente y número exacto, y el motor lo dice. Si el
// motor inventa un número, cae la ficha cruda. El
// capturador contesta «Son las tres.»: lo amarrado es
// que la ficha medida llegó al motor.
func TestParteVigenteRespondeConFichaDato(t *testing.T) {
	falso := &cerebroCapturador{}
	c := coordinadorConParte(t, falso)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántas fotos hay?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("con motor, responde el motor desde la ficha: %q", resp)
	}
	if !strings.Contains(falso.sistema, "12487 registradas") {
		t.Fatalf("la ficha de fotos con su número exacto debe subir al motor: %q", falso.sistema)
	}
}

// Sin parte fijado, la ruta contesta la verdad de
// script — que aún no lo hay y cómo nace — en vez de
// caer al cerebro y su doctrina.
func TestSinParteVigenteRespondeDeScript(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
	}
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántas fotos hay en total?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Aún no hay un parte vigente de fotos") {
		t.Fatalf("sin parte, la respuesta debe ser la verdad de script: %q", resp)
	}
}

// La otra mitad de la cirugía: procesar inventarios
// refresca el parte aunque el inventario ya constara
// procesado — un parte ausente se repara solo en la
// siguiente pasada, sin esperar a un inventario nuevo.
func TestProcesarInventariosRefijaElParte(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	inv := contrato.InventarioFotos{
		Fecha: "2026-12-04T17:37:00-06:00", Maquina: "omv", Registradas: 1389, PorClasificar: 1389,
		Huerfanas: 48, Duplicadas: 12, Unicas: 20, Raras: 16, EnDisco: 1437,
	}
	datos, err := json.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	nombre := "inventario-20261204-173700.json"
	if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o644); err != nil {
		t.Fatal(err)
	}
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	// El inventario ya constaba procesado (el caso del
	// 2026-12-04: anunciado y marcado, parte jamás fijado).
	if err := mem.MarcarProcesado(ctx, "inventario", nombre); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		log:            BitacoraEnMemoria(nil),
		brazo:          &remote.Brazo{Local: true, DirInstantaneas: dir},
		conversaciones: map[string]int64{},
	}
	if _, err := c.ProcesarInventarios(ctx); err != nil {
		t.Fatal(err)
	}
	parte, err := mem.Estado(ctx, "fotos")
	if err != nil {
		t.Fatal(err)
	}
	if parte != textoParteVigente(inv) {
		t.Fatalf("el parte debió refijarse del inventario ya procesado:\n%q", parte)
	}
}

func TestParteVigenteSinCerebro(t *testing.T) {
	c := coordinadorConParte(t, nil)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántas fotos hay?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "parte vigente") || !strings.Contains(resp, "12487 registradas") {
		t.Fatalf("sin cerebro, la respuesta debe ser el parte tal cual: %q", resp)
	}
}

func TestTextoParteVigente(t *testing.T) {
	inv := contrato.InventarioFotos{
		Fecha: "2026-12-01T19:59:05-06:00", Registradas: 12487,
		Huerfanas: 3, Duplicadas: 2, Unicas: 1, Raras: 0, EnDisco: 12490,
	}
	s := textoParteVigente(inv)
	for _, cacho := range []string{"2026-12-01", "12487 registradas", "3 huérfanas", "1 únicas", "12490 archivos"} {
		if !strings.Contains(s, cacho) {
			t.Errorf("al parte le falta %q: %s", cacho, s)
		}
	}
}

func TestPreguntaDeFotosClasifica(t *testing.T) {
	if !preguntaDeFotos("¿cuántas fotos hay?") {
		t.Error("el conteo debe clasificar")
	}
	if !preguntaDeFotos("¿cuál es el total de fotos registradas?") {
		t.Error("el total debe clasificar")
	}
	if preguntaDeFotos("¿qué fotos tienes de la playa?") {
		t.Error("fotos concretas no son un conteo")
	}
	if preguntaDeFotos("¿cómo está jellyfin?") {
		t.Error("un servicio no es un conteo de fotos")
	}
}
