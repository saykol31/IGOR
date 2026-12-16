package core

import (
	"strings"
	"testing"
	"time"
)

// Rebanada 4 de medias de la repasada (2026-12-15): el
// extractor reconoce las secciones numeradas del perfil
// real; sin eso devolvía el perfil entero y la identidad
// desbordaba siempre.
func TestExtractoPersonalidadSeccionesNumeradas(t *testing.T) {
	perfil := "1.  IDENTIDAD Y TEMPERAMENTO\n\nhistoria larga que no opera\n\n" +
		"4.  PRINCIPIOS DE CONDUCTA\n\n- No inventar resultados.\n\n" +
		"6.  ACTITUD ANTE EL TRABAJO\n\nfuera del extracto\n\n" +
		"10. FRASE OPERATIVA «calma y método»\n"
	extracto := extractoPersonalidad(perfil)
	if !strings.Contains(extracto, "No inventar resultados") ||
		!strings.Contains(extracto, "FRASE OPERATIVA") {
		t.Fatalf("extracto sin las secciones operativas:\n%s", extracto)
	}
	if strings.Contains(extracto, "historia larga") ||
		strings.Contains(extracto, "fuera del extracto") {
		t.Fatalf("extracto con secciones no operativas:\n%s", extracto)
	}
}

// Una fila futura del crudo no entra al acumulado que come
// el núcleo: el alimentador y el parte juzgan igual.
func TestFilasCrudasRechazaFutura(t *testing.T) {
	manana := time.Now().AddDate(0, 0, 2)
	csv := "'x," + manana.Format("01/02/2006") + "," + manana.Format("01/02/2006") +
		" 09:00:00,1,2,30.000\n"
	if filas := filasCrudas([]byte(csv)); len(filas) != 0 {
		t.Fatalf("fila futura entró al acumulado: %v", filas)
	}
}
