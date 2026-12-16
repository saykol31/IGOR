package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bajas familia 9: si una ruta de salida coincide con una de
// entrada, se para antes de tocar nada: entrenar no puede
// comerse el corpus ni la cuarentena que lo crió.
func TestValidarRutasCoincidentes(t *testing.T) {
	dir := t.TempDir()
	corpus := filepath.Join(dir, "corpus.jsonl")
	cuarentena := filepath.Join(dir, "cuarentena.jsonl")
	salida := filepath.Join(dir, "cerebro.prim")
	tarjeta := salida + ".tarjeta.json"
	for _, ruta := range []string{corpus, cuarentena} {
		if err := os.WriteFile(ruta, []byte("{}\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := validarRutas(corpus, cuarentena, salida, tarjeta); err != nil {
		t.Fatalf("rutas distintas debieron valer: %v", err)
	}
	if err := validarRutas(corpus, "", salida, tarjeta); err != nil {
		t.Fatalf("sin cuarentena debió valer: %v", err)
	}
	casos := []struct {
		nombre                          string
		corpus, cuarentena, salida, tar string
	}{
		{"pesos sobre el corpus", corpus, cuarentena, corpus, tarjeta},
		{"pesos sobre la cuarentena", corpus, cuarentena, cuarentena, tarjeta},
		{"tarjeta sobre el corpus", corpus, cuarentena, salida, corpus},
		{"tarjeta sobre la cuarentena", corpus, cuarentena, salida, cuarentena},
		{"tarjeta sobre los pesos", corpus, cuarentena, salida, salida},
		{"pesos sobre el corpus con ./", corpus, cuarentena, dir + "/./corpus.jsonl", tarjeta},
	}
	for _, c := range casos {
		if err := validarRutas(c.corpus, c.cuarentena, c.salida, c.tar); err == nil {
			t.Fatalf("%s: debió ser error antes de tocar nada", c.nombre)
		}
	}
	// El mismo archivo por enlace simbólico también coincide,
	// aunque las rutas escritas sean distintas.
	enlace := filepath.Join(dir, "enlace.prim")
	if err := os.Symlink(corpus, enlace); err != nil {
		t.Fatal(err)
	}
	if err := validarRutas(corpus, cuarentena, enlace, tarjeta); err == nil {
		t.Fatal("salida enlazada al corpus debió ser error")
	}
	// Y por enlace duro, que ni el nombre ni el destino delatan.
	duro := filepath.Join(dir, "duro.prim")
	if err := os.Link(corpus, duro); err != nil {
		t.Fatal(err)
	}
	if err := validarRutas(corpus, cuarentena, duro, tarjeta); err == nil {
		t.Fatal("salida con enlace duro al corpus debió ser error")
	}
}

func tarjetaDePrueba(inicial, final float64) tarjeta {
	return tarjeta{
		Fecha:          "2026-12-15T00:00:00Z",
		Corpus:         "corpus.jsonl",
		PerdidaInicial: inicial,
		PerdidaFinal:   final,
	}
}

// Bajas familia 9: con la pérdida en NaN o Inf no quedan pesos
// huérfanos sin tarjeta: no se escribe ninguno de los dos y el
// error lo nombra. Antes los pesos nacían y el JSON de la
// tarjeta moría al codificar el NaN.
func TestPublicarPerdidaNoFinitaNoDejaPesos(t *testing.T) {
	for _, perdida := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		dir := t.TempDir()
		salida := filepath.Join(dir, "cerebro.prim")
		rutaTarjeta := salida + ".tarjeta.json"
		guardado := false
		guardar := func(ruta string) error {
			guardado = true
			return os.WriteFile(ruta, []byte("pesos"), 0o644)
		}
		err := publicarResultados(tarjetaDePrueba(1.5, perdida), salida, rutaTarjeta, true, guardar)
		if err == nil || !strings.Contains(err.Error(), "no finita") {
			t.Fatalf("pérdida %v: debió ser error nombrado: %v", perdida, err)
		}
		if guardado {
			t.Fatalf("pérdida %v: los pesos no debieron ni intentarse", perdida)
		}
		for _, ruta := range []string{salida, rutaTarjeta} {
			if _, err := os.Stat(ruta); !os.IsNotExist(err) {
				t.Fatalf("pérdida %v: no debió quedar %s", perdida, ruta)
			}
		}
	}
	// La pérdida inicial no finita también para, aunque la
	// final parezca sana.
	dir := t.TempDir()
	salida := filepath.Join(dir, "cerebro.prim")
	guardar := func(ruta string) error { return os.WriteFile(ruta, []byte("pesos"), 0o644) }
	if err := publicarResultados(tarjetaDePrueba(math.NaN(), 0.5), salida, salida+".tarjeta.json", true, guardar); err == nil {
		t.Fatal("pérdida inicial NaN debió ser error")
	}
	if _, err := os.Stat(salida); !os.IsNotExist(err) {
		t.Fatal("con pérdida inicial NaN no debieron quedar pesos")
	}
}

// Bajas familia 9: pesos y tarjeta nacen juntos o ninguno. Si
// la tarjeta no se puede escribir, los pesos recién escritos se
// retiran; si los pesos fallan a medias, tampoco queda el
// pedazo sin tarjeta.
func TestPublicarJuntosONinguno(t *testing.T) {
	guardarBien := func(ruta string) error { return os.WriteFile(ruta, []byte("pesos"), 0o644) }

	dir := t.TempDir()
	salida := filepath.Join(dir, "cerebro.prim")
	rutaTarjeta := salida + ".tarjeta.json"
	if err := publicarResultados(tarjetaDePrueba(1.5, 0.5), salida, rutaTarjeta, true, guardarBien); err != nil {
		t.Fatalf("publicar bien debió valer: %v", err)
	}
	for _, ruta := range []string{salida, rutaTarjeta} {
		if _, err := os.Stat(ruta); err != nil {
			t.Fatalf("debió existir %s: %v", ruta, err)
		}
	}
	crudo, err := os.ReadFile(rutaTarjeta)
	if err != nil || !strings.Contains(string(crudo), salida) {
		t.Fatalf("la tarjeta debió nombrar los pesos: %s %v", crudo, err)
	}

	// Tarjeta imposible (directorio que no existe): los pesos
	// recién escritos se retiran, no quedan huérfanos.
	dir = t.TempDir()
	salida = filepath.Join(dir, "cerebro.prim")
	rutaTarjeta = filepath.Join(dir, "no-existe", "tarjeta.json")
	if err := publicarResultados(tarjetaDePrueba(1.5, 0.5), salida, rutaTarjeta, true, guardarBien); err == nil {
		t.Fatal("tarjeta imposible debió ser error")
	}
	if _, err := os.Stat(salida); !os.IsNotExist(err) {
		t.Fatal("sin tarjeta no debieron quedar pesos huérfanos")
	}

	// Pesos que fallan a medias: el pedazo escrito se retira y
	// no nace tarjeta que lo ampare.
	dir = t.TempDir()
	salida = filepath.Join(dir, "cerebro.prim")
	rutaTarjeta = salida + ".tarjeta.json"
	guardarMal := func(ruta string) error {
		_ = os.WriteFile(ruta, []byte("pedazo"), 0o644)
		return fmt.Errorf("disco lleno")
	}
	if err := publicarResultados(tarjetaDePrueba(1.5, 0.5), salida, rutaTarjeta, true, guardarMal); err == nil {
		t.Fatal("pesos a medias debió ser error")
	}
	for _, ruta := range []string{salida, rutaTarjeta} {
		if _, err := os.Stat(ruta); !os.IsNotExist(err) {
			t.Fatalf("con pesos a medias no debió quedar %s", ruta)
		}
	}

	// Tabla no pasada: solo nace la tarjeta, como siempre.
	dir = t.TempDir()
	salida = filepath.Join(dir, "cerebro.prim")
	rutaTarjeta = salida + ".tarjeta.json"
	if err := publicarResultados(tarjetaDePrueba(1.5, 0.5), salida, rutaTarjeta, false, guardarBien); err != nil {
		t.Fatalf("sin tabla la tarjeta debió nacer igual: %v", err)
	}
	if _, err := os.Stat(salida); !os.IsNotExist(err) {
		t.Fatal("sin tabla no debieron nacer pesos")
	}
	if _, err := os.Stat(rutaTarjeta); err != nil {
		t.Fatalf("sin tabla la tarjeta debió existir: %v", err)
	}
}
