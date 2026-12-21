package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/tools/remote"
)

// La cirugía del reloj para la corriente (2026-12-05):
// el consumo se responde del parte vigente, por la
// médula; el parte se refresca en cada lectura trayendo
// el CSV por el brazo; y sin parte, la verdad de script.

const parteConsumoPrueba = "Consumo de la corriente, según el CSV que la cadena alimenta en la Legion y el brazo trae al preguntar.\n- Último día registrado: el 4/12/2026, con 27,002 kWh.\n- Ayer (4/12/2026): 27,002 kWh.\n- En lo que va del ciclo (desde el 16/11/2026): 130,02 kWh en 4 días."

// Rebanada 3 (2026-12-14): parte-estado sube como
// ficha-dato; el motor lo dice y los números no se
// reescriben (si inventa uno, cae la ficha cruda).
func TestParteConsumoRespondeConFichaDato(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	if err := mem.FijarEstado(context.Background(), "consumo", parteConsumoPrueba); err != nil {
		t.Fatal(err)
	}
	falso := &cerebroCapturador{}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		log:            BitacoraEnMemoria(nil),
		cerebro:        falso,
	}
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuánto se consumió ayer de electricidad?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("con motor, responde el motor desde la ficha: %q", resp)
	}
	if !strings.Contains(falso.sistema, "27,002 kWh") {
		t.Fatalf("la ficha del consumo con su número exacto debe subir al motor: %q", falso.sistema)
	}
}

func TestSinParteConsumoVerdadDeScript(t *testing.T) {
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
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuánto se ha consumido de corriente?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Aún no hay un parte vigente del consumo") {
		t.Fatalf("sin parte, la verdad de script: %q", resp)
	}
}

func TestPreguntaDeConsumo(t *testing.T) {
	sí := []string{
		"¿cuánto se consumió ayer de electricidad?",
		"¿cuánto se ha consumido?",
		"¿cuánto se consumió de corriente este ciclo?",
		"¿cuál es el consumo de luz de ayer?",
		"¿cuántos kwh se consumieron ayer?",
		"¿cuánto se gasto de corriente ayer?",
		"¿cuánto gasté de luz este ciclo?",
		"medio de consumo diario cuál es el promedio",
		"cuál es el promedio de consumo diario",
		"promedio diario del consumo hasta ahora",
		"cuál es la proyección de consumo",
		"proyeccion del consumo al final del ciclo",
		"¿cuánto se gastó de electricidad?",
	}
	no := []string{
		"¿cuánto cuesta el servidor?",
		"¿cuántas películas hay en jellyfin?",
		"¿qué hora es?",
		"¿cómo está la red?",
		"¿cuánto espacio queda en el disco?",
		"¿cuánto gasté en el servidor nuevo?",
		"¿cuánto se gastó ayer en el mercado?",
	}
	for _, p := range sí {
		if !preguntaDeConsumo(p) {
			t.Fatalf("debería ser del consumo: %q", p)
		}
	}
	for _, p := range no {
		if preguntaDeConsumo(p) {
			t.Fatalf("no debería ser del consumo: %q", p)
		}
	}
}

func TestProcesarConsumoRefrescaDesdeElBrazo(t *testing.T) {
	dir := t.TempDir()
	csv := "'1008901017166249734100,11/16/2026,11/16/2026 09:00:00,98030.0,98060.0,30.000\n" +
		"'1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002\n"
	if err := os.WriteFile(filepath.Join(dir, remote.NombreDatosCorriente), []byte(csv), 0o644); err != nil {
		t.Fatal(err)
	}
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	if err := mem.FijarEstado(context.Background(), "consumo", "parte rancio"); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
		log:            BitacoraEnMemoria(nil),
		brazo:          &remote.Brazo{Local: true, DirInstantaneas: dir},
	}
	parte, err := c.estadoDeConsumo(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Último día registrado: el 4/12/2026, con 27,002 kWh") ||
		!strings.Contains(parte, "57,00 kWh en 2 días") ||
		strings.Contains(parte, "rancio") {
		t.Fatalf("la lectura debe refrescar el parte con el CSV del brazo: %q", parte)
	}
}
