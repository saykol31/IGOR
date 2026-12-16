package monitor

import (
	"context"
	"sync"
	"testing"
	"time"

	"igor/internal/contador"
)

// Un aviso no se consume sin avisador conectado: si el difusor
// llega después, la caída/el pase aún se anuncian una vez.
func TestAvisoNoSeConsumeSinAvisador(t *testing.T) {
	m := NuevoMonitor(nil, chequeoCon("caido"), nil, 0)
	m.unaPasada(context.Background())
	m.unaPasada(context.Background()) // aquí habría avisado
	avisador := &avisadorContador{}
	m.FijarAvisador(avisador)
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("avisos tras conectar el difusor: %d, quiero 1", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("el enfriamiento sigue mandando tras avisar: %d", avisador.n)
	}
}

func TestAvisoContadorNoSeConsumeSinAvisador(t *testing.T) {
	inf := contador.Informe{Alerta: "PASE", AlertaMensaje: "Ya no se alcanza.", Proyeccion: 1200, DiaDelCiclo: 20, DiasTotales: 29}
	v := NuevaVigiaContador(nil, func(context.Context) (contador.Informe, error) { return inf, nil }, time.Minute)
	v.ahora = func() time.Time { return tarde }
	v.unaPasada(context.Background()) // sin avisador: no se consume
	avisador := &avisadorFalso{}
	v.FijarAvisador(avisador)
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 1 {
		t.Fatalf("alertas tras conectar: %d, quiero 1", len(avisador.alertas))
	}
	v.unaPasada(context.Background())
	if len(avisador.alertas) != 1 {
		t.Fatalf("el mismo aviso no se repite: %d", len(avisador.alertas))
	}
}

// FijarAvisador contra las pasadas, con el detector de carreras.
func TestFijarAvisadorMonitorContraPasadas(t *testing.T) {
	m := NuevoMonitor(nil, chequeoCon("caido"), nil, 0)
	avisador := &avisadorContador{}
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			m.FijarAvisador(avisador)
			m.FijarAvisador(nil)
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 200; i++ {
			m.unaPasada(context.Background())
		}
	}()
	wg.Wait()
}
