package core

import (
	"context"
	"testing"
	"time"
)

// H: la ausencia del proceso solo es «terminó» si antes
// se la vio trabajar; nunca vista es otro desenlace, y el
// ciclo no lo confunde con un cierre.
func TestVigilarManoDistingue(t *testing.T) {
	guion := func(respuestas ...bool) func(context.Context) (bool, error) {
		i := 0
		return func(context.Context) (bool, error) {
			if i >= len(respuestas) {
				return respuestas[len(respuestas)-1], nil
			}
			r := respuestas[i]
			i++
			return r, nil
		}
	}
	if r := vigilarMano(context.Background(), guion(false), time.Millisecond, 20*time.Millisecond, time.Millisecond, time.Second); r != manoNoVista {
		t.Fatalf("nunca vista debió ser manoNoVista: %v", r)
	}
	if r := vigilarMano(context.Background(), guion(true, true, false), time.Millisecond, time.Second, time.Millisecond, time.Second); r != manoTerminada {
		t.Fatalf("vista y parada debió ser manoTerminada: %v", r)
	}
	if r := vigilarMano(context.Background(), guion(true), time.Millisecond, time.Second, time.Millisecond, 20*time.Millisecond); r != manoSinCerrar {
		t.Fatalf("siempre corriendo debió ser manoSinCerrar: %v", r)
	}
}
