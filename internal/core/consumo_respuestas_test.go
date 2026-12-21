package core

import (
	"strings"
	"testing"
)

const parteConsumoNatural = "- Último día registrado: el 19/12/2026, con 36,037 kWh.\n- Ayer (19/12/2026): 36,037 kWh.\n- En lo que va del ciclo (del 16/12/2026 al 14/1/2027): 146,35 kWh en 4 días.\n- Promedio diario del ciclo: 36,59 kWh/día (146,35 ÷ 4 días).\n- Proyección al cierre del ciclo: 1097,62 kWh (36,59 kWh/día × 30 días de ventana; quedan 26 días restantes).\n- Ajuste de proyección: sin ajuste por ahora (entre 1050 y 1100 kWh)."

func TestRespuestaConsumoSeparada(t *testing.T) {
	casos := []struct{ pregunta, quiere, noQuiere string }{
		{"cuánto se ha consumido de corriente", "36,037 kWh", "146,35"},
		{"eso de qué día es", "19/12/2026", "36,037"},
		{"cuánto se ha consumido hasta ahora de corriente", "146,35 kWh", "1097,62"},
		{"cuál es la proyección de gasto de corriente en este ciclo", "Proyección al cierre del ciclo: 1097,62 kWh", "146,35"},
		{"cómo vamos de consumo de corriente", "sin ajuste", "1097,62"},
		{"cuál es el promedio de consumo diario", "36,59 kWh", "1097,62"},
	}
	for _, c := range casos {
		r := respuestaConsumo(c.pregunta, parteConsumoNatural)
		if !strings.Contains(r, c.quiere) || strings.Contains(r, c.noQuiere) || strings.Contains(r, "CSV") || strings.Contains(r, "Filas") {
			t.Fatalf("%q -> %q, quiere %q sin %q", c.pregunta, r, c.quiere, c.noQuiere)
		}
	}
}
