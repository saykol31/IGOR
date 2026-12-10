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
	respuesta chan Veredicto
}

// ServicioPrimitivo es la puerta del primitivo: un solo
// obrero, un canal de peticiones y el clasificador cargado
// de disco. Sin clasificador, el servicio vive en modo
// ausente: lo declara y no responde, sin fingir.
type ServicioPrimitivo struct {
	clasificador *ClasificadorTransformer // nil = ausente
	clasificar   func(Evento) Veredicto   // el obrero lo invoca; los exámenes lo sustituyen
	peticiones   chan peticionPrimitivo
	hecho        chan struct{} // se cierra al detener: despierta a todo el que espera
	activo       atomic.Bool
	iniciarUna   sync.Once
	detenerUna   sync.Once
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
	s.iniciarUna.Do(func() {
		s.activo.Store(true)
		go s.servir()
	})
}

// Detener cierra la puerta: marca el servicio inactivo y
// despierta a quien esté esperando un veredicto, que
// recibirá «no respondió». No espera a que el obrero
// termine una clasificación en curso: detener no cuelga.
func (s *ServicioPrimitivo) Detener() {
	s.detenerUna.Do(func() {
		s.activo.Store(false)
		close(s.hecho)
	})
}

// servir es el obrero: un solo goroutine que clasifica en
// orden. Si el llamante ya se fue (su plazo venció), el
// canal de respuesta con colchón absorbe el veredicto sin
// bloquear al obrero.
func (s *ServicioPrimitivo) servir() {
	for {
		select {
		case <-s.hecho:
			return
		case p := <-s.peticiones:
			v := s.clasificar(p.evento)
			select {
			case p.respuesta <- v:
			case <-s.hecho:
				return
			}
		}
	}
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
	p := peticionPrimitivo{evento: ev, respuesta: make(chan Veredicto, 1)}
	select {
	case s.peticiones <- p:
	case <-temporizador.C:
		return Veredicto{}, false
	case <-s.hecho:
		return Veredicto{}, false
	}
	select {
	case v := <-p.respuesta:
		return v, true
	case <-temporizador.C:
		return Veredicto{}, false
	case <-s.hecho:
		return Veredicto{}, false
	}
}
