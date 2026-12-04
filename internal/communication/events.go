// Los eventos del flujo 2: cuando Igor llama, nace aquí.
package communication

import (
	"sync"
	"time"

	"igor/internal/monitor"
)

// Evento es un aviso de Igor hacia fuera: una alerta, un trabajo
// terminado, una instantánea procesada. El flujo 2 no espera a
// que pregunten: Igor llama. El ID lo asigna la outbox al
// persistir el evento (sin outbox, queda en cero); TrabajoID y
// PeticionID atan el evento a su trabajo o a su petición, para
// correlacionar sin contadores.
type Evento struct {
	ID         int64     `json:"id,omitempty"`
	TrabajoID  int64     `json:"trabajo_id,omitempty"`
	PeticionID string    `json:"peticion_id,omitempty"`
	Tipo       string    `json:"tipo"` // alerta | trabajo | instantanea | sistema | acuse
	Titulo     string    `json:"titulo"`
	Detalle    string    `json:"detalle"`
	Nivel      int       `json:"nivel,omitempty"`
	Cuando     time.Time `json:"cuando"`
}

// Difusor reparte eventos a los suscriptores (la conexión abierta
// de la API, la consola). Un suscriptor lento no frena a Igor:
// su canal tiene colchón y lo que no cabe se pierde con aviso en
// la siguiente entrega, nunca en silencio — el hueco se registra.
type Difusor struct {
	mu           sync.Mutex
	suscriptores map[chan Evento]struct{}
	perdidos     int
	outbox       *Outbox
	sinPersistir int
}

// NuevoDifusor crea el difusor de eventos.
func NuevoDifusor() *Difusor {
	return &Difusor{suscriptores: map[chan Evento]struct{}{}}
}

// FijarOutbox ata la outbox persistente: desde ese momento cada
// evento publicado se guarda primero y reparte después, con su
// ID asignado. Sin outbox el difusor trabaja como antes (en
// memoria), y el hueco se declara con SinPersistir y en salud.
func (d *Difusor) FijarOutbox(o *Outbox) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.outbox = o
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

// Publicar persiste el evento en la outbox (si la hay) y lo
// reparte a todos los suscriptores. Si la persistencia falla,
// el evento sale igual en vivo — sin ID, para que nadie lo
// confirme como guardado — y el fallo se cuenta en SinPersistir.
func (d *Difusor) Publicar(e Evento) {
	if e.Cuando.IsZero() {
		e.Cuando = time.Now()
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.outbox != nil {
		if id, err := d.outbox.Guardar(e); err == nil {
			e.ID = id
		} else {
			d.sinPersistir++
		}
	}
	for ch := range d.suscriptores {
		select {
		case ch <- e:
		default:
			d.perdidos++
		}
	}
}

// Pendientes devuelve los eventos no confirmados con ID mayor
// que desde, para reponerlos a un suscriptor que vuelve. Sin
// outbox no hay nada que reponer.
func (d *Difusor) Pendientes(desde int64) ([]Evento, error) {
	d.mu.Lock()
	o := d.outbox
	d.mu.Unlock()
	if o == nil {
		return nil, nil
	}
	return o.Pendientes(desde)
}

// Confirmar anota la entrega de los eventos hasta la marca.
// Sin outbox es un gesto vacío.
func (d *Difusor) Confirmar(hasta int64) error {
	d.mu.Lock()
	o := d.outbox
	d.mu.Unlock()
	if o == nil {
		return nil
	}
	return o.Confirmar(hasta)
}

// SinPersistir cuenta los eventos que no pudieron guardarse en
// la outbox (sin outbox no cuenta: ese hueco lo declara el
// arranque, no este contador).
func (d *Difusor) SinPersistir() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.sinPersistir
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
