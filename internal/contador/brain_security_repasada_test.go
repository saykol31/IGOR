package contador

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Rebanada 4 de medias de la repasada (2026-12-15): la
// ventana configurada no se inventa ni se solapa — tras su
// fin no nace otro ciclo por regla, y antes del corte viejo
// no hay ventana que declarar.
func TestResumenVentanaNoSeInventa(t *testing.T) {
	cfg := Config{Inicio: "2026-12-16", Fin: "2027-01-14"}

	// Último día DESPUÉS del fin configurado: la ventana
	// venció; el parte lo declara y no suma un ciclo nuevo.
	despues := "'x,01/20/2027,01/20/2027 09:00:00,1,2,30.000\n"
	parte, err := ResumenConsumo([]byte(despues),
		time.Date(2027, 1, 21, 9, 0, 0, 0, time.Local), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(parte, "En lo que va del ciclo") {
		t.Fatalf("tras el fin se inventó un ciclo:\n%s", parte)
	}
	if !strings.Contains(parte, "venc") {
		t.Fatalf("el parte no declara la ventana vencida:\n%s", parte)
	}

	// Último día ANTES del corte viejo (13/11/2026): ninguna
	// ventana conocida lo contiene; no se declara el corte.
	antes := "'x,11/10/2026,11/10/2026 09:00:00,1,2,30.000\n"
	parte, err = ResumenConsumo([]byte(antes),
		time.Date(2026, 11, 11, 9, 0, 0, 0, time.Local), cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(parte, "del 13/11/2026") {
		t.Fatalf("antes del corte se declaró su ventana:\n%s", parte)
	}

	// Configuración a medias o ilegible: error, no regla
	// inventada en silencio.
	for _, mala := range []Config{
		{Inicio: "2026-12-16"},
		{Fin: "2027-01-14"},
		{Inicio: "ayer", Fin: "2027-01-14"},
		{Inicio: "2027-01-14", Fin: "2026-12-16"},
	} {
		if _, err := ResumenConsumo([]byte(despues),
			time.Date(2027, 1, 21, 9, 0, 0, 0, time.Local), mala); err == nil {
			t.Errorf("configuración %+v no dio error", mala)
		}
	}
}

// Las filas descartadas no suman y no se dicen: ilegibles o
// fuera de rango no desaparecen en silencio.
func TestResumenCuentaFilasDescartadas(t *testing.T) {
	csv := "'x,12/16/2026,12/16/2026 09:00:00,1,2,30.000\n" +
		"basura sin columnas\n" +
		"'x,12/17/2026,12/17/2026 09:00:00,1,2,99999.000\n" +
		"'x,99/99/2026,12/17/2026 09:00:00,1,2,10.000\n"
	parte, err := ResumenConsumo([]byte(csv),
		time.Date(2026, 12, 20, 9, 0, 0, 0, time.Local),
		Config{Inicio: "2026-12-16", Fin: "2027-01-14"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(parte, "descartadas") || strings.Contains(parte, "CSV") {
		t.Fatalf("el parte no debe decir las filas descartadas:\n%s", parte)
	}
	if !strings.Contains(parte, "30,00 kWh en 1 días") {
		t.Fatalf("la fila buena debe seguir sumando sola:\n%s", parte)
	}
}

// Una ventana configurada lejana no convierte el corte
// viejo en un ciclo de meses solapado.
func TestResumenVentanaLejanaNoSolapaMeses(t *testing.T) {
	parte, err := ResumenConsumo(
		[]byte("'x,01/10/2027,01/10/2027 09:00:00,1,2,30.000\n"),
		time.Date(2027, 1, 11, 9, 0, 0, 0, time.Local),
		Config{Inicio: "2027-06-16", Fin: "2027-07-15"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(parte, "En lo que va del ciclo") {
		t.Fatalf("ventana de meses inventada:\n%s", parte)
	}
}

// El informe del núcleo se coteja contra la ventana
// pedida: otro ciclo no entra como vigente.
func TestLeerInformeDeOtroCicloSeRechaza(t *testing.T) {
	dir := t.TempDir()
	guion := filepath.Join(dir, "contador-falso")
	contenido := "#!/bin/sh\nprintf '%s' '{\"inicio\":\"2026-11-16\",\"fin\":\"2026-12-15\",\"proyeccion\":1020,\"p_banda\":0.5}'\n"
	if err := os.WriteFile(guion, []byte(contenido), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := Config{Bin: guion, CSV: "datos.csv", Inicio: "2026-12-16", Fin: "2027-01-14"}
	if _, err := Leer(context.Background(), cfg); err == nil {
		t.Fatal("informe de otro ciclo aceptado como vigente")
	}
}
