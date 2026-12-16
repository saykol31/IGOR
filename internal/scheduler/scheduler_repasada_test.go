package scheduler

import (
	"context"
	"path/filepath"
	"testing"
	"time"
)

// Alta 21: si la deuda no se pudo persistir, el segundo tic no
// debe tratarla como deuda vieja y encolar sin red durable.
func TestDeudaNoPersistidaNoEncolaAlSegundoTic(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "no-existe", "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	p := NuevoPlanificadorConEstado(cola, vigilias, nil, ruta)
	ahora := time.Now()
	proximas := []time.Time{ahora.Add(-time.Hour), ahora.Add(24 * time.Hour)}
	debidas := map[string]string{}
	p.disparar(context.Background(), vigilias[0], proximas, debidas, 0, ahora)
	p.disparar(context.Background(), vigilias[0], proximas, debidas, 0, ahora.Add(time.Minute))
	if n := pendientes(t, almacen); n != 0 {
		t.Fatalf("sin deuda durable no debió encolarse ni al segundo tic: %d", n)
	}
	if _, ok := debidas[vigilias[0].Nombre]; ok {
		t.Fatalf("la deuda no persistida no debe quedar en memoria como si valiera: %v", debidas)
	}
}
