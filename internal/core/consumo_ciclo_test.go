package core

import (
	"context"
	"strings"
	"testing"
)

const parteCiclo = "- Último día registrado: el 19/12/2026, con 36,037 kWh.\n- Ciclo de corriente: empezó el 16/12/2026, termina el 14/1/2027; hoy es el día 5 de 30; hay 4 días registrados y quedan 25 días después de hoy.\n- En lo que va del ciclo (del 16/12/2026 al 14/1/2027): 146,35 kWh en 4 días.\n- Proyección al cierre del ciclo: 1097,62 kWh (36,59 kWh/día × 30 días de ventana; quedan 26 días restantes)."

func TestPreguntaDiasCicloEsConsumo(t *testing.T) {
	for _, p := range []string{
		"cuántos días llevamos en el ciclo de corriente",
		"cuándo empieza el ciclo de corriente",
		"cuándo termina el ciclo",
		"cuántos días quedan del ciclo de corriente",
		"cuántos días tiene el ciclo de corriente",
	} {
		if !preguntaDeConsumo(p) {
			t.Fatalf("%q no es ruta de consumo", p)
		}
	}
}

func TestRespuestaDiasCicloSeparada(t *testing.T) {
	casos := []struct{ pregunta, quiere string }{
		{"cuántos días llevamos en el ciclo de corriente", "Llevamos 5 días del ciclo; hay 4 registrados."},
		{"cuándo empieza el ciclo de corriente", "El ciclo empezó el 16/12/2026."},
		{"cuándo termina el ciclo de corriente", "El ciclo termina el 14/1/2027."},
		{"cuántos días quedan del ciclo de corriente", "Quedan 25 días después de hoy."},
		{"cuántos días tiene el ciclo de corriente", "El ciclo tiene 30 días."},
	}
	for _, c := range casos {
		r := respuestaConsumo(c.pregunta, parteCiclo)
		if r != c.quiere {
			t.Fatalf("%q -> %q, quiere %q", c.pregunta, r, c.quiere)
		}
	}
}

func TestNuevoCicloProponeYSoloApruebaEsequiel(t *testing.T) {
	brazo := &brazoMentira{datosCorriente: []byte("'1,01/15/2027,01/15/2027 09:00:00,1,2,30.000\n")}
	c, _ := coordinadorConMentira(t, brazo)
	ctx := context.Background()
	pet := Peticion{Canal: "api", Quien: QuienEsequiel}
	resp, err := c.responder(ctx, pet, 0,
		"comenzó un nuevo ciclo de corriente el 15 de enero de 2027 y termina el 14 de febrero de 2027")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "15/1/2027") || !strings.Contains(resp, "14/2/2027") ||
		!strings.Contains(resp, "apruebo") {
		t.Fatalf("propuesta sin fechas/aprobación: %s", resp)
	}
	if v, _ := c.memoria.Estado(ctx, claveVentanaCiclo); v != "" {
		t.Fatalf("cambió la ventana sin aprobación: %s", v)
	}
	// Muse no aprueba el ciclo de Esequiel.
	resp, err = c.responder(ctx, Peticion{Canal: "api", Quien: QuienMuse}, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := c.memoria.Estado(ctx, claveVentanaCiclo); v != "" {
		t.Fatalf("Muse aprobó: %s / %s", resp, v)
	}
	resp, err = c.responder(ctx, pet, 0, "apruebo")
	if err != nil {
		t.Fatal(err)
	}
	v, _ := c.memoria.Estado(ctx, claveVentanaCiclo)
	if !strings.Contains(v, "2027-01-15") || !strings.Contains(v, "2027-02-14") {
		t.Fatalf("ventana no guardada: %s (resp %s)", v, resp)
	}
	if !strings.Contains(resp, "15/1/2027") || !strings.Contains(resp, "14/2/2027") {
		t.Fatalf("confirmación sin ventana: %s", resp)
	}
	cfg := c.configContador(ctx)
	if cfg.Inicio != "2027-01-15" || cfg.Fin != "2027-02-14" {
		t.Fatalf("config efectiva no usa la ventana guardada: %+v", cfg)
	}
}

func TestNuevoCicloSoloFinEmpiezaHoy(t *testing.T) {
	ini, fin, ok := parseNuevoCiclo("comenzó un nuevo ciclo y termina el 14 de febrero de 2027")
	if !ok || fin != "2027-02-14" || ini == "" {
		t.Fatalf("parse solo-fin: %q %q %v", ini, fin, ok)
	}
	if _, _, ok := parseNuevoCiclo("comenzó un nuevo ciclo el 14 de febrero de 2027 y termina el 15 de enero de 2027"); ok {
		t.Fatal("ventana invertida aceptada")
	}
}
