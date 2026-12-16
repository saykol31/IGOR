package core

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// El examen del vigía del correo: el desconocido con 5
// en la semana propone una vez, el clasificado calla, el
// recordatorio espera tres días y la libreta manda.

func TestJuzgarRemitentes(t *testing.T) {
	ahora := time.Date(2026, 12, 10, 23, 30, 0, 0, time.UTC)
	est := estadoVigiaCorreo{Propuestas: map[string]propuestaRemitente{}}
	cuentas := map[string]int{
		"bestegg.com":   6,
		"smart-tag.net": 13,
		"raro.com":      4,
	}
	conocidos := map[string]bool{"smart-tag.net": true}
	avisos := juzgarRemitentes(cuentas, conocidos, &est, ahora)
	if len(avisos) != 1 || avisos[0].Dominio != "bestegg.com" || avisos[0].Correos != 6 {
		t.Fatalf("primera propuesta mal: %+v", avisos)
	}
	if avisos := juzgarRemitentes(cuentas, conocidos, &est, ahora.Add(time.Hour)); len(avisos) != 0 {
		t.Fatalf("la propuesta se repitió sin esperar: %+v", avisos)
	}
	avisos = juzgarRemitentes(cuentas, conocidos, &est, ahora.Add(3*24*time.Hour))
	if len(avisos) != 1 || !avisos[0].Recordatorio {
		t.Fatalf("recordatorio mal: %+v", avisos)
	}
	// Clasificado en la libreta: la propuesta muere.
	conocidos["bestegg.com"] = true
	if avisos := juzgarRemitentes(cuentas, conocidos, &est, ahora.Add(6*24*time.Hour)); len(avisos) != 0 {
		t.Fatalf("clasificado siguió avisando: %+v", avisos)
	}
	if _, viva := est.Propuestas["bestegg.com"]; viva {
		t.Fatal("la propuesta sobrevivió a la clasificación")
	}
}

func TestLeerLibretaRemitentes(t *testing.T) {
	dir := t.TempDir()
	libreta := "# Remitentes clasificados\n- smart-tag.net — importante, el bus de las niñas\n- mail.bestegg.com — ruido, puerta cerrada\n"
	if err := os.WriteFile(filepath.Join(dir, "REMITENTES.md"), []byte(libreta), 0o644); err != nil {
		t.Fatal(err)
	}
	conocidos, err := leerLibretaRemitentes(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !conocidos["smart-tag.net"] || !conocidos["mail.bestegg.com"] {
		t.Fatalf("libreta mal leída: %v", conocidos)
	}
}
