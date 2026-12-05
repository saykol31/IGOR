package core

import (
	"context"
	"path/filepath"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
)

// M: tras un reinicio (mapa vacío), conversacionDe resucita
// el hilo guardado del mismo canal y persona en vez de
// abrir una conversación nueva: la ventana reciente no
// nace vacía.
func TestConversacionDeResucitaElHilo(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	ctx := context.Background()
	clave := "api|" + contrato.QuienEsequiel
	vieja, err := mem.NuevaConversacion(ctx, clave)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mem.AnotarMensaje(ctx, vieja, "usuario", "¿cuál es la IP de la Legion?"); err != nil {
		t.Fatal(err)
	}
	// Un coordinador recién nacido: su mapa está vacío.
	c := &Coordinador{
		memoria:        mem,
		log:            BitacoraEnMemoria(nil),
		conversaciones: map[string]int64{},
	}
	pet := Peticion{Canal: "api", Quien: contrato.QuienEsequiel}
	if got := c.conversacionDe(ctx, pet); got != vieja {
		t.Fatalf("el hilo debía resucitar (%d), llegó %d", vieja, got)
	}
	// Otro interlocutor en el mismo canal abre el suyo.
	otra := Peticion{Canal: "api", Quien: contrato.QuienMuse}
	if got := c.conversacionDe(ctx, otra); got == vieja || got == 0 {
		t.Fatalf("otro interlocutor, otro hilo: llegó %d", got)
	}
}
