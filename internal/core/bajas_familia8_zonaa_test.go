package core

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Familia 8 zona A: la sombra anota con versión, pregunta
// recortada y secretos redactados; el registro rota al
// pasar el techo en vez de crecer sin cota.
func TestSombraVersionTopeYRedaccion(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sombra.jsonl")
	t.Setenv("IGOR_SOMBRA_RUTA", ruta)
	c := &Coordinador{}
	larga := "mi clave es supersecreta123 " + strings.Repeat("á", 2000) +
		" token=abcdef1234567890 Bearer abcdefghijklmnopqrstuvwx"
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel}, larga)
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	for _, secreto := range []string{"supersecreta123", "abcdef1234567890",
		"abcdefghijklmnopqrstuvwx"} {
		if strings.Contains(string(b), secreto) {
			t.Fatalf("la sombra guardó el secreto %q en crudo: %s", secreto, b)
		}
	}
	var asiento map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(string(b))), &asiento); err != nil {
		t.Fatal(err)
	}
	if asiento["version"] != float64(1) {
		t.Fatalf("sin versión de formato: %v", asiento["version"])
	}
	pregunta, _ := asiento["pregunta"].(string)
	if n := len([]rune(pregunta)); n > 500 {
		t.Fatalf("pregunta sin tope: %d runas", n)
	}
	if asiento["pregunta_truncada"] != true {
		t.Fatalf("recorte sin declarar: %v", asiento)
	}
}

func TestSombraRotaAlPasarElTecho(t *testing.T) {
	dir := t.TempDir()
	ruta := filepath.Join(dir, "sombra.jsonl")
	viejo := strings.Repeat("x", 5*1024*1024+1)
	if err := os.WriteFile(ruta, []byte(viejo), 0o640); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IGOR_SOMBRA_RUTA", ruta)
	c := &Coordinador{}
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel},
		"¿Cómo está Jellyfin?")
	rotado, err := os.ReadFile(ruta + ".1")
	if err != nil {
		t.Fatalf("sin rotación: %v", err)
	}
	if len(rotado) != len(viejo) {
		t.Fatalf("rotado de %d bytes, quiero %d", len(rotado), len(viejo))
	}
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) > 4096 || !strings.Contains(string(b), "parte-estado") {
		t.Fatalf("registro nuevo mal tras rotar: %d bytes: %s", len(b), b)
	}
	// Segunda rotación reemplaza la generación anterior, no
	// acumula generaciones sin cota.
	if err := os.WriteFile(ruta, []byte(viejo), 0o640); err != nil {
		t.Fatal(err)
	}
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel},
		"¿Cómo está Jellyfin?")
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 2 {
		nombres := []string{}
		for _, e := range entradas {
			nombres = append(nombres, e.Name())
		}
		t.Fatalf("generaciones sin cota: %v", nombres)
	}
}

// Sin fsync por pregunta el apéndice sigue siendo una línea
// JSON por asiento y respeta una cola rasgada previa.
func TestSombraApendiceRespetaColaRasgada(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "sombra.jsonl")
	if err := os.WriteFile(ruta, []byte(`{"rasgada":`), 0o640); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IGOR_SOMBRA_RUTA", ruta)
	c := &Coordinador{}
	c.anotarSombraRuta(Peticion{Canal: "api", Quien: QuienEsequiel},
		"¿Cómo está Jellyfin?")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lineas) != 2 {
		t.Fatalf("la línea nueva se pegó a la rasgada: %q", b)
	}
	var asiento map[string]any
	if err := json.Unmarshal([]byte(lineas[1]), &asiento); err != nil {
		t.Fatalf("segunda línea ilegible: %v", err)
	}
}
