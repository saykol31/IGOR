package contador

import (
	"strings"
	"testing"
	"time"
)

func TestMediasResumenRechazaInvalidosYDuplicadoMandaUltimo(t *testing.T) {
	csv := "'x,12/01/2026,12/01/2026 09:00:00,1,2,10.000\n" +
		"'x,12/02/2026,12/02/2026 09:00:00,1,2,NaN\n" +
		"'x,12/03/2026,12/03/2026 09:00:00,1,2,+Inf\n" +
		"'x,12/04/2026,12/04/2026 09:00:00,1,2,-5.000\n" +
		"'x,12/20/2026,12/20/2026 09:00:00,1,2,99.000\n" +
		"'x,12/01/2026,12/01/2026 10:00:00,1,2,12,5\n"
	parte, err := ResumenConsumo([]byte(csv), time.Date(2026, 12, 5, 22, 0, 0, 0, time.Local), Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Último día registrado: el 1/12/2026, con 12,5 kWh") {
		t.Fatalf("duplicado/coma decimal mal:\n%s", parte)
	}
	if !strings.Contains(parte, "12,50 kWh en 1 días") {
		t.Fatalf("acumulado debe ser solo el duplicado último:\n%s", parte)
	}
}

func TestMediasInformeInvalidoSeRechaza(t *testing.T) {
	for _, inf := range []Informe{
		{Proyeccion: -1, PBanda: 0.5, DiaDelCiclo: 1, DiasTotales: 30},
		{Proyeccion: 1000, PBanda: 1.5, DiaDelCiclo: 1, DiasTotales: 30},
		{Proyeccion: 1000, PBanda: 0.5, Factura: -1, DiaDelCiclo: 1, DiasTotales: 30},
		{Proyeccion: 1000, PBanda: 0.5, DiaDelCiclo: 31, DiasTotales: 30},
	} {
		if err := inf.validar(); err == nil {
			t.Errorf("informe inválido aceptado: %+v", inf)
		}
	}
	bueno := Informe{Proyeccion: 1000, PBanda: 0.5, Credito: 100, Factura: 50, DiaDelCiclo: 1, DiasTotales: 30}
	if err := bueno.validar(); err != nil {
		t.Errorf("informe sano rechazado: %v", err)
	}
}
