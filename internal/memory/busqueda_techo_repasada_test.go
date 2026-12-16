package memory

import (
	"context"
	"fmt"
	"testing"
)

// Rebanada 5 medias repasada (API/tools): búsqueda sin
// techo. La API pasa el limite de la query tal cual; pedir
// 100000 devolvía todo el índice con su contenido entero.
func TestBuscarTieneTecho(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	for i := 0; i < 150; i++ {
		if err := a.Indexar(ctx, "nota", fmt.Sprint(i),
			fmt.Sprintf("zorzal numero %d en el patio", i)); err != nil {
			t.Fatal(err)
		}
	}
	hallazgos, err := a.Buscar(ctx, "zorzal", 100000)
	if err != nil {
		t.Fatal(err)
	}
	if len(hallazgos) > 100 {
		t.Fatalf("sin techo: volvieron %d hallazgos", len(hallazgos))
	}
	if len(hallazgos) == 0 {
		t.Fatal("el techo no debe vaciar la búsqueda")
	}
}
