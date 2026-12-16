package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

// La ruta cerrada de servicios: nombrar un servicio de la casa
// en la petición basta para que su estado se consulte con la
// herramienta, sin pasar por el cerebro (que al responder no
// ejecuta herramientas y contestaba de la conversación).
func TestNombraServicioDeLaCasa(t *testing.T) {
	for _, texto := range []string{
		"¿cómo está jellyfin?",
		"¿cómo está immich?",
		"¿cómo está qbittorrent?",
		"¿cómo está el cerebro?",
		"¿cómo está nwaku?",
		"¿hay actualizaciones pendientes?",
		"¿cómo está el servidor?",
		"la legion no responde",
		"el poste no responde",
		"¿samba está activo?",
		"docker está corriendo",
	} {
		if !nombraServicioDeLaCasa(texto) {
			t.Fatalf("debe nombrar servicio: %q", texto)
		}
	}
	for _, texto := range []string{
		"¿cómo está la casa?",
		"cuéntame qué fotos entraron hoy",
		"¿qué tiempo hace mañana?",
	} {
		if nombraServicioDeLaCasa(texto) {
			t.Fatalf("no nombra servicio de la casa: %q", texto)
		}
	}
}

func TestRutaServiciosConsultaLaHerramienta(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.servicios",
		DescripcionH: "sustituto de prueba",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "- jellyfin: activo"}, nil
		},
	})
	bitacora := BitacoraEnMemoria(nil)
	ejecutor := planner.NuevoEjecutor(registro,
		security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()),
		mem, bitacora)
	c := &Coordinador{
		log:            bitacora,
		memoria:        mem,
		ejecutor:       ejecutor,
		conversaciones: map[string]int64{},
	}
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cómo está jellyfin?")
	if err != nil {
		t.Fatal(err)
	}
	// Rebanada 5: sin cerebro la línea va declarada
	// descerebrada, no cruda ni como informe entero.
	if !strings.Contains(resp, "- jellyfin: activo") ||
		!strings.Contains(resp, fraseSinMotor) {
		t.Fatalf("sin cerebro, línea declarada del servicio nombrado: %q", resp)
	}
}
