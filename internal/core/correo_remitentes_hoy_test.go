package core

import (
	"context"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Fallo de Esequiel, 2026-12-20: «¿quiénes me
// escribieron hoy?» no supo responderla. Debe listar
// en vivo los remitentes de hoy en SU buzón, agrupados
// por remitente con cuántos envió cada uno.
func TestCorreoRemitentesHoyAgrupados(t *testing.T) {
	si := []string{
		"¿quiénes me escribieron hoy?",
		"quien me escribió hoy",
		"¿quiénes son los que me escribieron hoy?",
		"¿quiénes me han escrito hoy?",
		"remitentes de hoy",
		"¿quiénes son los remitentes de hoy?",
		"¿de quiénes son los correos de hoy?",
		"¿quién me mandó correos hoy?",
		"¿quiénes me enviaron correo hoy?",
	}
	for _, texto := range si {
		if !pideRemitentesCorreoHoy(texto) {
			t.Errorf("debió pedir remitentes de hoy: %q", texto)
		}
		if r := rutaRealAproximada(Peticion{Quien: QuienEsequiel}, texto, texto); r != "reflejo-medular" {
			t.Errorf("%q ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	no := []string{
		"¿quién me escribió ayer?",
		"¿tengo correo de amazon hoy?",
		"¿cuántos correos nuevos tengo hoy?",
		"dame el resumen del correo de hoy",
		"¿quiénes importantes me escribieron hoy?",
		"envía un correo hoy",
	}
	for _, texto := range no {
		if pideRemitentesCorreoHoy(texto) {
			t.Errorf("no debió pedir remitentes de hoy: %q", texto)
		}
	}

	ahora := time.Now().In(zonaCasa())
	hoy := ahora.Format("2006-01-02 15:04:05 -0700")
	ayer := ahora.AddDate(0, 0, -1).Format("2006-01-02 15:04:05 -0700")
	brazo := &brazoMentira{
		buzones: []remote.BuzonCorreo{
			{Usuario: "ezekiel", Total: 508, Hoy: 9, SinLeer: 172},
			{Usuario: "yolaymis", Total: 34, Hoy: 3, SinLeer: 3},
		},
		correoLista: []remote.CorreoResumen{
			{UID: 10, De: `"Amazon.com" <store-news@amazon.com>`, Dominio: "amazon.com", Fecha: hoy},
			{UID: 9, De: `"Amazon.com" <store-news@amazon.com>`, Dominio: "amazon.com", Fecha: hoy},
			{UID: 8, De: `Amazon <shipment-tracking@amazon.com>`, Dominio: "amazon.com", Fecha: hoy},
			{UID: 7, De: `Transportation <do_not_reply@smart-tag.net>`, Dominio: "smart-tag.net", Fecha: hoy},
			{UID: 6, De: `Transportation <do_not_reply@smart-tag.net>`, Dominio: "smart-tag.net", Fecha: hoy},
			{UID: 5, De: `Best Buy Last-Minute Savings <BestBuy@email.bestbuy.com>`, Dominio: "email.bestbuy.com", Fecha: hoy},
			{UID: 4, De: `Best Buy <BestBuy@email.bestbuy.com>`, Dominio: "email.bestbuy.com", Fecha: hoy},
			{UID: 3, De: `"Capital One" <capitalone@notification.capitalone.com>`, Dominio: "notification.capitalone.com", Fecha: hoy},
			{UID: 2, De: `Robinhood <avisos@evil.example>`, Dominio: "evil.example", Fecha: hoy, Phishing: true},
			{UID: 1, De: `"Amazon.com" <store-news@amazon.com>`, Dominio: "amazon.com", Fecha: ayer},
		},
	}
	c, _ := coordinadorConMentira(t, brazo)
	resp, err := c.responder(context.Background(), Peticion{Quien: QuienEsequiel}, 0, "¿quiénes me escribieron hoy?")
	if err != nil {
		t.Fatal(err)
	}
	esperado := "Hoy te escribieron: Amazon te envió 3 correos; Best Buy te envió 2 correos; Transportation te envió 2 correos; Capital One te envió 1 correo. Además llegó 1 correo de PHISHING desde evil.example."
	if resp != esperado {
		t.Fatalf("respuesta=%q\nesperado=%q", resp, esperado)
	}
	for _, prohibido := range []string{"uid", "554", "yolaymis", "Robinhood te envió", "America/Chicago"} {
		if strings.Contains(resp, prohibido) {
			t.Errorf("respuesta no debe traer %q: %q", prohibido, resp)
		}
	}
}
