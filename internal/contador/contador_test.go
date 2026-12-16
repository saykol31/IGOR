package contador

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestAvisoPaseEsActuar(t *testing.T) {
	inf := Informe{Alerta: "PASE", AlertaMensaje: "La banda ya no se alcanza.",
		Proyeccion: 1200, PBanda: 0, Factura: 180.5, DiaDelCiclo: 20, DiasTotales: 29}
	nivel, _, _, hay := inf.Aviso()
	if !hay || nivel != "actuar" {
		t.Errorf("PASE: nivel %q hay %v, quiero actuar/true", nivel, hay)
	}
}

func TestAvisoEmpujeEsVigilar(t *testing.T) {
	inf := Informe{Alerta: "EMPUJE", AlertaMensaje: "Sube el ritmo."}
	nivel, _, _, hay := inf.Aviso()
	if !hay || nivel != "vigilar" {
		t.Errorf("EMPUJE: nivel %q hay %v", nivel, hay)
	}
}

func TestAvisoGuardias(t *testing.T) {
	roja := Informe{Guardia: "roja", DiaDelCiclo: 25}
	if nivel, _, _, hay := roja.Aviso(); !hay || nivel != "vigilar" {
		t.Errorf("roja: nivel %q hay %v", nivel, hay)
	}
	amarilla := Informe{Guardia: "amarilla", DiaDelCiclo: 15}
	if nivel, _, _, hay := amarilla.Aviso(); !hay || nivel != "info" {
		t.Errorf("amarilla: nivel %q hay %v", nivel, hay)
	}
}

func TestSinAvisoEnBanda(t *testing.T) {
	inf := Informe{Proyeccion: 1020, PBanda: 0.8}
	if _, _, _, hay := inf.Aviso(); hay {
		t.Error("en banda no hay aviso")
	}
	sin := Informe{SinDatos: true, Alerta: "PASE"}
	if _, _, _, hay := sin.Aviso(); hay {
		t.Error("sin datos no hay aviso aunque venga marcado")
	}
}

func TestClaveEstablePorNivel(t *testing.T) {
	a := Informe{Alerta: "EMPUJE", Proyeccion: 900}
	b := Informe{Alerta: "EMPUJE", Proyeccion: 910}
	if a.Clave() != b.Clave() {
		t.Error("el mismo nivel con otros números debe dar la misma clave")
	}
	g1 := Informe{Guardia: "amarilla", DiaDelCiclo: 15}
	g2 := Informe{Guardia: "amarilla", DiaDelCiclo: 16}
	if g1.Clave() == g2.Clave() {
		t.Error("la guardia de otro día es otra clave")
	}
}

// TestLeerConNucleoDeMentira corre Leer contra un script que
// emite el JSON del núcleo: la mano no distingue.
func TestLeerConNucleoDeMentira(t *testing.T) {
	dir := t.TempDir()
	guion := filepath.Join(dir, "contador-falso")
	contenido := "#!/bin/sh\nprintf '%s' '{\"inicio\": \"2026-12-16\", \"fin\": \"2027-01-14\", \"proyeccion\": 1020, \"p_banda\": 0.5, \"alerta\": \"\"}'\n"
	if err := os.WriteFile(guion, []byte(contenido), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Bin: guion, CSV: "datos.csv", Inicio: "2026-12-16", Fin: "2027-01-14"}
	inf, err := Leer(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if inf.Proyeccion != 1020 || inf.PBanda != 0.5 {
		t.Errorf("informe: %+v", inf)
	}
}

func TestLeerSinConfiguracion(t *testing.T) {
	if _, err := Leer(context.Background(), Config{}); err == nil {
		t.Error("sin configuración debe fallar con nombre")
	}
}
