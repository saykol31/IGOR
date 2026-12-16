package core

import (
	"context"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Reparada alta 1: identidad obligatoria (Esequiel o Muse
// con delegación) y fallo citado; "ok" sin identidad no.
func TestCorreoAutorizacionExigeIdentidad(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	brazo := &brazoMentira{correoLista: []remote.CorreoResumen{{UID: 7, Dominio: "example.com"}}}
	c.brazo = brazo
	if _, err := c.ArchivarManos(ctx, "ezekiel", []int{7}, "", "ok"); err == nil {
		t.Fatal("sin identidad no archiva")
	}
	if _, err := c.ArchivarManos(ctx, "ezekiel", []int{7}, "sistema", "ok"); err == nil {
		t.Fatal("sistema no archiva")
	}
	if brazo.llamo("ArchivarCorreo") {
		t.Fatal("sin identidad no llega al brazo")
	}
	if _, err := c.ArchivarManos(ctx, "ezekiel", []int{7}, QuienMuse, "fallo de Esequiel por lote"); err != nil {
		t.Fatalf("Muse con delegación y fallo citado: %v", err)
	}
	if _, err := c.MarcarLeidoManos(ctx, "ezekiel", []int{7}, QuienEsequiel, ""); err == nil {
		t.Fatal("sin fallo citado no marca")
	}
}

// Reparada alta 10: la edad es del dato; refijar el mismo
// parte no cambia su fecha (probado en memory) y el vigía
// sigue avisando con la fecha vieja.
func TestVigiaParteViejoSigueAvisando(t *testing.T) {
	ahora := time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC)
	est := estadoVigiaPartes{Propuestas: map[string]propuestaParte{}}
	viejo := map[string]time.Time{"censo": ahora.Add(-30 * 24 * time.Hour)}
	if avisos := juzgarPartes(viejo, &est, ahora); len(avisos) != 1 {
		t.Fatalf("parte de 30 días debe avisar: %v", avisos)
	}
	if avisos := juzgarPartes(viejo, &est, ahora.Add(time.Hour)); len(avisos) != 0 || len(est.Propuestas) != 1 {
		t.Fatalf("propuesta viva sin duplicar aviso: %v %v", avisos, est.Propuestas)
	}
}
