package core

import (
	"strings"
	"testing"
	"time"
)

// Residuales bajas familia 3 (2026-12-15): contador_datos
// repetía el parseo que internal/contador ya curó y dos
// sellos quedaban sin zona.

// Una fila cruda de más de siete campos no trunca el kWh a
// su parte entera: se descarta, igual que en el parte. Seis
// campos, o siete con la coma decimal, siguen entrando.
func TestFilasCrudasMasDeSieteCamposNoTrunca(t *testing.T) {
	crudo := []byte("'x,12/01/2026,12/01/2026 09:00:00,1,2,30.000\n" +
		"'x,12/02/2026,12/02/2026 09:00:00,1,2,12,5\n" +
		"'x,12/03/2026,12/03/2026 09:00:00,1,2,12,5,extra\n")
	filas := filasCrudas(crudo)
	if len(filas) != 2 || filas["2026-12-01"] != "30.000" ||
		filas["2026-12-02"] != "12.5" {
		t.Fatalf("filasCrudas = %v, quiero solo la de 6 y la de 7 campos", filas)
	}
	if _, ok := filas["2026-12-03"]; ok {
		t.Fatalf("la fila de 8 campos entró truncada a %q", filas["2026-12-03"])
	}
}

// El kWh crudo es un decimal llano: 1e2 y +12, que
// ParseFloat acepta, no son el formato de la cadena.
func TestFilasCrudasKwhNoDecimalLlanoSeDescarta(t *testing.T) {
	crudo := []byte("'x,12/01/2026,12/01/2026 09:00:00,1,2,10.5\n" +
		"'x,12/02/2026,12/02/2026 09:00:00,1,2,1e2\n" +
		"'x,12/03/2026,12/03/2026 09:00:00,1,2,+12\n")
	filas := filasCrudas(crudo)
	if len(filas) != 1 || filas["2026-12-01"] != "10.5" {
		t.Fatalf("filasCrudas = %v, quiero solo el decimal llano", filas)
	}
}

// Lo mismo en el acumulado fecha,kwh: 1e2 y +12 no entran.
func TestFilasAcumuladoKwhNoDecimalLlanoSeDescarta(t *testing.T) {
	acum := filasAcumulado([]byte("fecha,kwh\n" +
		"2026-12-01,10.5\n2026-12-02,1e2\n2026-12-03,+12\n"))
	if len(acum) != 1 || acum["2026-12-01"] != "10.5" {
		t.Fatalf("filasAcumulado = %v, quiero solo el decimal llano", acum)
	}
}

// Los sellos del descerebrado y de la ficha como dato
// llevan desplazamiento de zona tras la hora, como los
// partes de la zona A, con su prefijo intacto.
func TestSellosDescerebradoYFichaConZona(t *testing.T) {
	zona := time.FixedZone("CST", -6*60*60)
	fecha := time.Date(2026, 12, 10, 23, 30, 0, 0, zona)
	esperado := fecha.Local().Format("2006-01-02 15:04 -07:00")
	desc := presentarFichaDescerebrado("correo", "contenido", fecha)
	if !strings.Contains(desc, "(correo, parte del "+esperado+"):") {
		t.Fatalf("el sello descerebrado no lleva zona: %s", desc)
	}
	ficha := fichaComoDato("correo", "contenido", fecha)
	if !strings.Contains(ficha, "fecha del parte: "+esperado+"\n") {
		t.Fatalf("el sello de la ficha no lleva zona: %s", ficha)
	}
}
