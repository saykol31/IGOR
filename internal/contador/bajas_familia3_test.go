package contador

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Bajas familia 3 (2026-12-15): parseo del contador. Una fila
// con más de siete campos no trunca el kWh a su parte entera:
// se descarta y se cuenta, como toda fila ilegible.
func TestResumenFilaMasDeSieteCamposSeDescarta(t *testing.T) {
	csv := "'x,12/16/2026,12/16/2026 09:00:00,1,2,30.000\n" +
		"'x,12/17/2026,12/17/2026 09:00:00,1,2,12,5,extra\n"
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Último día registrado: el 16/12/2026, con 30,000 kWh") {
		t.Fatalf("la fila de 8 campos entró truncada a 12:\n%s", parte)
	}
	if !strings.Contains(parte, "descartadas") || !strings.Contains(parte, ": 1 ") {
		t.Fatalf("la fila de 8 campos no se contó descartada:\n%s", parte)
	}
	if !strings.Contains(parte, "30,00 kWh en 1 días") {
		t.Fatalf("el acumulado debe ser solo la fila buena:\n%s", parte)
	}
}

// El kWh del CSV es un decimal llano: la notación científica
// y el signo + que ParseFloat acepta no son el formato de la
// cadena y se descartan contados.
func TestResumenKwhNoEsDecimalLlanoSeDescarta(t *testing.T) {
	csv := "'x,12/16/2026,12/16/2026 09:00:00,1,2,30.000\n" +
		"'x,12/17/2026,12/17/2026 09:00:00,1,2,1e2\n" +
		"'x,12/18/2026,12/18/2026 09:00:00,1,2,+12\n"
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "Último día registrado: el 16/12/2026, con 30,000 kWh") {
		t.Fatalf("1e2 o +12 entró como kWh:\n%s", parte)
	}
	if !strings.Contains(parte, "descartadas") || !strings.Contains(parte, ": 2 ") {
		t.Fatalf("las dos filas no llanas no se contaron descartadas:\n%s", parte)
	}
}

// Un informe sin inicio y/o fin no es del ciclo pedido: el
// cotejo de Leer no pasa en vacío.
func TestLeerInformeSinInicioOFinSeRechaza(t *testing.T) {
	for nombre, jsonInforme := range map[string]string{
		"sin ninguno": `{"proyeccion":1020,"p_banda":0.5}`,
		"sin fin":     `{"inicio":"2026-12-16","proyeccion":1020,"p_banda":0.5}`,
		"sin inicio":  `{"fin":"2027-01-14","proyeccion":1020,"p_banda":0.5}`,
	} {
		dir := t.TempDir()
		guion := filepath.Join(dir, "contador-falso")
		contenido := "#!/bin/sh\nprintf '%s' '" + jsonInforme + "'\n"
		if err := os.WriteFile(guion, []byte(contenido), 0o755); err != nil {
			t.Fatal(err)
		}
		cfg := Config{Bin: guion, CSV: "datos.csv", Inicio: "2026-12-16", Fin: "2027-01-14"}
		if _, err := Leer(context.Background(), cfg); err == nil {
			t.Errorf("%s: informe sin ciclo completo aceptado", nombre)
		}
	}
}

// La clave existe solo si hay aviso, y nombra el mismo estado
// que el aviso: una alerta desconocida no genera clave, y si
// la guardia es la que avisa, la clave es la de la guardia.
func TestClaveSoloSiHayAviso(t *testing.T) {
	desconocida := Informe{Inicio: "2026-12-16", Alerta: "OTRA"}
	if _, _, _, hay := desconocida.Aviso(); hay {
		t.Fatal("alerta desconocida no debe avisar")
	}
	if clave := desconocida.Clave(); clave != "" {
		t.Errorf("alerta desconocida sin aviso generó clave %q", clave)
	}
	sinDatos := Informe{Inicio: "2026-12-16", SinDatos: true, Alerta: "PASE"}
	if clave := sinDatos.Clave(); clave != "" {
		t.Errorf("sin datos no hay aviso pero hay clave %q", clave)
	}
	guardiaDesconocida := Informe{Inicio: "2026-12-16", Guardia: "azul", DiaDelCiclo: 10}
	if clave := guardiaDesconocida.Clave(); clave != "" {
		t.Errorf("guardia desconocida sin aviso generó clave %q", clave)
	}
	conGuardia := Informe{Inicio: "2026-12-16", Alerta: "OTRA", Guardia: "roja", DiaDelCiclo: 25}
	soloGuardia := Informe{Inicio: "2026-12-16", Guardia: "roja", DiaDelCiclo: 25}
	if _, _, _, hay := conGuardia.Aviso(); !hay {
		t.Fatal("la guardia roja debe avisar aunque la alerta sea desconocida")
	}
	if conGuardia.Clave() == "" || conGuardia.Clave() != soloGuardia.Clave() {
		t.Errorf("la clave debe ser la de la guardia que avisa: %q contra %q",
			conGuardia.Clave(), soloGuardia.Clave())
	}
}

// La clave lleva el ciclo: la misma alerta (o la misma
// guardia en el mismo día) del ciclo siguiente es otro aviso,
// no uno suprimido por el anterior.
func TestClaveDistingueCiclos(t *testing.T) {
	a := Informe{Inicio: "2026-12-16", Fin: "2027-01-14", Alerta: "EMPUJE", Proyeccion: 900}
	b := Informe{Inicio: "2026-12-16", Fin: "2027-01-14", Alerta: "EMPUJE", Proyeccion: 910}
	if a.Clave() == "" || a.Clave() != b.Clave() {
		t.Errorf("mismo ciclo y nivel, claves %q y %q", a.Clave(), b.Clave())
	}
	siguiente := Informe{Inicio: "2027-01-15", Fin: "2027-02-14", Alerta: "EMPUJE", Proyeccion: 900}
	if a.Clave() == siguiente.Clave() {
		t.Errorf("la alerta del ciclo siguiente quedó suprimida por la clave %q", a.Clave())
	}
	g1 := Informe{Inicio: "2026-12-16", Guardia: "amarilla", DiaDelCiclo: 15}
	g2 := Informe{Inicio: "2027-01-15", Guardia: "amarilla", DiaDelCiclo: 15}
	if g1.Clave() == g2.Clave() {
		t.Errorf("la guardia del ciclo siguiente quedó suprimida por la clave %q", g1.Clave())
	}
}
