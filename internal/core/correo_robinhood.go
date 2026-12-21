package core

import (
	"context"
	"fmt"
	"strings"

	"igor/internal/tools/remote"
)

// Bloqueo Robinhood (fallo de Esequiel, 2026-12-16:
// «bloquea todo lo que llegue diciendo Robin Hood»).
// Esequiel nunca tuvo cuenta Robinhood y el phishing
// rota de dominio (.pt tras .pt), así que bloquear un
// dominio no basta: en cada refresco horario, todo
// correo del INBOX que reclame la marca robinhood con
// dominio discordante se archiva solo, sin aprobación
// caso a caso. Archivar, nunca borrar: queda en Archive
// por si hay que mirarlo. Otra marca phishing NO entra
// aquí: cada marca pide su fallo. smart-tag.net sigue
// intocable — ni siquiera se marca phishing, y la mano
// de archivar rechaza cualquier lote que lo contenga.

func esRobinhoodDiscordante(correo remote.CorreoResumen) bool {
	if !correo.Phishing || correo.Marca != "robinhood" {
		return false
	}
	dominio := strings.TrimSuffix(strings.ToLower(correo.Dominio), ".")
	if dominio == "smart-tag.net" || strings.HasSuffix(dominio, ".smart-tag.net") {
		return false
	}
	// Defensa en profundidad: robinhood.com concuerda y
	// jamás se auto-archiva, diga lo que diga la marca.
	if dominio == "robinhood.com" || strings.HasSuffix(dominio, ".robinhood.com") {
		return false
	}
	return true
}

// autoArchivarRobinhood archiva el lote robinhood
// discordante del INBOX de ezekiel (tope 50 por corrida,
// el de la mano; el resto sale en el próximo refresco).
// Devuelve cuántos archivó. La autorización citada es el
// fallo permanente de Esequiel, registrado por la mano.
func (c *Coordinador) autoArchivarRobinhood(ctx context.Context) (int, error) {
	lista, err := c.ListarCorreoManos(ctx, "ezekiel", 1001, QuienEsequiel)
	if err != nil {
		return 0, err
	}
	var uids []int
	for _, correo := range lista {
		if esRobinhoodDiscordante(correo) {
			uids = append(uids, correo.UID)
			if len(uids) == 50 {
				break
			}
		}
	}
	if len(uids) == 0 {
		return 0, nil
	}
	// Uno a uno: un uid que la mano rechace no frena el
	// bloqueo de los demás ni se reintenta en lote entero
	// cada hora; el fallo se devuelve y queda en bitácora.
	archivados := 0
	var fallos []string
	for _, uid := range uids {
		if _, err := c.ArchivarManos(ctx, "ezekiel", []int{uid}, QuienEsequiel,
			"fallo permanente de Esequiel 2026-12-16: bloquea todo lo que llegue diciendo Robin Hood (auto-archivo, nunca borrar)"); err != nil {
			fallos = append(fallos, err.Error())
			continue
		}
		archivados++
	}
	if archivados > 0 {
		c.log.Evento("correo", "bloqueo robinhood: auto-archivados fuera del INBOX")
	}
	if len(fallos) > 0 {
		return archivados, fmt.Errorf("%s", strings.Join(fallos, "; "))
	}
	return archivados, nil
}
