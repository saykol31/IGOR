package remote

import (
	"strings"
	"testing"
)

func TestComandosDeLanzamiento(t *testing.T) {
	ing := ComandoLanzarIngreso("/Igor/instantaneas", "/srv/disco/immich-library/library")
	for _, pedazo := range []string{
		"nohup /usr/local/bin/recolector",
		"-ingresar",
		"-biblioteca '/srv/disco/immich-library/library'",
		"-salida '/Igor/instantaneas'",
		"ingreso-corrida.log",
		"& echo $!; sleep 2",
		"echo arrancado",
	} {
		if !strings.Contains(ing, pedazo) {
			t.Errorf("el comando de ingreso no contiene %q:\n%s", pedazo, ing)
		}
	}
	inv := ComandoLanzarInventario("/Igor/instantaneas", "/srv/disco/immich-library/library")
	if !strings.Contains(inv, "-fotos") || !strings.Contains(inv, "inventario-corrida.log") {
		t.Errorf("comando de inventario mal formado:\n%s", inv)
	}
	if strings.Contains(inv, "-ingresar") {
		t.Errorf("el inventario no debe llevar -ingresar:\n%s", inv)
	}
}

func TestComandoVigilarNoSeVeASiMismo(t *testing.T) {
	// El patrón entre corchetes no casa con su propio texto:
	// es lo que impide que la vigilia se detecte a sí misma.
	ing := ComandoVigilar(true)
	if !strings.Contains(ing, "recolector -[i]ngresar") {
		t.Errorf("patrón de ingreso sin corchete: %s", ing)
	}
	if strings.Contains(ing, "'recolector -ingresar'") {
		t.Errorf("el patrón sin corchete se detectaría a sí mismo: %s", ing)
	}
	fotos := ComandoVigilar(false)
	if !strings.Contains(fotos, "recolector -[f]otos") {
		t.Errorf("patrón de fotos sin corchete: %s", fotos)
	}
}

func TestInterpretarVigilia(t *testing.T) {
	if !InterpretarVigilia("si\n") {
		t.Error("«si» es corriendo")
	}
	if InterpretarVigilia("no\n") {
		t.Error("«no» es parado")
	}
}

func TestComillarEscapa(t *testing.T) {
	if got := comillar("a'b"); got != `'a'\''b'` {
		t.Errorf("comillar = %q", got)
	}
}
