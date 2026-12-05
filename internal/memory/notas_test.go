package memory

import (
	"context"
	"testing"
)

// La nota de Igor: se guarda con su clase y se encuentra
// por sus palabras, separada de mensajes y documentos.
func TestIndexarNotaSeEncuentra(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	if err := a.IndexarNota(ctx, "nota-1",
		"Nota del viernes (de Esequiel): el DVR queda con la IP fija."); err != nil {
		t.Fatal(err)
	}
	res, err := a.Buscar(ctx, "DVR", 5)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 1 || res[0].Clase != "nota" || res[0].Ref != "nota-1" {
		t.Fatalf("la nota debía encontrarse con su clase: %+v", res)
	}
}
