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
	wg      sync.WaitGroup
}

// NuevoCauceSerial crea el cauce sobre un cerebro dado.
func NuevoCauceSerial(c Cerebro) *CauceSerial {
	return &CauceSerial{
		cerebro: c,
		cola:    make(chan trabajo, 16),
		hecho:   make(chan struct{}),
	}
}

// Arrancar pone en marcha la goroutine del cauce.
func (c *CauceSerial) Arrancar() {
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		for t := range c.cola {
			r, err := c.cerebro.Pensar(t.ctx, t.pet)
			t.resp <- resultado{r: r, err: err}
		}
		close(c.hecho)
	}()
}

// Pensar encola la petición y espera su turno.
func (c *CauceSerial) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	t := trabajo{ctx: ctx, pet: p, resp: make(chan resultado, 1)}
	select {
	case c.cola <- t:
	case <-ctx.Done():
		return Respuesta{}, ctx.Err()
	}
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
	close(c.cola)
	c.wg.Wait()
}
