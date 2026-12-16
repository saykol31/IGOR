package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bajas familia 8 (zona C): el dataset escribía sin techo y
// un ejemplo de más de 4 MiB dejaba el archivo ilegible al
// reabrir (el escáner de AbrirDataset topa en 4 MiB). El
// ejemplo desbocado se rechaza al escribir, sin tocar el
// archivo ni el registro.
func TestDatasetEjemploDesbocadoSeRechaza(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	grande := Ejemplo{Quien: "esequiel", Canal: "api", Origen: "marcada",
		Peticion: "¿y esto?", Respuesta: strings.Repeat("x", 5<<20)}
	if ok, err := d.Agregar(grande); err == nil || ok {
		t.Fatalf("ejemplo de 5 MiB: ok=%v err=%v, quiero rechazo con error", ok, err)
	}
	if d.Total() != 0 {
		t.Fatalf("total %d tras el rechazo, quiero 0", d.Total())
	}
	// El mismo intercambio en pequeño sí entra: el rechazo no
	// lo marcó como visto.
	grande.Respuesta = "corta"
	if ok, err := d.Agregar(grande); err != nil || !ok {
		t.Fatalf("ejemplo pequeño tras el rechazo: ok=%v err=%v", ok, err)
	}
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	if d2.Total() != 1 {
		t.Fatalf("tras reabrir, total %d, quiero 1", d2.Total())
	}
}

// Bajas familia 8: un dataset que ya trae una línea de más
// de 4 MiB (escrita antes del techo) no debe tumbar la
// apertura entera: esa línea se salta, como las ilegibles,
// y el resto se lee.
func TestDatasetLineaDesbocadaSeSaltaAlAbrir(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	buena := `{"fecha":"2026-12-15T00:00:00Z","quien":"esequiel","canal":"api","origen":"marcada","sistema":"s","peticion":"una","respuesta":"bien"}`
	grande := `{"fecha":"2026-12-15T00:00:00Z","quien":"esequiel","canal":"api","origen":"marcada","sistema":"s","peticion":"grande","respuesta":"` +
		strings.Repeat("x", 5<<20) + `"}`
	contenido := buena + "\n" + grande + "\n" +
		strings.Replace(buena, `"una"`, `"dos"`, 1) + "\n"
	if err := os.WriteFile(ruta, []byte(contenido), 0o640); err != nil {
		t.Fatal(err)
	}
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("abrir con una línea desbocada: %v", err)
	}
	if d.Total() != 2 {
		t.Fatalf("total %d, quiero 2 (la desbocada se salta)", d.Total())
	}
}

// Bajas familia 8 (guarda): un ejemplo grande pero bajo el
// techo entra y sobrevive a reabrir.
func TestDatasetEjemploGrandeBajoTecho(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	e := Ejemplo{Quien: "esequiel", Canal: "api", Origen: "marcada",
		Peticion: "larga", Respuesta: strings.Repeat("y", 1<<20)}
	if ok, err := d.Agregar(e); err != nil || !ok {
		t.Fatalf("ejemplo de 1 MiB: ok=%v err=%v", ok, err)
	}
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	if d2.Total() != 1 {
		t.Fatalf("tras reabrir, total %d, quiero 1", d2.Total())
	}
}

// Bajas familia 8 (borde): una línea de exactamente el
// techo, con su salto, se lee al reabrir: el techo es del
// ejemplo, no del salto que lo cierra.
func TestDatasetLineaExactaEnElTecho(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	prefijo := `{"fecha":"2026-12-15T00:00:00Z","quien":"esequiel","canal":"api","origen":"marcada","sistema":"s","peticion":"borde","respuesta":"`
	sufijo := `"}`
	linea := prefijo + strings.Repeat("z", techoLineaDataset-len(prefijo)-len(sufijo)) + sufijo
	if len(linea) != techoLineaDataset {
		t.Fatalf("línea de %d bytes, quiero %d", len(linea), techoLineaDataset)
	}
	if err := os.WriteFile(ruta, []byte(linea+"\n"), 0o640); err != nil {
		t.Fatal(err)
	}
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if d.Total() != 1 {
		t.Fatalf("total %d, quiero 1 (la línea en el techo se lee)", d.Total())
	}
}
