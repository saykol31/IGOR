package core

import (
	"strings"
	"testing"
)

func TestRespuestaDeOjos(t *testing.T) {
	casos := []struct {
		texto    string
		esperado string
		ok       bool
	}{
		{"[veo a ESEQUIEL (0.69) ] Igor, dime quién soy yo.",
			"Eres Esequiel.", true},
		{"[veo a JOLY (0.56) ] ¿a quién ves?",
			"Veo a Joly.", true},
		{"[veo a ESEQUIEL (0.69) ] ¿cuántos correos tengo?",
			"", false},
		{"dime quién soy yo", "", false},
	}
	for _, caso := range casos {
		respuesta, ok := respuestaDeOjos(Peticion{Canal: "telefono", Quien: QuienEsequiel}, caso.texto,
			strings.ToLower(caso.texto))
		if ok != caso.ok || respuesta != caso.esperado {
			t.Errorf("%q: %q %v, esperado %q %v",
				caso.texto, respuesta, ok,
				caso.esperado, caso.ok)
		}
	}
}
