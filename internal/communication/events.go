// Los eventos del flujo 2: cuando Igor llama, nace aquí.
package communication

import (
	"sync"
	"time"

	"igor/internal/monitor"
)

// Evento es un aviso de Igor hacia fuera: una alerta, un trabajo
// terminado, una instantánea procesada. El flujo 2 no espera a
// que pregunten: Igor llama.
type Evento struct {
	Tipo    string    `json:"tipo"` // alerta | trabajo | instantanea | sistema | acuse
	Titulo  string    `json:"titulo"`
	Detalle string    `json:"detalle"`
	Nivel   int       `json:"nivel,omitempty"`
	Cuando  time.Time `json:"cuando"`
}

// Difusor reparte eventos a los suscriptores (la conexión abierta
// de la API, la consola). Un suscriptor lento no frena a Igor:
// su canal tiene colchón y lo que no cabe se pierde con aviso en
// la siguiente entrega, nunca en silencio — el hueco se registra.
type Difusor struct {
	mu           sync.Mutex
	suscriptores map[chan Evento]struct{}
	perdidos     int
}

// NuevoDifusor crea el difusor de eventos.
func NuevoDifusor() *Difusor {
	return &Difusor{suscriptores: map[chan Evento]struct{}{}}
}

// Suscribir abre un canal de eventos para un cliente.
func (d *Difusor) Suscribir() chan Evento {
	ch := make(chan Evento, 32)
	d.mu.Lock()
	d.suscriptores[ch] = struct{}{}
	d.mu.Unlock()
	return ch
}

// Desuscribir cierra el canal de un cliente.
func (d *Difusor) Desuscribir(ch chan Evento) {
	d.mu.Lock()
	if _, ok := d.suscriptores[ch]; ok {
		delete(d.suscriptores, ch)
		close(ch)
	}
	d.mu.Unlock()
}

// Publicar reparte un evento a todos los suscriptores.
func (d *Difusor) Publicar(e Evento) {
	if e.Cuando.IsZero() {
		e.Cuando = time.Now()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	for ch := range d.suscriptores {
		select {
		case ch <- e:
		default:
			d.perdidos++
		}
	}
}

// Avisar adapta el difusor al Avisador del monitor: una alerta
// detectada se convierte en evento saliente.
func (d *Difusor) Avisar(a monitor.Alerta) {
	d.Publicar(Evento{
		Tipo: "alerta", Titulo: a.Titulo, Detalle: a.Detalle, Nivel: int(a.Nivel),
	})
}

// Perdidos cuenta los eventos que no cupieron en algún canal.
func (d *Difusor) Perdidos() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.perdidos
}
