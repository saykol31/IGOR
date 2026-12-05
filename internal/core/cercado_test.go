package core

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"igor/internal/brain"
	"igor/internal/memory"
)

// cerebroExtremo responde siempre desde el extremo dado.
type cerebroExtremo struct{ extremo string }

func (c *cerebroExtremo) Pensar(context.Context, brain.Peticion) (brain.Respuesta, error) {
	return brain.Respuesta{Texto: "respuesta del suplente", Extremo: c.extremo}, nil
}

func (c *cerebroExtremo) Salud(context.Context) (string, bool) { return c.extremo, true }

func coordinadorCercado(t *testing.T, extremo string, arrend *Arrendamiento) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	return &Coordinador{
		log:            BitacoraEnMemoria(nil),
		memoria:        mem,
		cerebro:        &cerebroExtremo{extremo: extremo},
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		arrend:         arrend,
		arena: brain.Presupuesto{
			VentanaTotal: 4096, Reserva: 256,
			Regiones: map[string]int{
				brain.RegionIdentidad: 384, brain.RegionTarea: 192,
				brain.RegionMemoria: 1920, brain.RegionObservacion: 768,
				brain.RegionConversacion: 384, brain.RegionContingencia: 192,
				brain.RegionReserva: 256,
			},
		},
	}
}

// G: si el suplente responde pero el arrendamiento sigue
// en manos del titular, asegurarCerebro lo dice — y
// pensarRespuesta no usa esa respuesta.
func TestCerebroSinArrendamientoNoResponde(t *testing.T) {
	arrend := NuevoArrendamiento()
	if _, ok := arrend.Reclamar("legion", 10*time.Minute); !ok {
		t.Fatal("el titular debió reclamar su arrendamiento")
	}
	c := coordinadorCercado(t, "msi", arrend)
	if c.asegurarCerebro("msi") {
		t.Fatal("el suplente no debió ser dado por cerebro con autoridad")
	}
	if ep := c.epoca.Load(); ep != 0 {
		t.Fatalf("la época no debió moverse: %d", ep)
	}
	ctx := context.Background()
	conv, err := c.memoria.NuevaConversacion(ctx, "prueba|g")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.pensarRespuesta(ctx, conv, "¿cómo está la casa?"); err == nil {
		t.Fatal("la respuesta del suplente sin arrendamiento no debió usarse")
	}
	// El titular sí asegura, y su época es la del reclamo.
	if !c.asegurarCerebro("legion") {
		t.Fatal("el titular debió asegurar su cerebro")
	}
	if ep := c.epoca.Load(); ep != 1 {
		t.Fatalf("la época del titular debió ser 1: %d", ep)
	}
}
