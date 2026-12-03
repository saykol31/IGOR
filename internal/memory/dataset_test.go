package memory

import (
	"bufio"
	"os"
	"path/filepath"
	"testing"
)

// La pieza del dataset: un ejemplo entra una sola vez, la
// deduplicación sobrevive a reabrir el archivo, y el JSONL
// queda legible línea a línea para el entrenamiento futuro.
func TestDatasetSinDuplicados(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("abrir: %v", err)
	}
	e := Ejemplo{Quien: "esequiel", Canal: "api", Origen: "marcada",
		Sistema: "eres Igor", Peticion: "¿cómo está la casa?", Respuesta: "Todo en orden."}
	if ok, err := d.Agregar(e); err != nil || !ok {
		t.Fatalf("primer ejemplo: ok=%v err=%v", ok, err)
	}
	if ok, err := d.Agregar(e); err != nil || ok {
		t.Fatalf("duplicado: ok=%v err=%v (debía rechazarse sin error)", ok, err)
	}
	if d.Total() != 1 {
		t.Fatalf("total %d, se esperaba 1", d.Total())
	}

	// Reabrir: la huella sigue viva, el duplicado sigue fuera.
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	if d2.Total() != 1 {
		t.Fatalf("tras reabrir, total %d, se esperaba 1", d2.Total())
	}
	if ok, err := d2.Agregar(e); err != nil || ok {
		t.Fatalf("duplicado tras reabrir: ok=%v err=%v", ok, err)
	}
	e2 := e
	e2.Respuesta = "Todo en orden, amo."
	if ok, err := d2.Agregar(e2); err != nil || !ok {
		t.Fatalf("segundo ejemplo distinto: ok=%v err=%v", ok, err)
	}

	// El archivo: dos líneas, cada una un JSON completo.
	f, err := os.Open(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lineas := 0
	esc := bufio.NewScanner(f)
	esc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for esc.Scan() {
		lineas++
	}
	if lineas != 2 {
		t.Fatalf("el archivo tiene %d líneas, se esperaban 2", lineas)
	}
}
