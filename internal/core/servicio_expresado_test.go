package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

// La respuesta específica (fallo del 2026-12-04): un
// servicio nombrado se lee con la mano cerrada, pero lo
// expresa el cerebro desde su línea como observación — el
// resto del tablero no entra en la ventana — y una pregunta
// de dato (la IP) no pasa por la ruta de servicios.

func coordinadorConTablero(t *testing.T, cerebro *cerebroCapturador, llamadas *int) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.servicios",
		DescripcionH: "sustituto de prueba",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			*llamadas++
			return tools.Resultado{Texto: "- jellyfin: activo — responde\n- qbittorrent: activo — túnel en pie"}, nil
		},
	})
	bitacora := BitacoraEnMemoria(nil)
	c := &Coordinador{
		log:            bitacora,
		memoria:        mem,
		ejecutor:       planner.NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), mem, bitacora),
		conversaciones: map[string]int64{},
		identidad:      "Soy Igor.",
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

func TestServicioNombradoSeExpresaConElCerebro(t *testing.T) {
	llamadas := 0
	falso := &cerebroCapturador{}
	c := coordinadorConTablero(t, falso, &llamadas)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cómo está qbittorrent?")
	if err != nil {
		t.Fatal(err)
	}
	if llamadas != 1 {
		t.Fatalf("la mano cerrada debió leer el tablero una vez; lo hizo %d", llamadas)
	}
	if resp != "Son las tres." {
		t.Fatalf("la respuesta debe ser la voz del cerebro, no el informe: %q", resp)
	}
	if !strings.Contains(falso.sistema, "- qbittorrent: activo") {
		t.Errorf("la línea de qbittorrent debe entrar como observación:\n%s", falso.sistema)
	}
	if strings.Contains(falso.sistema, "jellyfin") {
		t.Errorf("el resto del tablero no debe entrar en la ventana:\n%s", falso.sistema)
	}
}

func TestPreguntaDeDatoNoPasaPorServicios(t *testing.T) {
	llamadas := 0
	falso := &cerebroCapturador{}
	c := coordinadorConTablero(t, falso, &llamadas)
	if _, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuál es la ip de immich?"); err != nil {
		t.Fatal(err)
	}
	if llamadas != 0 {
		t.Fatalf("una pregunta de dato va a la memoria, no al tablero (llamadas: %d)", llamadas)
	}
}

func TestServicioNombradoClasifica(t *testing.T) {
	if clave, ok := servicioNombrado("¿cómo está el cerebro?"); !ok || clave != "llama" {
		t.Errorf("cerebro debe clasificar como llama: %q %v", clave, ok)
	}
	if _, ok := servicioNombrado("¿cómo está la legion?"); ok {
		t.Error("la legion es el lugar, no un servicio")
	}
	if _, ok := servicioNombrado("¿cómo están jellyfin e immich?"); ok {
		t.Error("dos servicios nombrados no son uno en concreto")
	}
}
