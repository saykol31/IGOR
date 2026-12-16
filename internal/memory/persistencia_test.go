package memory

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Un encargo compuesto que falla a mitad no deja la mitad
// escrita: la cola de escritura corre en transacción.
func TestEscrituraCompuestaRevierteAlFallar(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		if _, err := db.ExecContext(ctx,
			`INSERT INTO facts (topic, fact, source, learned_at) VALUES (?, ?, ?, ?)`,
			"prueba", "hecho a medias", "test", ahora()); err != nil {
			return err
		}
		return errors.New("corte simulado")
	})
	if err == nil {
		t.Fatal("el encargo debe devolver el error")
	}
	hechos, err := a.HechosPorTema(ctx, "prueba")
	if err != nil || len(hechos) != 0 {
		t.Fatalf("la mitad escrita debió revertir: %v %+v", err, hechos)
	}
}

// Dataset: tras una línea rasgada por corte, el ejemplo
// siguiente no se pega a ella ni se pierde al reabrir.
func TestDatasetLineaRasgadaNoPegaElSiguiente(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "dataset.jsonl")
	if err := os.WriteFile(ruta, []byte("{\"peticion\":\"rasgad"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	ok, err := d.Agregar(Ejemplo{Peticion: "hola", Respuesta: "buenas"})
	if err != nil || !ok {
		t.Fatalf("agregar: %v %v", ok, err)
	}
	d2, err := AbrirDataset(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if d2.Total() != 1 {
		t.Fatalf("al reabrir debe contar 1 ejemplo, cuenta %d", d2.Total())
	}
}
