package communication

import (
	"fmt"
	"strings"
	"testing"
)

// Bajas familia 5: el aviso de pérdida prometido en la cabecera
// del Difusor («se pierde con aviso en la siguiente entrega,
// nunca en silencio») tiene que llegar al suscriptor que perdió,
// antes del siguiente evento, y solo a él.
func TestPerdidaSeAvisaEnLaSiguienteEntrega(t *testing.T) {
	d := NuevoDifusor()
	lento := d.Suscribir()
	rapido := d.Suscribir()
	defer d.Desuscribir(lento)
	defer d.Desuscribir(rapido)

	// Llenar el colchón del lento (32) y perder uno más; el
	// rápido vacía el suyo en cada entrega y no pierde nada.
	for i := 1; i <= 33; i++ {
		d.Publicar(Evento{Tipo: "alerta", Titulo: fmt.Sprintf("evento-%d", i)})
		select {
		case <-rapido:
		default:
			t.Fatalf("el rápido debió recibir el evento %d", i)
		}
	}
	if d.Perdidos() != 1 {
		t.Fatalf("perdidos = %d, quiero 1", d.Perdidos())
	}
	// El lento vacía su canal y llega la siguiente entrega.
	for len(lento) > 0 {
		<-lento
	}
	d.Publicar(Evento{Tipo: "alerta", Titulo: "siguiente"})

	primero := <-lento
	if primero.Tipo != "sistema" || !strings.Contains(primero.Detalle, "1") ||
		!strings.Contains(strings.ToLower(primero.Titulo+primero.Detalle), "perd") {
		t.Fatalf("la siguiente entrega al lento debió abrir con el aviso de pérdida: %+v", primero)
	}
	segundo := <-lento
	if segundo.Titulo != "siguiente" {
		t.Fatalf("tras el aviso debió llegar el evento: %+v", segundo)
	}
	// Al rápido, que no perdió nada, solo le llega el evento.
	if e := <-rapido; e.Titulo != "siguiente" {
		t.Fatalf("el rápido no debió recibir aviso de pérdida ajena: %+v", e)
	}
	if len(rapido) != 0 {
		t.Fatalf("al rápido le sobran entregas: %d", len(rapido))
	}
}
