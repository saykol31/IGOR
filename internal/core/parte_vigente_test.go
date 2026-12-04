package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
)

// El parte vigente de fotos (fallo del 2026-12-04): la
// pregunta por el conteo se responde del estado fijado por
// el ciclo — como observación que el cerebro expresa —, no
// de la pila de informes de la memoria.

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

func TestParteVigenteRespondeConElCerebro(t *testing.T) {
	falso := &cerebroCapturador{}
	c := coordinadorConParte(t, falso)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántas fotos hay?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("la respuesta debe ser la voz del cerebro: %q", resp)
	}
	if !strings.Contains(falso.sistema, "12487 registradas") {
		t.Errorf("el parte vigente debe entrar como observación:\n%s", falso.sistema)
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
