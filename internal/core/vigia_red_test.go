package core

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
)

// El vigía de la red (fallo del 2026-12-04): las tres
// reglas del cruce contra la libreta.

const casaDePrueba = "# HOUSE.md\n" +
	"- El router de AT&T está en 192.168.1.254, MAC e0:22:02:29:84:11.\n" +
	"- El iPad de Dafne está en 192.168.1.78, MAC 1a:e4:48:ca:82:0b.\n" +
	"- Una viñeta sin MAC no es una ficha de red.\n"

func TestLeerLibreta(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "HOUSE.md"), []byte(casaDePrueba), 0o644); err != nil {
		t.Fatal(err)
	}
	libreta, err := leerLibreta(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(libreta) != 2 {
		t.Fatalf("la libreta debe tener 2 fichas con MAC, tiene %d", len(libreta))
	}
	if !macEnLibreta(libreta, "1a:e4:48:ca:82:0b") {
		t.Error("la MAC del iPad debe estar en la libreta")
	}
	if nombreConocido("iPad", libreta) {
		t.Error("iPad genérico no es identidad (repasada 2026-12-15)")
	}
	if !nombreConocido("iPad de Dafne", libreta) {
		t.Error("el nombre distintivo debe conocerse por la libreta")
	}
	if nombreConocido("unknown341513BBE526", libreta) {
		t.Error("un raspado unknown nunca es un nombre conocido")
	}
}

func TestClasificarCensoTresReglas(t *testing.T) {
	libreta := []entradaLibreta{
		{texto: "el ipad de dafne está en 192.168.1.78, mac 1a:e4:48:ca:82:0b", macs: []string{"1a:e4:48:ca:82:0b"}},
	}
	est := estadoRed{
		Aprendidas: map[string]string{},
		Pendientes: map[string]sospechosoRed{},
		Alertados:  map[string]string{},
	}
	censo1 := contrato.CensoRed{Fecha: "2026-12-04T19:00:00-06:00", Dispositivos: []contrato.DispositivoRed{
		{IP: "192.168.1.78", MAC: "1a:e4:48:ca:82:0b", Nombre: "iPad de Dafne"}, // piso 1: MAC conocida
		{IP: "192.168.1.80", MAC: "aa:bb:cc:dd:ee:ff", Nombre: "iPad de Dafne"}, // piso 2: nombre conocido, MAC rotada
		{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"},      // piso 3: sospechoso, primera vista
	}}
	if alertas := clasificarCenso(censo1, libreta, &est); len(alertas) != 0 {
		t.Fatalf("a la primera vista nadie alerta: %v", alertas)
	}
	if _, ok := est.Aprendidas["aa:bb:cc:dd:ee:ff"]; !ok {
		t.Error("la MAC rotada del iPad debe quedar aprendida")
	}
	if _, ok := est.Pendientes["11:22:33:44:55:66"]; !ok {
		t.Fatal("el desconocido debe quedar pendiente")
	}
	censo2 := contrato.CensoRed{Fecha: "2026-12-04T19:05:00-06:00", Dispositivos: []contrato.DispositivoRed{
		{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"},
		{IP: "192.168.1.80", MAC: "aa:bb:cc:dd:ee:ff", Nombre: "iPad de Dafne"},
	}}
	alertas := clasificarCenso(censo2, libreta, &est)
	if len(alertas) != 1 || alertas[0].MAC != "11:22:33:44:55:66" {
		t.Fatalf("a la segunda vista seguida, una alerta del desconocido: %v", alertas)
	}
	// Tercera vista: ya alertado, no se repite.
	if alertas := clasificarCenso(censo2, libreta, &est); len(alertas) != 0 {
		t.Fatalf("la alerta no se repite mientras sigue: %v", alertas)
	}
	// Si se va, la cuenta se borra: al volver empieza de cero.
	censoVacio := contrato.CensoRed{Fecha: "2026-12-04T19:10:00-06:00"}
	clasificarCenso(censoVacio, libreta, &est)
	if len(est.Pendientes) != 0 || len(est.Alertados) != 0 {
		t.Fatalf("sin el aparato, pendientes y alertados se limpian: %v %v", est.Pendientes, est.Alertados)
	}
}

func TestEstadoRedSeGuardaYSeCarga(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	c := &Coordinador{memoria: mem}
	ctx := context.Background()
	e := c.cargarEstadoRed(ctx)
	e.Aprendidas["aa:bb:cc:dd:ee:ff"] = "iPad"
	c.guardarEstadoRed(ctx, e)
	o := c.cargarEstadoRed(ctx)
	if o.Aprendidas["aa:bb:cc:dd:ee:ff"] != "iPad" {
		t.Fatalf("el estado del vigía debe sobrevivir a la ronda: %v", o.Aprendidas)
	}
}
