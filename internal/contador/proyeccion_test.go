package contador

import (
	"strings"
	"testing"
	"time"
)

// Proyección por ritmo (fallo 2026-12-20): promedio del
// ciclo × días totales de la ventana, dividido por la
// médula. Sobre 1.100 hay que bajar; bajo 1.050, subir;
// la cantidad diaria sale de los días que quedan.
func parteConMedia(t *testing.T, kwhDia string) string {
	t.Helper()
	csv := ""
	for _, d := range []string{"12/16/2026", "12/17/2026", "12/18/2026", "12/19/2026"} {
		csv += "'x," + d + "," + d + " 09:00:00,1,2," + kwhDia + "\n"
	}
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 20, 0, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	return parte
}

func TestParteProyeccionEnZonaSinAjuste(t *testing.T) {
	// Campo 2026-12-20: 146,35 en 4 días, media 36,59,
	// ventana de 30 días: proyección 1.097,62.
	csv := "'x,12/16/2026,12/16/2026 09:00:00,1,2,38.048\n" +
		"'x,12/17/2026,12/17/2026 09:00:00,1,2,34.188\n" +
		"'x,12/18/2026,12/18/2026 09:00:00,1,2,38.076\n" +
		"'x,12/19/2026,12/19/2026 09:00:00,1,2,36.037\n"
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 20, 0, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	for _, quiere := range []string{
		"Proyección al cierre del ciclo: 1097,62 kWh",
		"sin ajuste",
	} {
		if !strings.Contains(parte, quiere) {
			t.Fatalf("el parte debe decir %q:\n%s", quiere, parte)
		}
	}
}

func TestParteProyeccionAltaBajar(t *testing.T) {
	parte := parteConMedia(t, "40.000")
	for _, quiere := range []string{
		"Proyección al cierre del ciclo: 1200,00 kWh",
		"bajar 3,85 kWh/día",
		"ritmo máximo 36,15 kWh/día",
		"26 días restantes",
	} {
		if !strings.Contains(parte, quiere) {
			t.Fatalf("el parte debe decir %q:\n%s", quiere, parte)
		}
	}
}

func TestParteProyeccionBajaSubir(t *testing.T) {
	parte := parteConMedia(t, "30.000")
	for _, quiere := range []string{
		"Proyección al cierre del ciclo: 900,00 kWh",
		"subir 5,77 kWh/día",
		"ritmo mínimo 35,77 kWh/día",
	} {
		if !strings.Contains(parte, quiere) {
			t.Fatalf("el parte debe decir %q:\n%s", quiere, parte)
		}
	}
}

func TestAvisoProyeccionAltaBajar(t *testing.T) {
	inf := Informe{Inicio: "2026-12-16", Fin: "2027-01-14",
		DiaDelCiclo: 6, DiasTotales: 29, DiasConDato: 4,
		MediaCiclo: 40, Proyeccion: 921}
	_, titulo, detalle, hay := inf.Aviso()
	if !hay || !strings.Contains(titulo, "bajar") ||
		!strings.Contains(detalle, "1200") ||
		!strings.Contains(detalle, "bajar 3,85 kWh/día") {
		t.Fatalf("aviso bajar: hay=%v titulo=%q detalle=%q", hay, titulo, detalle)
	}
}

func TestAvisoProyeccionBajaSubir(t *testing.T) {
	inf := Informe{Inicio: "2026-12-16", Fin: "2027-01-14",
		DiaDelCiclo: 6, DiasTotales: 29, DiasConDato: 4,
		MediaCiclo: 30, Proyeccion: 921}
	_, titulo, detalle, hay := inf.Aviso()
	if !hay || !strings.Contains(titulo, "subir") ||
		!strings.Contains(detalle, "subir 5,77 kWh/día") {
		t.Fatalf("aviso subir: hay=%v titulo=%q detalle=%q", hay, titulo, detalle)
	}
}

func TestAvisoProyeccionEnZonaCalla(t *testing.T) {
	// Campo: media 36,59 → 1.097,62, entre 1.050 y 1.100.
	inf := Informe{Inicio: "2026-12-16", Fin: "2027-01-14",
		DiaDelCiclo: 6, DiasTotales: 29, DiasConDato: 4,
		MediaCiclo: 36.58725, Proyeccion: 920.93}
	if _, _, _, hay := inf.Aviso(); hay {
		t.Fatal("entre 1.050 y 1.100 no hay aviso de proyección")
	}
	if clave := inf.Clave(); clave != "" {
		t.Fatalf("sin aviso no hay clave: %q", clave)
	}
}

func TestClaveProyeccionEsDiaria(t *testing.T) {
	a := Informe{Inicio: "2026-12-16", DiaDelCiclo: 6,
		DiasTotales: 29, DiasConDato: 4, MediaCiclo: 40}
	b := a
	b.DiaDelCiclo = 7
	b.DiasConDato = 5
	if a.Clave() == "" || a.Clave() == b.Clave() {
		t.Fatalf("la cantidad cambia cada día: claves %q y %q", a.Clave(), b.Clave())
	}
}
