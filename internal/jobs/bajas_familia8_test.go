package jobs

import (
	"context"
	"sync"
	"testing"

	"igor/internal/planner"
)

// avisadorPreguntasSeguro cumple AvisadorTrabajos y
// AvisadorPreguntas con su propia llave.
type avisadorPreguntasSeguro struct {
	mu        sync.Mutex
	preguntas int
}

func (a *avisadorPreguntasSeguro) AvisarTrabajo(id int64, titulo, estado string) {}
func (a *avisadorPreguntasSeguro) AvisarPregunta(id int64, titulo, detalle string) {
	a.mu.Lock()
	a.preguntas++
	a.mu.Unlock()
}

// Familia 8: AvisarPregunta lee el avisador con la misma
// llave con la que FijarAvisador lo escribe.
func TestFijarAvisadorContraAvisarPreguntaFamilia8(t *testing.T) {
	cola, _ := colaDePrueba(t)
	falso := &avisadorPreguntasSeguro{}
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				cola.FijarAvisador(falso)
				cola.FijarAvisador(nil)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				cola.AvisarPregunta(ctx, 999, "duda")
			}
		}()
	}
	wg.Wait()
}

// Familia 8: FijarCiclo escribe el planificador con llave y
// seguirCiclo lo lee con la misma.
func TestFijarCicloContraSeguirCicloFamilia8(t *testing.T) {
	trabajador := NuevoTrabajador(nil, nil, nil)
	planificador := &planner.Planificador{}
	ctx := context.Background()
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				trabajador.FijarCiclo(planificador)
				trabajador.FijarCiclo(nil)
			}
		}()
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				trabajador.seguirCiclo(ctx, 1,
					Trabajo{Ciclo: true, Vuelta: 99},
					planner.Informe{Completo: true})
			}
		}()
	}
	wg.Wait()
}
