// Los eventos del flujo 2: cuando Igor llama, nace aquí.
package communication

import (
	"fmt"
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
	// Repuesto solo viaja por el WebSocket al reponer la
	// outbox: no se persiste. El puente lo usa para no
	// decir acuses viejos ni inundar el chat al reconectar
	// (2026-12-16); lo vivo nunca lo trae.
	Repuesto bool `json:"repuesto,omitempty"`
}

// Difusor reparte eventos a los suscriptores (la conexión abierta
// de la API, la consola). Un suscriptor lento no frena a Igor:
// su canal tiene colchón y lo que no cabe se pierde con aviso en
// la siguiente entrega, nunca en silencio — el hueco se registra.
type Difusor struct {
	mu           sync.Mutex
	suscriptores map[chan Evento]struct{}
	perdidos     int
	// perdidosPor es el hueco pendiente de avisar a cada
	// suscriptor: lo perdido para él y aún no dicho en su
	// siguiente entrega (bajas familia 5).
	perdidosPor  map[chan Evento]int
	outbox       *Outbox
	sinPersistir int
	// muPublicar ordena las publicaciones entre sí sin
	// retener mu durante SQLite (medias repasada).
	muPublicar sync.Mutex
}

// NuevoDifusor crea el difusor de eventos.
func NuevoDifusor() *Difusor {
	return &Difusor{suscriptores: map[chan Evento]struct{}{}, perdidosPor: map[chan Evento]int{}}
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
	if d.perdidosPor == nil {
		d.perdidosPor = map[chan Evento]int{}
	}
	d.suscriptores[ch] = struct{}{}
	d.mu.Unlock()
	return ch
}

// Desuscribir cierra el canal de un cliente.
func (d *Difusor) Desuscribir(ch chan Evento) {
	d.mu.Lock()
	if _, ok := d.suscriptores[ch]; ok {
		delete(d.suscriptores, ch)
		delete(d.perdidosPor, ch)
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
	d.muPublicar.Lock()
	defer d.muPublicar.Unlock()
	d.mu.Lock()
	outbox := d.outbox
	d.mu.Unlock()
	sinPersistir := false
	if outbox != nil {
		if id, err := outbox.Guardar(e); err == nil {
			e.ID = id
		} else {
			sinPersistir = true
		}
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if sinPersistir {
		d.sinPersistir++
	}
	for ch := range d.suscriptores {
		// El aviso de pérdida prometido (bajas familia 5): si
		// este suscriptor perdió eventos, su siguiente
		// entrega abre con el aviso del hueco, antes del
		// evento nuevo. Si ni el aviso cabe, este evento
		// también se pierde para él y se suma al hueco.
		if n := d.perdidosPor[ch]; n > 0 {
			aviso := Evento{
				Tipo:    "sistema",
				Titulo:  "eventos perdidos",
				Detalle: fmt.Sprintf("se perdieron %d evento(s) para este suscriptor: su canal estaba lleno y el hueco quedó registrado", n),
				Cuando:  e.Cuando,
			}
			select {
			case ch <- aviso:
				delete(d.perdidosPor, ch)
			default:
				d.perdidosPor[ch] = n + 1
				d.perdidos++
				continue
			}
		}
		select {
		case ch <- e:
		default:
			if d.perdidosPor == nil {
				d.perdidosPor = map[chan Evento]int{}
			}
			d.perdidosPor[ch]++
			d.perdidos++
		}
	}
}

// PendientesPara devuelve los eventos que ese cliente no
// confirmó, para reponerlos a un suscriptor que vuelve. Sin
// outbox no hay nada que reponer.
func (d *Difusor) PendientesPara(cliente string, desde int64) ([]Evento, error) {
	d.mu.Lock()
	o := d.outbox
	d.mu.Unlock()
	if o == nil {
		return nil, nil
	}
	return o.PendientesPara(cliente, desde)
}

// ConfirmarPara anota la marca de entrega de ese cliente.
// Sin outbox es un gesto vacío.
func (d *Difusor) ConfirmarPara(cliente string, hasta int64) error {
	d.mu.Lock()
	o := d.outbox
	d.mu.Unlock()
	if o == nil {
		return nil
	}
	return o.ConfirmarPara(cliente, hasta)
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
