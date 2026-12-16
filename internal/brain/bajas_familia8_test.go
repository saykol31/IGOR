package brain

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// cerebroColaLlena bloquea al trabajador del cauce hasta que
// la prueba lo libera: así la cola se llena de verdad.
type cerebroColaLlena struct {
	entra  chan struct{}
	libera chan struct{}
	unaVez sync.Once
}

func (c *cerebroColaLlena) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	c.unaVez.Do(func() { close(c.entra) })
	<-c.libera
	return Respuesta{Texto: "ok"}, nil
}
func (c *cerebroColaLlena) Salud(ctx context.Context) (string, bool) { return "", true }

// Familia 8: con la cola llena, el Pensar que espera hueco no
// debe colgar a Cerrar: Cerrar lo despierta con error y agota
// lo ya encolado.
func TestPensarColaLlenaNoCuelgaCerrarFamilia8(t *testing.T) {
	c := &cerebroColaLlena{entra: make(chan struct{}), libera: make(chan struct{})}
	cauce := NuevoCauceSerial(c)
	cauce.Arrancar()
	var wg sync.WaitGroup
	lanzar := func() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = cauce.Pensar(context.Background(), Peticion{})
		}()
	}
	lanzar()
	<-c.entra
	for i := 0; i < cap(cauce.cola); i++ {
		lanzar()
	}
	limite := time.Now().Add(2 * time.Second)
	for len(cauce.cola) < cap(cauce.cola) {
		if time.Now().After(limite) {
			close(c.libera)
			wg.Wait()
			t.Fatalf("la cola no se llenó: %d de %d", len(cauce.cola), cap(cauce.cola))
		}
		time.Sleep(time.Millisecond)
	}
	sobrante := make(chan error, 1)
	go func() {
		_, err := cauce.Pensar(context.Background(), Peticion{})
		sobrante <- err
	}()
	time.Sleep(50 * time.Millisecond) // el sobrante queda esperando hueco
	cerrado := make(chan struct{})
	go func() { cauce.Cerrar(); close(cerrado) }()
	colgado := false
	select {
	case err := <-sobrante:
		if err == nil {
			t.Error("el Pensar sin hueco debió salir con error de cierre")
		}
	case <-time.After(2 * time.Second):
		colgado = true
	}
	close(c.libera)
	wg.Wait()
	<-cerrado
	if colgado {
		t.Fatal("Cerrar colgó tras el Pensar que esperaba hueco en la cola llena")
	}
}

// Familia 8: si el mini lee su modelo a mitad de escritura,
// el «sin modelo» no queda cacheado: al completarse el
// archivo (mismo tamaño y misma marca) la próxima mirada lo
// carga.
func TestMiniNoCacheaSinModeloFamilia8(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "intencion.json")
	valido := []byte(`{"clases":["orden"],"log_prior":{"orden":-0.1},"log_prob":{"orden":{"reinicia":-0.1}},"default":{"orden":-5}}`)
	roto := append([]byte("x"), valido[1:]...) // mismo tamaño, JSON ilegible
	marca := time.Unix(1700000000, 0)
	escribir := func(datos []byte) {
		t.Helper()
		if err := os.WriteFile(ruta, datos, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(ruta, marca, marca); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("IGOR_INTENCION_MODELO", ruta)
	olvidarMini()
	t.Cleanup(olvidarMini)
	escribir(roto)
	if _, _, ok := ClasificarIntencionMini("reinicia"); ok {
		t.Fatal("con el modelo roto no debe clasificar")
	}
	escribir(valido)
	clase, _, ok := ClasificarIntencionMini("reinicia")
	if !ok || clase != "orden" {
		t.Fatalf("el «sin modelo» quedó cacheado: clase=%q ok=%v", clase, ok)
	}
}
