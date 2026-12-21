package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/memory"
)

func TestHistoriaEstampaHoraRealCasa(t *testing.T) {
	m := memory.Mensaje{Papel: "usuario", Contenido: "Dime si te llego este mensaje desde el iPhone", Creado: "2026-12-16T14:44:20Z"}
	got := estamparHoraHistoria(m)
	want := "[2026-12-16 08:44 America/Chicago] Dime si te llego este mensaje desde el iPhone"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestHistoriaSinHoraNoInventa(t *testing.T) {
	got := estamparHoraHistoria(memory.Mensaje{Contenido: "hola", Creado: "basura"})
	want := "[hora no registrada] hola"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

// Fallo de campo 2026-12-20: el motor imitaba la estampa de
// la historia y encabezaba cada respuesta en Status con
// «[2026-12-20 19:26 America/Chicago] …». La estampa es
// orientación interna (tiempo, espacio, persona), no texto
// para el chat: a la salida se retira, determinista.
func TestLimpiarEstampaHistoriaRespuesta(t *testing.T) {
	casos := []struct{ nombre, entrada, quiero string }{
		{"ejemplo de campo", "[2026-12-20 19:26 America/Chicago] En la libreta hay ocho categorías.", "En la libreta hay ocho categorías."},
		{"sin corchete de apertura", "2026-12-20 19:26 America/Chicago] En la libreta hay ocho categorías.", "En la libreta hay ocho categorías."},
		{"hora no registrada", "[hora no registrada] Hola.", "Hola."},
		{"tras acuse", "Un momento, señor.\n\n[2026-12-20 19:26 America/Chicago] Son ocho.", "Un momento, señor.\n\nSon ocho."},
		{"repetida", "[2026-12-20 19:26 America/Chicago] [2026-12-20 19:26 America/Chicago] Son ocho.", "Son ocho."},
		{"fecha legítima en la frase", "El 2026-12-20 a las 19:26 America/Chicago llegó el parte.", "El 2026-12-20 a las 19:26 America/Chicago llegó el parte."},
		{"sin estampa", "Son ocho categorías.", "Son ocho categorías."},
	}
	for _, c := range casos {
		if got := limpiarEstampaHistoriaRespuesta(c.entrada); got != c.quiero {
			t.Errorf("%s: got %q want %q", c.nombre, got, c.quiero)
		}
	}
}

// cerebroEcoEstampa captura la ventana y responde imitando
// la estampa, como el 4B en campo.
type cerebroEcoEstampa struct {
	sistema  string
	mensajes []brain.Mensaje
}

func (f *cerebroEcoEstampa) Pensar(_ context.Context, p brain.Peticion) (brain.Respuesta, error) {
	f.sistema = p.Sistema
	f.mensajes = p.Mensajes
	return brain.Respuesta{Texto: "[2026-12-20 19:26 America/Chicago] En la libreta hay ocho categorías.", Extremo: "prueba"}, nil
}

func (f *cerebroEcoEstampa) Salud(context.Context) (string, bool) { return "prueba", true }

// El motor sí ve la hora (historia estampada e instrucción de
// no reproducirla); la respuesta que sale al chat, no.
func TestPensarRespuestaNoMuestraEstampa(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	ctx := context.Background()
	conv, err := mem.NuevaConversacion(ctx, "telefono|esequiel")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mem.AnotarMensaje(ctx, conv, "usuario", "¿qué categorías hay?"); err != nil {
		t.Fatal(err)
	}
	falso := &cerebroEcoEstampa{}
	c := &Coordinador{
		memoria:   mem,
		cerebro:   falso,
		identidad: "Soy Igor.",
		arena: brain.Presupuesto{
			VentanaTotal: 4096, Reserva: 256,
			Regiones: map[string]int{
				brain.RegionIdentidad: 384, brain.RegionTarea: 192,
				brain.RegionMemoria: 1920, brain.RegionObservacion: 768,
				brain.RegionConversacion: 384, brain.RegionContingencia: 192,
				brain.RegionReserva: 256,
			},
		},
		conversaciones: map[string]int64{},
	}
	resp, err := c.pensarRespuesta(ctx, conv, "¿qué categorías hay?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "En la libreta hay ocho categorías." {
		t.Errorf("la respuesta salió con estampa: %q", resp)
	}
	// La ventana sí orienta al motor: historia estampada e
	// instrucción explícita de no reproducir la estampa.
	estampada := false
	for _, m := range falso.mensajes {
		if strings.Contains(m.Contenido, "America/Chicago]") {
			estampada = true
		}
	}
	if !estampada {
		t.Errorf("la historia debe seguir estampada para el motor: %+v", falso.mensajes)
	}
	if !strings.Contains(falso.sistema, "nunca las reproduzcas") {
		t.Errorf("la ventana debe decir que la estampa no se reproduce:\n%s", falso.sistema)
	}
	if !strings.Contains(falso.sistema, "uid de correo") || !strings.Contains(falso.sistema, "remitente y asunto") {
		t.Errorf("la ventana debe decir que el uid de correo es interno y se nombra remitente y asunto:\n%s", falso.sistema)
	}
}
