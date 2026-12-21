package contador

import (
	"strings"
	"testing"
	"time"
)

// Campo 2026-12-20: «cuántos días llevamos en el ciclo»
// cayó al motor e inventó 14. El parte interno trae la
// secuencia: inicio, fin, día calendario, registrados y
// restantes, distinguiendo calendario de registro.
func TestResumenConsumoSecuenciaCiclo(t *testing.T) {
	csv := "'1,12/16/2026,12/16/2026 09:00:00,1,2,36.000\n" +
		"'1,12/17/2026,12/17/2026 09:00:00,1,2,36.000\n" +
		"'1,12/18/2026,12/18/2026 09:00:00,1,2,38.000\n" +
		"'1,12/19/2026,12/19/2026 09:00:00,1,2,36.350\n"
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 21, 20, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	for _, quiere := range []string{
		"Ciclo de corriente: empezó el 16/12/2026, termina el 14/1/2027",
		"hoy es el día 5 de 30",
		"4 días registrados",
		"quedan 25 días después de hoy",
	} {
		if !strings.Contains(parte, quiere) {
			t.Fatalf("al parte le falta %q:\n%s", quiere, parte)
		}
	}
}
