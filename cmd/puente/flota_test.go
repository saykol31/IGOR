// Pruebas del entorno del hijo con flota propia.
package main

import (
	"strings"
	"testing"
)

func TestEntornoHijo(t *testing.T) {
	sin := entornoHijo("/carpeta", "", "casa.penabarro")
	for _, e := range sin {
		if strings.HasPrefix(e, "STATUS_FLEET") {
			t.Fatalf("sin -flota no debe haber STATUS_FLEET*: %s", e)
		}
	}
	con := entornoHijo("/carpeta", "/Igor/puente/flota.json", "casa.penabarro")
	archivo, nombre := false, false
	for _, e := range con {
		if e == "STATUS_FLEET_CONFIG_FILE=/Igor/puente/flota.json" {
			archivo = true
		}
		if e == "STATUS_FLEET=casa.penabarro" {
			nombre = true
		}
	}
	if !archivo || !nombre {
		t.Fatalf("con -flota faltan variables: archivo=%v nombre=%v", archivo, nombre)
	}
}
