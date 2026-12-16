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

// La cirugía del reloj para la red (2026-12-05): la
// presencia en la red se responde del parte vigente del
// censo, por la médula; el parte se refresca en cada
// lectura con el censo más nuevo del brazo; y sin
// parte, la verdad de script.

func coordinadorConParteCenso(t *testing.T, cerebro *cerebroCapturador) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	if err := mem.FijarEstado(context.Background(), "censo",
		"Censo de red del 2026-12-05T20:45:01-06:00 tomado en omv (192.168.1.72, interfaz enp8s0).\n- Red barrida: 192.168.1.0/24.\n- Dispositivos que respondieron: 2.\n- 192.168.1.65 — MAC 38:87:d5:5b:6f:cb — Surface (REACHABLE)"); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		log:            BitacoraEnMemoria(nil),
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

// Rebanada 3 (2026-12-14): con motor presente el parte
// sube como ficha-dato y el motor lo dice; la médula ya
// no lo enseña crudo. El capturador contesta «Son las
// tres.»: lo que se amarra es que la ficha medida (con
// su número exacto) llegó al motor.
func TestParteCensoRespondeConFichaDato(t *testing.T) {
	falso := &cerebroCapturador{}
	c := coordinadorConParteCenso(t, falso)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿qué equipos están inactivos en la red?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("con motor, responde el motor desde la ficha: %q", resp)
	}
	if !strings.Contains(falso.sistema, "Dispositivos que respondieron: 2") {
		t.Fatalf("la ficha del censo con su número exacto debe subir al motor: %q", falso.sistema)
	}
}

func TestSinParteCensoVerdadDeScript(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		log:            BitacoraEnMemoria(nil),
	}
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántos dispositivos hay conectados?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Aún no hay un parte vigente del censo de red") {
		t.Fatalf("sin parte, la verdad de script: %q", resp)
	}
}

func TestPreguntaDeCenso(t *testing.T) {
	sí := []string{
		"¿qué equipos están inactivos en la red?",
		"¿quién está conectado a la red?",
		"¿cuántos dispositivos hay conectados?",
		"¿qué dispositivos respondieron en el último censo?",
		"¿hay algún equipo apagado en la red?",
	}
	no := []string{
		"¿cómo está jellyfin?",
		"¿cuántas películas hay en jellyfin?",
		"¿qué hora es?",
		"¿cómo está la red?",
		"¿está el equipo de jellyfin activo?",
	}
	for _, p := range sí {
		if !preguntaDeCenso(p) {
			t.Fatalf("debería ser del censo: %q", p)
		}
	}
	for _, p := range no {
		if preguntaDeCenso(p) {
			t.Fatalf("no debería ser del censo: %q", p)
		}
	}
}

func TestProcesarCensoRefrescaConElMasNuevo(t *testing.T) {
	dir := t.TempDir()
	escribir := func(nombre string, censo contrato.CensoRed) {
		datos, err := json.Marshal(censo)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("censo-20261205-124435.json", contrato.CensoRed{
		Fecha: "2026-12-05T12:44:35-06:00", Maquina: "omv", Interfaz: "enp8s0",
		Red: "192.168.1.0/24", Propia: "192.168.1.72", Total: 1,
		Dispositivos: []contrato.DispositivoRed{
			{IP: "192.168.1.65", MAC: "38:87:d5:5b:6f:cb", Nombre: "Surface", Estado: "REACHABLE"},
		},
	})
	escribir("censo-20261205-204501.json", contrato.CensoRed{
		Fecha: "2026-12-05T20:45:01-06:00", Maquina: "omv", Interfaz: "enp8s0",
		Red: "192.168.1.0/24", Propia: "192.168.1.72", Total: 2,
		Dispositivos: []contrato.DispositivoRed{
			{IP: "192.168.1.65", MAC: "38:87:d5:5b:6f:cb", Nombre: "Surface", Estado: "REACHABLE"},
			{IP: "192.168.1.69", MAC: "40:53:8c:36:0e:fb", Nombre: "LG", Estado: "REACHABLE"},
		},
	})
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	// Un parte rancio sembrado: la lectura debe pisarlo.
	if err := mem.FijarEstado(context.Background(), "censo", "parte rancio del mediodía"); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		log:            BitacoraEnMemoria(nil),
		brazo:          &remote.Brazo{Local: true, DirInstantaneas: dir},
	}
	parte, err := c.estadoDeCenso(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Dispositivos que respondieron: 2") ||
		!strings.Contains(parte, "2026-12-05T20:45:01-06:00") ||
		strings.Contains(parte, "rancio") {
		t.Fatalf("la lectura debe refrescar el parte con el censo más nuevo: %q", parte)
	}
}
