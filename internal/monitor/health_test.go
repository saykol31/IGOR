package monitor

import (
	"testing"

	"igor/internal/contrato"
)

// El veredicto de Jellyfin: la sonda sola no declara una
// caída — la declara el cruce de las dos vías.
func TestVeredictoJellyfin(t *testing.T) {
	sondaCaida := contrato.Servicio{Nombre: "jellyfin", Estado: "caido", Detalle: "no responde"}
	corre := &contrato.Servicio{Nombre: "jellyfin", Estado: "activo"}
	parado := &contrato.Servicio{Nombre: "jellyfin", Estado: "caido", Detalle: "el contenedor está exited"}
	sinLeer := &contrato.Servicio{Nombre: "jellyfin", Estado: "desconocido", Detalle: "sin pulso por SSH"}

	// La sonda sana manda: el contenedor ni se mira.
	sana := contrato.Servicio{Nombre: "jellyfin", Estado: "activo"}
	if v := VeredictoJellyfin(sana, parado); v.Estado != "activo" {
		t.Fatalf("sonda activa: %+v", v)
	}
	// Sonda caída y contenedor corriendo: NO es una caída.
	if v := VeredictoJellyfin(sondaCaida, corre); v.Estado != "desconocido" {
		t.Fatalf("la falsa alarma queda en no verificado: %+v", v)
	}
	// Las dos vías caídas: caída verificada.
	if v := VeredictoJellyfin(sondaCaida, parado); v.Estado != "caido" {
		t.Fatalf("dos vías caídas: %+v", v)
	}
	// Sin lectura del brazo, o ilegible: no verificado.
	if v := VeredictoJellyfin(sondaCaida, nil); v.Estado != "desconocido" {
		t.Fatalf("sin brazo: %+v", v)
	}
	if v := VeredictoJellyfin(sondaCaida, sinLeer); v.Estado != "desconocido" {
		t.Fatalf("brazo sin pulso: %+v", v)
	}
}
