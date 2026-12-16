// ============================================================
// EL CEREBRO PRIMITIVO — REBANADA 4: LA PUERTA (EL SERVICIO).
//
// La formación reticular es la ÚNICA puerta del primitivo
// (§6): ni la médula ni Qwen hablan con él directamente.
// Este servicio es esa puerta. Recibe el acontecimiento por
// un canal de Go y espera el veredicto en el canal de
// respuesta del propio mensaje, CON TIEMPO LÍMITE: si el
// primitivo no responde dentro del plazo, la reticular
// aplica su regla de respaldo de la médula y sigue — el
// tronco NUNCA se bloquea esperando al primitivo.
//
// La presencia se declara (§5): al arrancar, el tronco sabe
// si el primitivo cargó o no. Un primitivo ausente no es un
// error silencioso: es un estado con nombre, y la casa
// sigue por médula.
//
// El servicio no inventa política: devuelve el veredicto
// del clasificador o dice «no respondió». Qué hacer con un
// «no respondió» es decisión de quien llama, nunca suya.
// ============================================================

package brain

import (
	"sync"
	"sync/atomic"
	"time"
)

// PlazoPrimitivo es el techo que la formación reticular
// espera por un veredicto. La inferencia real tarda
// milisegundos; el plazo es el cinturón que impide que un
// primitivo trabado detenga al tronco.
const PlazoPrimitivo = 2 * time.Second

// peticionPrimitivo es el mensaje que viaja por la puerta:
// el acontecimiento y el canal de respuesta del propio
// mensaje (§6: petición y respuesta sobre el mismo canal).
type peticionPrimitivo struct {
	evento    Evento
	respuesta chan respuestaPrimitivo
}

// respuestaPrimitivo: el veredicto y si el primitivo
// respondió. Un pánico del clasificador rinde ok=false —
// «no respondió» — sin tumbar el proceso ni al obrero.
type respuestaPrimitivo struct {
	veredicto Veredicto
	ok        bool
}

// ServicioPrimitivo es la puerta del primitivo: un solo
// obrero, un canal de peticiones y el clasificador cargado
// de disco. Sin clasificador, el servicio vive en modo
// ausente: lo declara y no responde, sin fingir.
type ServicioPrimitivo struct {
	clasificador *ClasificadorTransformer // nil = ausente
	clasificar   func(Evento) Veredicto   // el obrero lo invoca; los exámenes lo sustituyen
	peticiones   chan peticionPrimitivo
	// mu guarda el ciclo de vida: Detener antes de Iniciar
	// no deja la puerta muerta, y tras Detener se puede
	// volver a Iniciar con un canal nuevo (bajas familia 4).
	mu     sync.Mutex
	hecho  chan struct{} // se cierra al detener: despierta a todo el que espera
	activo atomic.Bool
}

// NuevoServicioPrimitivo nace de la ruta de los pesos: ruta
// vacía o cualquier error de CargarPRIM deja el servicio en
// modo ausente. Nunca devuelve error y nunca entra en
// pánico: la ausencia es un estado, no una falla.
func NuevoServicioPrimitivo(rutaPesos string) *ServicioPrimitivo {
	s := &ServicioPrimitivo{
		peticiones: make(chan peticionPrimitivo),
		hecho:      make(chan struct{}),
	}
	if rutaPesos == "" {
		return s
	}
	c, err := CargarPRIM(rutaPesos)
	if err != nil {
		return s
	}
	s.clasificador = c
	s.clasificar = c.Clasificar
	return s
}

// Presente declara la presencia del primitivo: cargó sus
// pesos o no cargó. Es la propiocepción del órgano (§5).
func (s *ServicioPrimitivo) Presente() bool {
	return s.clasificador != nil
}

// Iniciar levanta al obrero. Sin primitivo presente no hay
// obrero que levantar, y llamar dos veces no levanta dos.
func (s *ServicioPrimitivo) Iniciar() {
	if !s.Presente() {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activo.Load() {
		return
	}
	select {
	case <-s.hecho:
		s.hecho = make(chan struct{})
	default:
	}
	s.activo.Store(true)
	go s.servir(s.hecho)
}

// Detener cierra la puerta: marca el servicio inactivo y
// despierta a quien esté esperando un veredicto, que
// recibirá «no respondió». No espera a que el obrero
// termine una clasificación en curso: detener no cuelga.
func (s *ServicioPrimitivo) Detener() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.activo.Load() {
		return // detener lo no iniciado no envenena el arranque
	}
	s.activo.Store(false)
	close(s.hecho)
}

// servir es el obrero: un solo goroutine que clasifica en
// orden. Si el llamante ya se fue (su plazo venció), el
// canal de respuesta con colchón absorbe el veredicto sin
// bloquear al obrero.
func (s *ServicioPrimitivo) servir(hecho chan struct{}) {
	for {
		select {
		case <-hecho:
			return
		case p := <-s.peticiones:
			v, ok := s.clasificarSinPanico(p.evento)
			select {
			case p.respuesta <- respuestaPrimitivo{veredicto: v, ok: ok}:
			case <-hecho:
				return
			}
		}
	}
}

// clasificarSinPanico invoca al clasificador con red: un
// pánico suyo es «no respondió», no la muerte del proceso
// (medias repasada 2026-12-15). El obrero sigue vivo para
// la siguiente petición.
func (s *ServicioPrimitivo) clasificarSinPanico(ev Evento) (v Veredicto, ok bool) {
	defer func() {
		if recover() != nil {
			v, ok = Veredicto{}, false
		}
	}()
	return s.clasificar(ev), true
}

// Clasificar pide un veredicto por la puerta, con plazo.
// Devuelve el veredicto y true si el primitivo respondió;
// devuelve el veredicto vacío y false si el servicio está
// ausente, detenido, sin iniciar o si el plazo vence.
// Aplicar el respaldo de la médula ante un false es
// decisión de quien llama (§6): el servicio no inventa
// política. Es seguro para llamantes concurrentes.
func (s *ServicioPrimitivo) Clasificar(ev Evento, plazo time.Duration) (Veredicto, bool) {
	if !s.Presente() || !s.activo.Load() {
		return Veredicto{}, false
	}
	if plazo <= 0 {
		plazo = PlazoPrimitivo
	}
	temporizador := time.NewTimer(plazo)
	defer temporizador.Stop()
	s.mu.Lock()
	hecho := s.hecho
	s.mu.Unlock()
	p := peticionPrimitivo{evento: ev, respuesta: make(chan respuestaPrimitivo, 1)}
	select {
	case s.peticiones <- p:
	case <-temporizador.C:
		return Veredicto{}, false
	case <-hecho:
		return Veredicto{}, false
	}
	select {
	case r := <-p.respuesta:
		return r.veredicto, r.ok
	case <-temporizador.C:
		return Veredicto{}, false
	case <-hecho:
		return Veredicto{}, false
	}
}
