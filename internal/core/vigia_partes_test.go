package core

import (
	"testing"
	"time"
)

// El examen del vigía de partes: parte fresco calla,
// parte viejo propone una vez, el recordatorio espera
// tres días, el ingreso mata la propuesta y el parte
// ausente no se juzga.

func edadesDePrueba(ahora time.Time, dias map[string]int) map[string]time.Time {
	edades := map[string]time.Time{}
	for clave, d := range dias {
		edades[clave] = ahora.Add(-time.Duration(d) * 24 * time.Hour)
	}
	return edades
}

func TestVigiaPartesFrescoCalla(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	edades := edadesDePrueba(ahora, map[string]int{
		"consumo": 1, "fotos": 3, "multimedia": 7, "censo": 0,
	})
	if avisos := juzgarPartes(edades, &est, ahora); len(avisos) != 0 {
		t.Fatalf("partes frescos avisaron: %+v", avisos)
	}
}

func TestVigiaPartesViejoProponeUnaVez(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	edades := edadesDePrueba(ahora, map[string]int{"fotos": 8})
	avisos := juzgarPartes(edades, &est, ahora)
	if len(avisos) != 1 || avisos[0].Clave != "fotos" || avisos[0].EdadDias != 8 || avisos[0].Recordatorio {
		t.Fatalf("primera propuesta mal: %+v", avisos)
	}
	// La ronda siguiente, una hora después: silencio.
	if avisos := juzgarPartes(edades, &est, ahora.Add(time.Hour)); len(avisos) != 0 {
		t.Fatalf("la propuesta se repitió sin esperar: %+v", avisos)
	}
}

func TestVigiaPartesRecordatorioALosTresDias(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	edades := edadesDePrueba(ahora, map[string]int{"multimedia": 10})
	juzgarPartes(edades, &est, ahora)
	if avisos := juzgarPartes(edades, &est, ahora.Add(2*24*time.Hour)); len(avisos) != 0 {
		t.Fatalf("recordatorio antes de los tres días: %+v", avisos)
	}
	avisos := juzgarPartes(edades, &est, ahora.Add(3*24*time.Hour))
	if len(avisos) != 1 || !avisos[0].Recordatorio || avisos[0].EdadDias != 13 {
		t.Fatalf("recordatorio mal: %+v", avisos)
	}
}

func TestVigiaPartesIngresoMataLaPropuesta(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	juzgarPartes(edadesDePrueba(ahora, map[string]int{"fotos": 8}), &est, ahora)
	// El ingreso refresca el parte: la propuesta muere.
	despues := ahora.Add(time.Hour)
	if avisos := juzgarPartes(edadesDePrueba(despues, map[string]int{"fotos": 0}), &est, despues); len(avisos) != 0 {
		t.Fatalf("parte refrescado avisó: %+v", avisos)
	}
	if _, viva := est.Propuestas["fotos"]; viva {
		t.Fatal("la propuesta sobrevivió al ingreso")
	}
	// Y si vuelve a envejecer, propone de nuevo, no recuerda.
	luego := despues.Add(9 * 24 * time.Hour)
	avisos := juzgarPartes(edadesDePrueba(despues, map[string]int{"fotos": 0}), &est, luego)
	if len(avisos) != 1 || avisos[0].Recordatorio {
		t.Fatalf("segunda vejez mal juzgada: %+v", avisos)
	}
}

func TestVigiaPartesAusenteNoSeJuzga(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	if avisos := juzgarPartes(map[string]time.Time{}, &est, ahora); len(avisos) != 0 {
		t.Fatalf("sin partes hubo avisos: %+v", avisos)
	}
}
