package core

import (
	"context"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
)

// M-04: por el mismo canal («api») entran dos personas, y
// cada una tiene SU conversación: el historial reciente de
// uno no se mezcla en el contexto del otro.
func TestConversacionPorPersonaNoPorCanal(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	c := &Coordinador{memoria: mem, conversaciones: map[string]int64{}}
	ctx := context.Background()
	deEsequiel := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienEsequiel})
	deClaude := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienMuse})
	if deEsequiel == 0 || deClaude == 0 || deEsequiel == deClaude {
		t.Fatalf("cada persona, su conversación: esequiel=%d claude=%d", deEsequiel, deClaude)
	}
	if otra := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienEsequiel}); otra != deEsequiel {
		t.Fatalf("la misma persona en el mismo canal sigue en su conversación: %d != %d", otra, deEsequiel)
	}
}
