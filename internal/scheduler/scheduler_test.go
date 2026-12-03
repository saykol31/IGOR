package scheduler

import (
	"path/filepath"
	"testing"
	"time"
)

// C-05: el calendario de las vigilias sobrevive al proceso: lo
// que un planificador guarda, el siguiente lo levanta tal cual.
func TestCalendarioSobreviveAlProceso(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := VigiliasDeLaCasa()
	instantes := []time.Time{
		time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
		time.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC),
	}
	p := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
	p.guardarCalendario(instantes)

	q := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
	cargado := q.cargarCalendario()
	for i, v := range vigilias {
		if !cargado[v.Nombre].Equal(instantes[i]) {
			t.Fatalf("la vigilia %s no recuperó su hora: %v", v.Nombre, cargado[v.Nombre])
		}
	}
}

// C-05: sin archivo de estado, el calendario nace vacío y la
// primera corrida espera su periodo, como la primera vez.
func TestCalendarioSinArchivoNaceVacio(t *testing.T) {
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), nil,
		filepath.Join(t.TempDir(), "no-esta.json"))
	if n := len(p.cargarCalendario()); n != 0 {
		t.Fatalf("sin archivo, el calendario debe nacer vacío: %d entradas", n)
	}
}
