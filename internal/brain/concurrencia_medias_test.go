package brain

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type cerebroBloqueo struct {
	entra  chan struct{}
	libera chan struct{}
	n      atomic.Int32
}

func (c *cerebroBloqueo) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	c.n.Add(1)
	c.entra <- struct{}{}
	select {
	case <-c.libera:
		return Respuesta{Texto: "ok"}, nil
	case <-ctx.Done():
		return Respuesta{}, ctx.Err()
	}
}
func (c *cerebroBloqueo) Salud(ctx context.Context) (string, bool) { return "", true }

func TestCauceSerialCicloVida(t *testing.T) {
	c := &cerebroBloqueo{entra: make(chan struct{}, 4), libera: make(chan struct{})}
	cauce := NuevoCauceSerial(c)
	cauce.Arrancar()
	cauce.Arrancar()
	ctx, cancel := context.WithCancel(context.Background())
	go cauce.Pensar(context.Background(), Peticion{})
	<-c.entra
	hecho := make(chan error, 1)
	go func() { _, err := cauce.Pensar(ctx, Peticion{}); hecho <- err }()
	time.Sleep(20 * time.Millisecond)
	cancel()
	<-hecho
	close(c.libera)
	time.Sleep(50 * time.Millisecond)
	if c.n.Load() != 1 {
		t.Fatalf("cancelado en cola se ejecutó: %d", c.n.Load())
	}
	cauce.Cerrar()
	cauce.Cerrar()
	if _, err := cauce.Pensar(context.Background(), Peticion{}); err == nil {
		t.Fatal("Pensar tras Cerrar sin error")
	}
}

func TestIdentidadConcurrenteUnaConsulta(t *testing.T) {
	var n atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		time.Sleep(30 * time.Millisecond)
		w.Write([]byte(`{"data":[{"id":"Qwen3-4B-Q4_K_M.gguf"}]}`))
	}))
	defer srv.Close()
	cfg := &ConfigModelos{}
	cfg.Modelo.Nombre = "Qwen3-4B"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cli := NuevoClienteQwen(cfg)
	ext := Extremo{Extremo: srv.URL}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); cli.extremoValido(context.Background(), ext) }()
	}
	wg.Wait()
	if n.Load() != 1 {
		t.Fatalf("consultas identidad=%d", n.Load())
	}
}

func TestResumidorRespetaCancelacion(t *testing.T) {
	c := &cerebroBloqueo{entra: make(chan struct{}, 1), libera: make(chan struct{})}
	arena := Presupuesto{VentanaTotal: 100, Regiones: map[string]int{RegionIdentidad: 1}}
	arena.ResumidorCtx = ResumidorConCerebroCtx(c)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	inicio := time.Now()
	arena.EnsamblarCtx(ctx, Partes{Identidad: "texto largo que no cabe en un token ni de lejos"})
	if time.Since(inicio) > time.Second {
		t.Fatal("resumidor ignoró cancelación")
	}
}
