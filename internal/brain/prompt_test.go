package brain

import (
	"strings"
	"testing"
)

func arenaDePrueba() Presupuesto {
	return Presupuesto{
		VentanaTotal: 4096,
		Reserva:      896,
		Regiones: map[string]int{
			RegionIdentidad:    384,
			RegionTarea:        192,
			RegionMemoria:      1280,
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
	limite := 4096 - 896    // ventana menos la reserva intocable
	if total > limite+400 { // margen por los encabezados de sección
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
