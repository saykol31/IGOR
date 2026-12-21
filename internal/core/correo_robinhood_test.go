package core

import (
	"context"
	"testing"

	"igor/internal/tools/remote"
)

// Fallo de Esequiel, 2026-12-16: «bloquea todo lo que
// llegue diciendo Robin Hood». Auto-archivo solo de la
// marca robinhood con dominio discordante, en el refresco
// horario; nunca borrar, smart-tag intocable, otra marca
// phishing no se toca sin fallo propio.
func TestAutoArchivaSoloRobinhoodDiscordante(t *testing.T) {
	brazo := &brazoMentira{
		buzones: []remote.BuzonCorreo{{Usuario: "ezekiel", Total: 5, Hoy: 5, SinLeer: 5}},
		correoLista: []remote.CorreoResumen{
			{UID: 382, De: "Robinhood <cu@olstudio.pt>", Dominio: "olstudio.pt", Phishing: true, Marca: "robinhood"},
			{UID: 381, De: "Robinhood <noreply@robinhood.com>", Dominio: "robinhood.com"},
			{UID: 380, De: "Bus <x@smart-tag.net>", Dominio: "smart-tag.net"},
			{UID: 379, De: "PayPal <x@evil.example>", Dominio: "evil.example", Phishing: true, Marca: "paypal"},
			{UID: 378, De: "Robinhood <br@manosport.pt>", Dominio: "manosport.pt", Phishing: true, Marca: "robinhood", Leido: true},
		},
	}
	c, _ := coordinadorConMentira(t, brazo)
	if _, err := c.ProcesarCorreo(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(brazo.archivadosUIDs) != 2 || brazo.archivadosUIDs[0] != 382 || brazo.archivadosUIDs[1] != 378 {
		t.Fatalf("archivados = %v; quiero [382 378] solo robinhood discordante", brazo.archivadosUIDs)
	}
}

func TestSinRobinhoodNoArchiva(t *testing.T) {
	brazo := &brazoMentira{
		buzones:     []remote.BuzonCorreo{{Usuario: "ezekiel", Total: 1}},
		correoLista: []remote.CorreoResumen{{UID: 1, De: "Bus <x@smart-tag.net>", Dominio: "smart-tag.net"}},
	}
	c, _ := coordinadorConMentira(t, brazo)
	if _, err := c.ProcesarCorreo(context.Background()); err != nil {
		t.Fatal(err)
	}
	if brazo.llamo("ArchivarCorreo") {
		t.Fatal("sin robinhood discordante no se archiva nada")
	}
}
