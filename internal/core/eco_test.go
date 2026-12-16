package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/memory"
)

// cerebroCapturador guarda el sistema que le llegó: la
// prueba mira la ventana, no la respuesta.
type cerebroCapturador struct{ sistema string }

func (f *cerebroCapturador) Pensar(ctx context.Context, p brain.Peticion) (brain.Respuesta, error) {
	f.sistema = p.Sistema
	return brain.Respuesta{Texto: "Son las tres.", Extremo: "prueba"}, nil
}

func (f *cerebroCapturador) Salud(ctx context.Context) (string, bool) {
	return "prueba", true
}

// Rebanada 0: la memoria recuperada no trae mensajes. Una
// negativa vieja de Igor, indexada como mensaje, no puede
// volver a la ventana disfrazada de memoria; los hechos y
// los documentos (el libro) sí.
func TestPensarRespuestaSinEcoDeMensajes(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	ctx := context.Background()
	conv, err := mem.NuevaConversacion(ctx, "api|prueba")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mem.AnotarMensaje(ctx, conv, "igor",
		"No puedo proporcionar la hora actual, ya que no tengo acceso en tiempo real."); err != nil {
		t.Fatal(err)
	}
	if err := mem.Aprender(ctx, "reloj",
		"la hora de la casa la estampa el sistema en la ventana", "prueba"); err != nil {
		t.Fatal(err)
	}
	if err := mem.IndexarDocumento(ctx, "reloj.md",
		"El sello de ahora: la hora de la casa sale del reloj del sistema."); err != nil {
		t.Fatal(err)
	}
	falso := &cerebroCapturador{}
	c := &Coordinador{
		memoria:   mem,
		cerebro:   falso,
		identidad: "Soy Igor.",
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
		conversaciones: map[string]int64{},
	}
	if _, err := c.pensarRespuesta(ctx, 0, "¿qué hora es?"); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(falso.sistema, "No puedo proporcionar la hora") {
		t.Errorf("la negativa vieja volvió como memoria recuperada:\n%s", falso.sistema)
	}
	if !strings.Contains(falso.sistema, "## Memoria recuperada") ||
		!strings.Contains(falso.sistema, "hora de la casa") {
		t.Errorf("los hechos y el libro sí deben llegar como memoria:\n%s", falso.sistema)
	}
}
