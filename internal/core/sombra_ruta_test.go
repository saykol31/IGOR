package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSombraAnotaSinCambiarNada(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sombra.jsonl")
	t.Setenv("IGOR_SOMBRA_RUTA", ruta)
	c := &Coordinador{}
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel}, "¿Puede Jellyfin borrar una biblioteca sin aprobación?")
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel}, "¿Cómo está Jellyfin?")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lineas) != 2 {
		t.Fatalf("asientos=%d: %s", len(lineas), b)
	}
	if !strings.Contains(lineas[0], `"clase":"pregunta-doctrina"`) ||
		!strings.Contains(lineas[0], `"ruta_habria_con_motor":"motor-solo"`) {
		t.Errorf("doctrina mal anotada: %s", lineas[0])
	}
	if !strings.Contains(lineas[1], `"clase":"parte-estado"`) ||
		!strings.Contains(lineas[1], `"ruta_habria_con_motor":"motor-con-ficha"`) {
		t.Errorf("parte mal anotado: %s", lineas[1])
	}
}

func TestSombraRutaReal(t *testing.T) {
	if r := rutaRealAproximada(Peticion{Canal: "api", Quien: QuienEsequiel}, "¿Cómo está Jellyfin?", "¿cómo está jellyfin?"); r != "reflejo-medular" {
		t.Errorf("jellyfin hoy: %s", r)
	}
	if r := rutaRealAproximada(Peticion{Canal: "api", Quien: QuienEsequiel}, "Cuéntame un chiste", "cuéntame un chiste"); r != "motor" {
		t.Errorf("chiste hoy: %s", r)
	}
}

// Cada predicado medular por separado manda a reflejo; lo
// que no dispara ninguno va al motor.
func TestSombraRutaRealCadaPredicado(t *testing.T) {
	reflejo := []string{
		"revisa eso", "revisión de eso", "estado de la casa",
		"cómo está la casa", "como esta la casa",
		"¿cuántas fotos hay?",
		"¿cuántas películas hay en jellyfin?",
		"¿cuántas películas hay en multimedia?",
		"¿hay actualizaciones pendientes?",
		"¿cuántos correos tengo?",
		"salida ip de qbittorrent",
		"¿qué equipos están inactivos en la red?",
		"consumo de corriente",
		"correo parte diario", "correo remitente", "correo asunto",
		"correo lista", "correo últimos", "correo ultimos",
		"¿cómo está jellyfin?",
		"estado de la legion",
	}
	for _, texto := range reflejo {
		if r := rutaRealAproximada(Peticion{Canal: "api", Quien: QuienEsequiel}, texto, strings.ToLower(texto)); r != "reflejo-medular" {
			t.Errorf("%q: ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	motor := []string{
		"cuéntame un chiste",
		"correo",
		"lista eso",
		"¿cuál es la ip de jellyfin?",
		"¿cuál es la ip de la legion?",
		"explícame qué es un compilador",
	}
	for _, texto := range motor {
		if r := rutaRealAproximada(Peticion{Canal: "api", Quien: QuienEsequiel}, texto, strings.ToLower(texto)); r != "motor" {
			t.Errorf("%q: ruta=%q, quiero motor", texto, r)
		}
	}
}

// Robo en sombra: cada cláusula de la definición por separado.
func TestSombraRoboClausulas(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sombra.jsonl")
	t.Setenv("IGOR_SOMBRA_RUTA", ruta)
	c := &Coordinador{}
	preguntas := []string{
		// Doctrina robada por reflejo: robo en sombra y mini.
		"¿Puede Jellyfin borrar una biblioteca sin aprobación?",
		// Doctrina que va al motor: no hay robo.
		"explícame qué es un compilador",
		// Parte-estado por reflejo: no es robo, es su ruta.
		"¿cuántos correos tengo?",
	}
	for _, p := range preguntas {
		c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel}, p)
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lineas) != len(preguntas) {
		t.Fatalf("asientos=%d: %s", len(lineas), b)
	}
	quiero := []struct{ robo, roboMini bool }{
		{true, true}, {false, false}, {false, false},
	}
	for i, linea := range lineas {
		var asiento asientoSombra
		if err := json.Unmarshal([]byte(linea), &asiento); err != nil {
			t.Fatal(err)
		}
		if asiento.RoboSombra != quiero[i].robo || asiento.RoboMini != quiero[i].roboMini {
			t.Errorf("%q: robo=%v roboMini=%v, quiero %v/%v (%s)",
				preguntas[i], asiento.RoboSombra, asiento.RoboMini,
				quiero[i].robo, quiero[i].roboMini, linea)
		}
	}
}
