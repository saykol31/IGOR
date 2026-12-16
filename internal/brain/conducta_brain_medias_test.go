package brain

import (
	"math"
	"strings"
	"testing"
)

// Rebanada 8 de medias: conducta brain.
func TestAprenderVacioNoBorraYSegundoSuma(t *testing.T) {
	p := NuevoPrimitivo(0.5)
	p.Aprender([]Ejemplo{
		{Evento: Evento{Tipo: "disco", Origen: "recolector", Texto: "disco lleno al limite"}, Clase: ClaseDiscoLimite},
		{Evento: Evento{Tipo: "disco", Origen: "recolector", Texto: "disco lleno casi"}, Clase: ClaseDiscoLimite},
	})
	ev := Evento{Tipo: "disco", Origen: "recolector", Texto: "disco lleno al limite"}
	if v := p.Clasificar(ev); v.Clase != ClaseDiscoLimite {
		t.Fatalf("antes: %v", v)
	}
	p.Aprender(nil)
	if v := p.Clasificar(ev); v.Clase != ClaseDiscoLimite {
		t.Fatalf("Aprender(nil) borró lo aprendido: %v", v)
	}
	p.Aprender([]Ejemplo{
		{Evento: Evento{Tipo: "correo", Origen: "poste", Texto: "correo nuevo en buzon"}, Clase: ClaseCorreo},
		{Evento: Evento{Tipo: "correo", Origen: "poste", Texto: "correo nuevo hoy"}, Clase: ClaseCorreo},
	})
	if v := p.Clasificar(ev); v.Clase != ClaseDiscoLimite {
		t.Fatalf("segundo Aprender olvidó la primera clase: %v", v)
	}
}

func TestEmpateDeterminista(t *testing.T) {
	// Dos clases con el mismo corpus: empate exacto, gana la
	// primera alfabética siempre, no la que dé el mapa.
	for i := 0; i < 50; i++ {
		p := NuevoPrimitivo(0.4)
		ej := []Ejemplo{}
		for _, cl := range []string{ClaseNormal, ClaseCorreo} {
			ej = append(ej,
				Ejemplo{Evento: Evento{Tipo: "x", Origen: "y", Texto: "mismo texto aqui"}, Clase: cl},
				Ejemplo{Evento: Evento{Tipo: "x", Origen: "y", Texto: "mismo texto aqui"}, Clase: cl})
		}
		p.Aprender(ej)
		v := p.Clasificar(Evento{Tipo: "x", Origen: "y", Texto: "mismo texto aqui"})
		if v.Clase != ClaseCorreo { // correo < normal alfabéticamente
			t.Fatalf("empate no determinista o no alfabético: %v", v)
		}
	}
}

func TestPerdidaClaseDesconocidaNoMiente(t *testing.T) {
	indice := map[string]int{ClaseNormal: 0, ClaseCorreo: 1}
	probs := func(Ejemplo) ([]float64, bool) { return []float64{0.99, 0.01}, true }
	total, usados := perdidaSuma([]Ejemplo{{Clase: "clase-que-no-existe"}}, indice, probs)
	if usados != 1 || total < 20 || math.IsNaN(total) {
		t.Fatalf("clase desconocida debe penalizar fuerte: total=%v usados=%d", total, usados)
	}
}

func TestModeloCoincidePorTokens(t *testing.T) {
	casos := []struct {
		nombre, formato, servido string
		esperado                 bool
	}{
		{"Qwen3-4B", "GGUF Q4_K_M", "/modelos/Qwen340B-Instruct-Q4_K_M.gguf", false},
		{"Qwen3-4B-Instruct-2507", "GGUF Q4_K_M", "/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf", true},
		{"", "", "/modelos/lo-que-sea.gguf", false},
		{"Qwen3-4B", "GGUF Q4_K_M", "/modelos/Qwen3-4B-Q4_K_MX.gguf", false},
	}
	for _, c := range casos {
		if got := modeloCoincide(c.nombre, c.formato, c.servido); got != c.esperado {
			t.Fatalf("modeloCoincide(%q,%q,%q)=%v esperado %v", c.nombre, c.formato, c.servido, got, c.esperado)
		}
	}
}

func TestTruncacionConservaSobre(t *testing.T) {
	ev := Evento{Tipo: "disco", Origen: "recolector", Texto: strings.Repeat("palabra ", 200) + "final"}
	vocab := NuevoVocabulario([]string{Serializar(ev)})
	ids := tokensCortados(vocab, ev, 32)
	if len(ids) != 32 {
		t.Fatalf("len=%d", len(ids))
	}
	// El sobre (ini, tipo, disco, origen, recolector, texto)
	// debe seguir al principio y el cierre al final.
	sobre := IDs(vocab, Tokenizar(Serializar(Evento{Tipo: "disco", Origen: "recolector"})))
	sobre = sobre[:len(sobre)-1] // sin <fin>
	for i, id := range sobre {
		if ids[i] != id {
			t.Fatalf("sobre perdido en %d: ids=%v sobre=%v", i, ids, sobre)
		}
	}
	if ids[len(ids)-1] != vocab[TokenFin] {
		t.Fatalf("sin cierre: %v", ids)
	}
}
