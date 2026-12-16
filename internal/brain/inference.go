// Inferencia en un solo cauce: el pensamiento de Igor es en serie.
package brain

import (
	"context"
	"errors"
	"sync"
)

// trabajo es una petición encolada con su canal de respuesta.
type trabajo struct {
	ctx  context.Context
	pet  Peticion
	resp chan resultado
}

type resultado struct {
	r   Respuesta
	err error
}

// CauceSerial envuelve un Cerebro y serializa todas las peticiones
// por una sola goroutine: la GPU atiende de una en una, y el orden
// de pensamiento es el orden de llegada. Las goroutines de Igor
// pueden pedir en paralelo; el cerebro, nunca.
type CauceSerial struct {
	cerebro Cerebro
	cola    chan trabajo
	hecho   chan struct{}
	// parar se cierra al empezar Cerrar: despierta al Pensar
	// que espera hueco en la cola llena, que si no sostiene
	// la llave de envío y cuelga al propio Cerrar (familia 8).
	parar   chan struct{}
	wg      sync.WaitGroup
	mu      sync.Mutex
	muEnvio sync.RWMutex
	vivo    bool
	cerrado bool
}

// NuevoCauceSerial crea el cauce sobre un cerebro dado.
func NuevoCauceSerial(c Cerebro) *CauceSerial {
	return &CauceSerial{
		cerebro: c,
		cola:    make(chan trabajo, 16),
		hecho:   make(chan struct{}),
		parar:   make(chan struct{}),
	}
}

// Arrancar pone en marcha la goroutine del cauce.
func (c *CauceSerial) Arrancar() {
	c.mu.Lock()
	if c.vivo || c.cerrado {
		c.mu.Unlock()
		return
	}
	// El Add va bajo la llave, antes de soltarla: un Cerrar
	// concurrente que vea vivo=true espera a esta goroutine,
	// no vuelve antes de que exista (alta 16 de la repasada).
	c.wg.Add(1)
	c.vivo = true
	c.mu.Unlock()
	go func() {
		defer c.wg.Done()
		for t := range c.cola {
			if t.ctx.Err() != nil {
				t.resp <- resultado{err: t.ctx.Err()}
				continue
			}
			r, err := c.cerebro.Pensar(t.ctx, t.pet)
			t.resp <- resultado{r: r, err: err}
		}
		close(c.hecho)
	}()
}

// Pensar encola la petición y espera su turno.
func (c *CauceSerial) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	// La llave de envío se toma ANTES de mirar el estado y se
	// sostiene hasta enviar: Cerrar cierra la cola solo con la
	// llave de escritura, así ningún envío cae sobre la cola
	// cerrada — quien llega después del cierre lo ve cerrado
	// y no envía (alta 16 de la repasada).
	c.muEnvio.RLock()
	c.mu.Lock()
	cerrado := c.cerrado || !c.vivo
	c.mu.Unlock()
	if cerrado {
		c.muEnvio.RUnlock()
		return Respuesta{}, errors.New("el cauce del cerebro está cerrado")
	}
	t := trabajo{ctx: ctx, pet: p, resp: make(chan resultado, 1)}
	select {
	case c.cola <- t:
	case <-c.parar:
		c.muEnvio.RUnlock()
		return Respuesta{}, errors.New("el cauce del cerebro está cerrado")
	case <-ctx.Done():
		c.muEnvio.RUnlock()
		return Respuesta{}, ctx.Err()
	}
	c.muEnvio.RUnlock()
	select {
	case res := <-t.resp:
		return res.r, res.err
	case <-ctx.Done():
		return Respuesta{}, errors.Join(ctx.Err(), errors.New("la petición quedó en la cola"))
	}
}

// Salud delega en el cerebro envuelto.
func (c *CauceSerial) Salud(ctx context.Context) (string, bool) { return c.cerebro.Salud(ctx) }

// Cerrar agota la cola y espera a que la goroutine termine.
func (c *CauceSerial) Cerrar() {
	c.mu.Lock()
	if c.cerrado {
		c.mu.Unlock()
		c.wg.Wait()
		return
	}
	c.cerrado = true
	vivo := c.vivo
	c.mu.Unlock()
	// Despertar a quien espera hueco ANTES de pedir la llave
	// de envío: suelta la llave, sale con error y la cola se
	// cierra sin colgar (familia 8).
	close(c.parar)
	if vivo {
		c.muEnvio.Lock()
		close(c.cola)
		c.muEnvio.Unlock()
	} else {
		close(c.hecho)
	}
	c.wg.Wait()
}
