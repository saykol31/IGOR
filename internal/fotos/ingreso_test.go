package fotos

import (
	"strings"
	"testing"

	"igor/internal/contrato"
)

const detallePrueba = `[duplicadas — ya en Immich, candidatas a trash solo con orden] 2
dup1.jpg
dup2.jpg

[unicas — Immich no las tiene, candidatas a entrar por la puerta] 3
u1/uno.jpg
u1/dos.png
tres.mov

[raras — no son foto ni video, candidatas a trash solo con orden] 1
desktop.ini
`

func TestLeerUnicasSoloSuSeccion(t *testing.T) {
	unicas := LeerUnicas([]byte(detallePrueba))
	if len(unicas) != 3 || unicas[0] != "u1/uno.jpg" || unicas[2] != "tres.mov" {
		t.Fatalf("únicas = %v, quiero las 3 de su sección", unicas)
	}
	if got := LeerUnicas([]byte("sin secciones\n")); len(got) != 0 {
		t.Fatalf("sin sección, cero únicas: %v", got)
	}
}

func TestComprobarCuadra(t *testing.T) {
	antes := contrato.InventarioFotos{Registradas: 6200, EnDisco: 10905, Duplicadas: 230, Unicas: 4466}
	ing := contrato.IngresoFotos{Intentadas: 4466, Subidas: 4466}
	despues := contrato.InventarioFotos{Registradas: 10666, EnDisco: 10905, Duplicadas: 4696, Unicas: 0}
	lineas := Comprobar(antes, despues, ing)
	if len(lineas) != 4 {
		t.Fatalf("4 líneas de comprobación: %d", len(lineas))
	}
	for _, l := range lineas {
		if !strings.Contains(l, "cuadra") || strings.Contains(l, "NO cuadra") {
			t.Errorf("debía cuadrar: %q", l)
		}
	}
}

func TestComprobarDetectaLoQueNoCuadra(t *testing.T) {
	antes := contrato.InventarioFotos{Registradas: 6200, EnDisco: 10905, Duplicadas: 230, Unicas: 4466}
	ing := contrato.IngresoFotos{Intentadas: 4466, Subidas: 4400, Fallidas: 66}
	// Faltan 66 registradas y quedan únicas: no cuadra.
	despues := contrato.InventarioFotos{Registradas: 10600, EnDisco: 10905, Duplicadas: 4630, Unicas: 66}
	lineas := Comprobar(antes, despues, ing)
	conteo := 0
	for _, l := range lineas {
		if strings.Contains(l, "NO cuadra") {
			conteo++
		}
	}
	if conteo == 0 {
		t.Errorf("debía detectar el descuadre: %v", lineas)
	}
}
