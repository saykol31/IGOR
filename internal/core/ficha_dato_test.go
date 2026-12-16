package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

func TestNumerosFieles(t *testing.T) {
	ficha := "- jellyfin: activo\n119 sin leer, 3 importantes"
	if !numerosFieles("Jellyfin está activo; hay 119 sin leer y 3 importantes.", ficha, "¿cómo está?") {
		t.Fatal("números de la ficha deben pasar")
	}
	if numerosFieles("Hay 120 sin leer.", ficha, "¿cuántos?") {
		t.Fatal("número inventado debe caer")
	}
	if !numerosFieles("Jellyfin está activo.", ficha, "¿cómo está Jellyfin?") {
		t.Fatal("omitir números está permitido")
	}
}

func TestFichaComoDato(t *testing.T) {
	f := fichaComoDato("tablero", "- jellyfin: activo", time.Date(2026, 12, 14, 19, 5, 0, 0, time.Local))
	for _, quiero := range []string{"fuente: tablero", "2026-12-14 19:05", "sin redondear", "- jellyfin: activo"} {
		if !strings.Contains(f, quiero) {
			t.Fatalf("falta %q en %q", quiero, f)
		}
	}
}

func TestPreguntaEstadoMaquina(t *testing.T) {
	for _, q := range []string{"¿la legion está corriendo o está caída?", "¿cómo está el servidor?", "dime el estado de la legion"} {
		if !preguntaEstadoMaquina(q) {
			t.Fatalf("debe ser estado de máquina: %q", q)
		}
	}
	for _, q := range []string{"¿cuál es la ip de la legion?", "borra ese archivo de la legion", "¿cómo está jellyfin?"} {
		if preguntaEstadoMaquina(q) {
			t.Fatalf("no debe ser estado de máquina: %q", q)
		}
	}
}

// Todos los números, con la coma decimal normalizada.
func TestNumerosDeTodos(t *testing.T) {
	nums := numerosDe("307 en total, 137 sin leer, 27,002 kWh y 3 importantes")
	for _, quiero := range []string{"307", "137", "27.002", "3"} {
		if !nums[quiero] {
			t.Errorf("falta %q en %v", quiero, nums)
		}
	}
	if len(nums) != 4 {
		t.Errorf("números=%v, quiero 4", nums)
	}
}

// Copia cruda: igualdad, arranque largo y el borde de 80.
func TestEsCopiaCrudaBordes(t *testing.T) {
	if !esCopiaCruda("  parte tal cual ", "parte tal cual") {
		t.Error("la ficha tal cual es copia cruda")
	}
	if esCopiaCruda("otra respuesta", "parte tal cual") {
		t.Error("una respuesta distinta no es copia")
	}
	ochenta := strings.Repeat("a", 80)
	if esCopiaCruda("dijo: "+ochenta, ochenta) {
		t.Error("con 80 exactos el arranque no cuenta como copia larga")
	}
	ochentaYUno := strings.Repeat("b", 81)
	if !esCopiaCruda("dijo: "+ochentaYUno, ochentaYUno) {
		t.Error("con más de 80 el arranque literal es copia cruda")
	}
}

func coordinadorFichaDato(t *testing.T, conParte bool) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	if conParte {
		if err := mem.FijarEstado(context.Background(), "correo",
			"Correo: 307 en total, 137 sin leer."); err != nil {
			t.Fatal(err)
		}
		if err := mem.FijarEstado(context.Background(), "multimedia",
			"Multimedia: 850 películas."); err != nil {
			t.Fatal(err)
		}
	}
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.servicios",
		DescripcionH: "sustituto de prueba",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "- jellyfin: activo — responde"}, nil
		},
	})
	bitacora := BitacoraEnMemoria(nil)
	return &Coordinador{
		log:     bitacora,
		memoria: mem,
		cerebro: &cerebroCapturador{},
		ejecutor: planner.NuevoEjecutor(registro,
			security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()),
			mem, bitacora),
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
}

// La puerta de la ficha-dato, cláusula a cláusula.
func TestRutaFichaDatoClausulas(t *testing.T) {
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: contrato.QuienEsequiel}
	conParte := coordinadorFichaDato(t, true)
	sinParte := coordinadorFichaDato(t, false)
	casos := []struct {
		c          *Coordinador
		texto      string
		intercepta bool
	}{
		// Confianza baja del mini: no intercepta aunque haya ficha.
		{conParte, "hola jellyfin", false},
		// Doctrina sin ficha y sin robo medular: camino de siempre.
		{sinParte, "explícame qué es un compilador", false},
		// Doctrina sin ficha pero con robo medular: motor-solo.
		{sinParte, "¿Puede Jellyfin borrar una biblioteca sin aprobación?", true},
		// Doctrina con ficha conocida: la ficha manda.
		{conParte, "¿Puede Jellyfin borrar una biblioteca sin aprobación?", true},
		// Parte-estado sin ficha: no intercepta.
		{sinParte, "¿cuántos correos tengo?", false},
		// Parte-estado con ficha: motor-con-ficha.
		{conParte, "¿cuántos correos tengo?", true},
	}
	for _, caso := range casos {
		resp, ok := caso.c.rutaFichaDato(ctx, pet, 0, caso.texto,
			strings.ToLower(caso.texto))
		if ok != caso.intercepta {
			t.Errorf("%q: intercepta=%v resp=%q, quiero %v",
				caso.texto, ok, resp, caso.intercepta)
		}
		if ok && resp != "Son las tres." {
			t.Errorf("%q: resp=%q, quiero la voz del motor", caso.texto, resp)
		}
	}
}
