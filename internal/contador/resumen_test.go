package contador

import (
	"strings"
	"testing"
	"time"
)

// El parte del consumo (2026-12-05): del CSV de la
// cadena salen el último día, ayer y el acumulado del
// ciclo que abre el día 16 — las filas anteriores al 16
// son del ciclo pasado y no suman.

const csvConsumo = `'1008901017166249734100,11/14/2026,11/14/2026 09:00:00,98000.0,98010.0,10.000
'1008901017166249734100,11/15/2026,11/15/2026 09:00:00,98010.0,98030.0,20.000
'1008901017166249734100,11/16/2026,11/16/2026 09:00:00,98030.0,98060.0,30.000
'1008901017166249734100,11/17/2026,11/17/2026 09:00:00,98060.0,98100.0,40.000
'1008901017166249734100,12/03/2026,12/03/2026 08:57:12,98285.46,98318.478,33.018
'1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002
`

func TestResumenConsumo(t *testing.T) {
	ahora := time.Date(2026, 12, 5, 22, 0, 0, 0, time.Local)
	parte, err := ResumenConsumo([]byte(csvConsumo), ahora, Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, quiere := range []string{
		"Último día registrado: el 4/12/2026, con 27,002 kWh",
		"Ayer (4/12/2026): 27,002 kWh",
		"del 16/11/2026 al 15/12/2026): 130,02 kWh en 4 días",
		"Promedio diario del ciclo: 32,51 kWh/día",
	} {
		if !strings.Contains(parte, quiere) {
			t.Fatalf("el parte debe decir %q:\n%s", quiere, parte)
		}
	}
}

func TestResumenConsumoSinAyer(t *testing.T) {
	ahora := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	parte, err := ResumenConsumo([]byte(csvConsumo), ahora, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Ayer (6/12/2026) aún no tiene registro") {
		t.Fatalf("sin fila de ayer, el parte lo dice:\n%s", parte)
	}
}

func TestResumenConsumoSinFilas(t *testing.T) {
	if _, err := ResumenConsumo([]byte("basura\n"), time.Now(), Config{}); err == nil {
		t.Fatal("un CSV sin filas legibles debe fallar")
	}
}

// Las dos ventanas (2026-12-05): con el contador
// configurado para el ciclo nuevo (16/12–14/1), un día
// de diciembre cae en el CORTE VIEJO (13/11–15/12, el
// de la app de TXU) y un día de enero en la ventana
// configurada. Las filas fuera de la ventana no suman.
func TestResumenConsumoDosVentanas(t *testing.T) {
	cfg := Config{Inicio: "2026-12-16", Fin: "2027-01-14"}

	viejo := "'1008901017166249734100,11/10/2026,11/10/2026 09:00:00,1,2,99.000\n" +
		"'1008901017166249734100,11/13/2026,11/13/2026 09:00:00,1,2,10.000\n" +
		"'1008901017166249734100,12/04/2026,12/04/2026 08:33:14,98318.478,98345.48,27.002\n"
	parte, err := ResumenConsumo([]byte(viejo),
		time.Date(2026, 12, 5, 22, 0, 0, 0, time.Local), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "del 13/11/2026 al 15/12/2026): 37,00 kWh en 2 días") {
		t.Fatalf("el corte viejo, sin la fila del 10/11:\n%s", parte)
	}

	nuevo := "'1008901017166249734100,12/15/2026,12/15/2026 09:00:00,1,2,99.000\n" +
		"'1008901017166249734100,12/16/2026,12/16/2026 09:00:00,1,2,50.000\n" +
		"'1008901017166249734100,01/09/2027,01/09/2027 09:00:00,1,2,25.000\n"
	parte, err = ResumenConsumo([]byte(nuevo),
		time.Date(2027, 1, 10, 9, 0, 0, 0, time.Local), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "del 16/12/2026 al 14/1/2027): 75,00 kWh en 2 días") {
		t.Fatalf("la ventana configurada, sin la fila del 15/12:\n%s", parte)
	}
}
