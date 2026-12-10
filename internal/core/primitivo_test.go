package core

import (
	"testing"

	"igor/internal/brain"
)

// Rebanada 4: sin servicio del primitivo conectado, la
// formación reticular responde con el respaldo de la
// médula — se avisa, no se despierta al motor, y el
// acontecimiento no se pierde ni el tronco se bloquea.
// La presencia se declara «ausente», con nombre.
func TestClasificarEventoSinPrimitivoCaeAlRespaldo(t *testing.T) {
	c := &Coordinador{}
	v := c.ClasificarEvento(brain.Evento{
		Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 77%",
	})
	if v.Clase != ClaseRespaldoMedula {
		t.Fatalf("clase = %q, se esperaba el respaldo %q", v.Clase, ClaseRespaldoMedula)
	}
	if !v.Avisa || v.Motor {
		t.Fatalf("el respaldo avisa y no despierta al motor; veredicto = %+v", v)
	}
	if estado := c.EstadoPrimitivo(); estado != "ausente" {
		t.Fatalf("sin servicio, la propiocepción debió decir «ausente»; dijo %q", estado)
	}
}
