package tools

import (
	"math"
	"testing"
)

// Repasada (medias, herramientas): un argumento entero que llega
// como float64 no-entero o no-finito no se trunca en silencio:
// la validación lo rechaza con nombre.
func TestValidarEnteroRechazaNoEnteros(t *testing.T) {
	esquema := []ArgumentoSpec{{Nombre: "limite", Tipo: ArgEntero}}
	for _, v := range []any{1.9, -0.5, math.NaN(), math.Inf(1), math.Inf(-1), 1e30} {
		if err := (Argumentos{"limite": v}).Validar(esquema); err == nil {
			t.Errorf("Validar aceptó %v como entero", v)
		}
	}
	for _, v := range []any{2.0, -3.0, 0.0, 7, int64(9)} {
		if err := (Argumentos{"limite": v}).Validar(esquema); err != nil {
			t.Errorf("Validar rechazó %v, que sí es entero: %v", v, err)
		}
	}
}

// Repasada: Entero tampoco trunca: lo no-entero o no-finito vale
// 0 (ausente), no el entero de al lado.
func TestEnteroNoTrunca(t *testing.T) {
	for _, v := range []any{1.9, -1.9, math.NaN(), math.Inf(1), math.Inf(-1), 1e30} {
		if got := (Argumentos{"n": v}).Entero("n"); got != 0 {
			t.Errorf("Entero(%v) = %d, debió ser 0 sin truncar", v, got)
		}
	}
	if got := (Argumentos{"n": 3.0}).Entero("n"); got != 3 {
		t.Errorf("Entero(3.0) = %d, debió ser 3", got)
	}
}
