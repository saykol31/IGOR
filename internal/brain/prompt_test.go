package brain

import (
	"strings"
	"testing"
)

func arenaDePrueba() Presupuesto {
	return Presupuesto{
		VentanaTotal: 4096,
		Reserva:      256,
		Regiones: map[string]int{
			RegionIdentidad:    384,
			RegionTarea:        192,
			RegionMemoria:      1920,
			RegionObservacion:  768,
			RegionConversacion: 384,
			RegionContingencia: 192,
		},
	}
}

func TestEstimarTokens(t *testing.T) {
	if EstimarTokens("") != 0 {
		t.Fatal("el texto vacío debe estimar 0")
	}
	if got := EstimarTokens(strings.Repeat("a", 35)); got != 10 {
		t.Fatalf("35 caracteres ≈ 10 tokens, salió %d", got)
	}
}

// B-02: el estimador se calibra con las muestras reales: nace
// en 3,5 y la primera muestra manda; las vacías no lo mueven.
func TestEstimarTokensSeCalibra(t *testing.T) {
	factorCalibrado.Store(0)
	defer factorCalibrado.Store(0)
	if got := EstimarTokens(strings.Repeat("a", 350)); got != 100 {
		t.Fatalf("sin calibrar, el factor es 3,5: %d", got)
	}
	CalibrarTokens(4000, 1000) // muestra real: 4 caracteres por token
	if got := EstimarTokens(strings.Repeat("a", 400)); got != 100 {
		t.Fatalf("con el factor en 4, 400 caracteres son 100 tokens: %d", got)
	}
	CalibrarTokens(0, 100)
	CalibrarTokens(100, 0)
	if got := EstimarTokens(strings.Repeat("a", 400)); got != 100 {
		t.Fatalf("las muestras vacías no deben mover el factor: %d", got)
	}
}

// B-01: con resumidor, lo que no cabe entra RESUMIDO, sin la
// marca de recorte; el resumen es lo que la región guarda.
func TestEnsamblarResumeEnVezDeRecortar(t *testing.T) {
	arena := arenaDePrueba()
	arena.Resumidor = func(texto string, techo int) string {
		return "resumen fiel de la observación"
	}
	grande := strings.Repeat("palabra ", 2000) // no cabe en su región (768)
	sistema, _ := arena.Ensamblar(Partes{
		Identidad:   "Igor",
		Tarea:       "¿cómo está la casa?",
		Observacion: grande,
	})
	if !strings.Contains(sistema, "resumen fiel de la observación") {
		t.Fatal("la observación debía entrar resumida")
	}
	if strings.Contains(sistema, "[recortado") {
		t.Fatal("con resumidor no debe aparecer la marca de recorte")
	}
}

// B-03: el mensaje actual entra UNA vez: la historia lo trae
// (se anotó antes de pensar) y la tarea lo repite; la arena
// lo deja solo en la tarea.
func TestEnsamblarNoDuplicaElMensajeActual(t *testing.T) {
	arena := arenaDePrueba()
	_, mensajes := arena.Ensamblar(Partes{
		Identidad: "Igor",
		Tarea:     "¿y las fotos?",
		Conversacion: []Mensaje{
			{Papel: "user", Contenido: "hola"},
			{Papel: "assistant", Contenido: "hola, ¿qué tal?"},
			{Papel: "user", Contenido: "¿y las fotos?"},
		},
	})
	conteo := 0
	for _, m := range mensajes {
		if m.Contenido == "¿y las fotos?" {
			conteo++
		}
	}
	if conteo != 1 {
		t.Fatalf("el mensaje actual debía entrar una sola vez: %d", conteo)
	}
}

func TestEnsamblarRecortaPorRegion(t *testing.T) {
	enorme := strings.Repeat("palabra de la casa. ", 400) // ~2.285 tokens estimados
	sistema, mensajes := arenaDePrueba().Ensamblar(Partes{
		Identidad:   enorme,
		Memoria:     enorme,
		Observacion: enorme,
		Tarea:       "¿Cómo está la casa?",
	})
	if !strings.Contains(sistema, "[recortado") {
		t.Fatal("una región que desborda debe cortarse y declararse")
	}
	total := EstimarTokens(sistema)
	for _, m := range mensajes {
		total += EstimarTokens(m.Contenido)
	}
	limite := 4096 - 256 - 192 // ventana menos reserva y contingencia
	if total > limite {
		t.Fatalf("la arena desbordó: %d tokens contra un límite de %d", total, limite)
	}
}

func TestEnsamblarConservaLaTarea(t *testing.T) {
	_, mensajes := arenaDePrueba().Ensamblar(Partes{
		Identidad: "Eres Igor.",
		Tarea:     "Revisa el disco.",
	})
	if len(mensajes) != 1 || mensajes[0].Contenido != "Revisa el disco." {
		t.Fatalf("la tarea debe llegar como último mensaje: %+v", mensajes)
	}
}

// R-7: un mensaje único mayor que su región se recorta con
// marca; no entra entero en silencio.
func TestMensajeUnicoMayorQueSuRegion(t *testing.T) {
	enorme := strings.Repeat("palabra de la casa. ", 400)
	_, mensajes := arenaDePrueba().Ensamblar(Partes{
		Identidad:    "Eres Igor.",
		Conversacion: []Mensaje{{Papel: "user", Contenido: enorme}},
	})
	if len(mensajes) != 1 {
		t.Fatalf("el mensaje recortado entra, no desaparece: %+v", mensajes)
	}
	if !strings.Contains(mensajes[0].Contenido, "[recortado") {
		t.Fatal("el recorte de un mensaje único debe declararse")
	}
	if got := EstimarTokens(mensajes[0].Contenido); got > 384+20 {
		t.Fatalf("el mensaje debe quedar acotado a su región: %d tokens", got)
	}
}

// R-7: una arena mal configurada (techos que suman más que la
// ventana) se reparte a proporción y la ventana valida el
// conjunto: el total cabe en lo disponible y la tarea se queda.
func TestArenaMalConfiguradaSeReparte(t *testing.T) {
	arena := Presupuesto{
		VentanaTotal: 1000,
		Reserva:      100,
		Regiones: map[string]int{
			RegionIdentidad:    900,
			RegionTarea:        900,
			RegionMemoria:      900,
			RegionObservacion:  900,
			RegionConversacion: 900,
			RegionContingencia: 100,
		},
	}
	enorme := strings.Repeat("palabra de la casa. ", 400)
	sistema, mensajes := arena.Ensamblar(Partes{
		Identidad:    enorme,
		Memoria:      enorme,
		Observacion:  enorme,
		Tarea:        enorme,
		Conversacion: []Mensaje{{Papel: "user", Contenido: enorme}},
	})
	total := EstimarTokens(sistema)
	for _, m := range mensajes {
		total += EstimarTokens(m.Contenido)
	}
	if total > 800 {
		t.Fatalf("la ventana manda: %d tokens contra 800 disponibles", total)
	}
	if len(mensajes) == 0 || !strings.Contains(mensajes[len(mensajes)-1].Contenido, "palabra") {
		t.Fatalf("la tarea nunca se suelta: %+v", mensajes)
	}
}
