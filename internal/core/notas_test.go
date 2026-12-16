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

// La mano de notas (2026-12-04): Igor se escribe notas a
// sí mismo — a dictado de Esequiel por la ruta cerrada, o
// el sistema tras un ciclo — y las recupera por el índice
// con su clase, sin que vuelvan como mensajes.

func coordinadorConNotas(t *testing.T, cerebro *cerebroCapturador) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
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

func TestNotaDictadaSeGuardaYSeEncuentra(t *testing.T) {
	c := coordinadorConNotas(t, nil)
	ctx := context.Background()
	resp, err := c.responder(ctx,
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0,
		"Anota: el DVR queda con la IP fija y no se toca.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(resp, "Anotado. Nota del ") ||
		!strings.Contains(resp, "(de Esequiel): el DVR queda con la IP fija") {
		t.Fatalf("la confirmación debe traer la nota sellada: %q", resp)
	}
	res, err := c.memoria.Buscar(ctx, "DVR", 5)
	if err != nil {
		t.Fatal(err)
	}
	nota := false
	for _, r := range res {
		if r.Clase == "nota" && strings.Contains(r.Texto, "el DVR queda con la IP fija") {
			nota = true
		}
	}
	if !nota {
		t.Fatalf("la nota debía estar en el índice con su clase: %+v", res)
	}
}

func TestNotaSinTextoNoGuarda(t *testing.T) {
	c := coordinadorConNotas(t, nil)
	ctx := context.Background()
	resp, err := c.responder(ctx,
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "anota:")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Sin texto no hay nota") {
		t.Fatalf("sin cuerpo no hay nota, y se dice: %q", resp)
	}
	res, err := c.memoria.Buscar(ctx, "nota", 5)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.Clase == "nota" {
			t.Fatalf("no debía guardarse ninguna nota: %+v", res)
		}
	}
}

func TestNotaEntraEnLaVentanaComoNota(t *testing.T) {
	falso := &cerebroCapturador{}
	c := coordinadorConNotas(t, falso)
	ctx := context.Background()
	if _, err := c.AnotarNota(ctx, "de Esequiel",
		"el DVR queda con la IP fija y no se toca."); err != nil {
		t.Fatal(err)
	}
	if _, err := c.responder(ctx,
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0,
		"¿qué sabes del DVR?"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(falso.sistema, "(nota)") ||
		!strings.Contains(falso.sistema, "el DVR queda con la IP fija") {
		t.Fatalf("la nota debía entrar en la memoria recuperada con su clase:\n%s", falso.sistema)
	}
}

func TestNotaDeClaudeNoSeAtribuyeAEsequiel(t *testing.T) {
	c := coordinadorConNotas(t, nil)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienMuse}, 0,
		"Anota: dato dictado por Muse.")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "(de Muse): dato dictado por Muse") ||
		strings.Contains(resp, "(de Esequiel)") {
		t.Fatalf("atribución falsa: %q", resp)
	}
}

func TestNotaSinIdentidadNoSeGuarda(t *testing.T) {
	c := coordinadorConNotas(t, nil)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: "desconocido"}, 0,
		"Anota: dato sin dueño.")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(resp, "Anotado.") {
		t.Fatalf("sin identidad no hay nota: %q", resp)
	}
	res, _ := c.memoria.Buscar(context.Background(), "dueño", 5)
	for _, r := range res {
		if r.Clase == "nota" {
			t.Fatalf("nota guardada sin identidad: %+v", res)
		}
	}
}
