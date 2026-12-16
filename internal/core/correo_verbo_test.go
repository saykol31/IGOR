package core

import (
	"context"
	"errors"
	"testing"

	"igor/internal/tools/remote"
)

// Caracterización rebanada 5 (2026-12-15): marcar y
// archivar comparten puerta; la autorización actual es
// cualquier texto no vacío, sin decidir identidad aquí.
func TestCorreoVerbosCaracterizacion(t *testing.T) {
	ctx := context.Background()
	for _, caso := range []struct {
		nombre, mano, errorVacio string
		llamar                   func(*Coordinador, string) ([]remote.CorreoResumen, error)
	}{
		{"marcar", "MarcarLeidoCorreo", "marcar exige el fallo por lote de Esequiel, citado en la orden",
			func(c *Coordinador, a string) ([]remote.CorreoResumen, error) {
				return c.MarcarLeidoManos(ctx, "ezekiel", []int{7}, QuienEsequiel, a)
			}},
		{"archivar", "ArchivarCorreo", "archivar exige el fallo por lote de Esequiel, citado en la orden",
			func(c *Coordinador, a string) ([]remote.CorreoResumen, error) {
				return c.ArchivarManos(ctx, "ezekiel", []int{7}, QuienEsequiel, a)
			}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			c := coordinadorCobertura(t)
			brazo := &brazoMentira{correoLista: []remote.CorreoResumen{{UID: 7, Dominio: "example.com"}}}
			c.brazo = brazo
			for _, autorizacion := range []string{"", "  \t "} {
				if _, err := caso.llamar(c, autorizacion); err == nil || err.Error() != caso.errorVacio {
					t.Fatalf("sin autorización: %v", err)
				}
			}
			if brazo.llamo(caso.mano) {
				t.Fatal("sin autorización no debió llegar al brazo")
			}
			lista, err := caso.llamar(c, "fallo citado")
			if err != nil || len(lista) != 1 || lista[0].UID != 7 || !brazo.llamo(caso.mano) {
				t.Fatalf("con autorización: %v %v", lista, err)
			}
			brazo.errPor = map[string]error{caso.mano: errors.New("brazo caído")}
			if lista, err = caso.llamar(c, "fallo citado"); lista != nil || err == nil || err.Error() != "brazo caído" {
				t.Fatalf("error del brazo debe pasar tal cual: %v %v", lista, err)
			}
		})
	}
}
