package core

import (
	"testing"
	"time"
)

func TestArrendamientoYCercado(t *testing.T) {
	a := NuevoArrendamiento()
	epoca1, ok := a.Reclamar("legion", time.Minute)
	if !ok || epoca1 != 1 {
		t.Fatalf("el primer reclamo debe dar la época 1: %d %v", epoca1, ok)
	}
	// El suplente no asciende mientras el titular vive.
	if _, ok := a.Reclamar("msi", time.Minute); ok {
		t.Fatal("el suplente no debe ascender con el arrendamiento vivo")
	}
	// Un latido de época vieja no renueva.
	if a.Latido("legion", 99, time.Minute) {
		t.Fatal("un latido con época falsa no debe renovar")
	}
	if !a.Vigente(epoca1) {
		t.Fatal("la época del titular debe estar vigente")
	}
	// Caducado el plazo, el suplente asciende y la época sube:
	// las escrituras de la época vieja quedan cercadas.
	a.expira = time.Now().Add(-time.Second)
	epoca2, ok := a.Reclamar("msi", time.Minute)
	if !ok || epoca2 <= epoca1 {
		t.Fatalf("el ascenso debe subir la época: %d %v", epoca2, ok)
	}
	if a.Vigente(epoca1) {
		t.Fatal("la época vieja debe quedar cercada tras el ascenso")
	}
}
