package jobs

import (
	"sync"
	"testing"
)

// FijarAvisador contra avisar: sin llave, el detector de
// carreras caza la lectura/escritura del avisador.
func TestFijarAvisadorJobsContraAvisar(t *testing.T) {
	cola, _ := colaDePrueba(t)
	falso := &avisadorSeguro{}
	var wg sync.WaitGroup
	for g := 0; g < 4; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				cola.FijarAvisador(falso)
				cola.FijarAvisador(nil)
			}
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				cola.avisar(1, "Revisión", EstadoEnCola)
			}
		}()
	}
	wg.Wait()
}

// avisadorSeguro es el falso con llave: avisar puede llegar
// de varias goroutines a la vez.
type avisadorSeguro struct {
	mu     sync.Mutex
	avisos []string
}

func (a *avisadorSeguro) AvisarTrabajo(id int64, titulo, estado string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.avisos = append(a.avisos, estado+":"+titulo)
}
