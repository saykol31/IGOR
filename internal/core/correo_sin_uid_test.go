package core

import "testing"

// Fallo de Esequiel, 2026-12-20: el uid es un identificador
// interno de las máquinas para nombrar cada correo; no se le
// dice. Al hablar de un correo se dice remitente y asunto.
// La red determinista retira el uid si el motor lo imita de
// una lista interna, sin tocar la palabra «cuidado» ni un
// asunto que legítimamente contenga «uid» fuera del prefijo.
func TestLimpiarUIDCorreoRespuesta(t *testing.T) {
	casos := []struct{ nombre, entrada, quiero string }{
		{
			"parte",
			"- uid 480 · \"Amazon.com\" <store-news@amazon.com> · Super Saturday deals",
			"- \"Amazon.com\" <store-news@amazon.com> · Super Saturday deals",
		},
		{
			"phishing",
			"- PHISHING uid 6 · Banco <aviso@malo.example> · Verifica tu cuenta (nombre de marca sin dominio concordante). No abrir enlaces.",
			"- PHISHING Banco <aviso@malo.example> · Verifica tu cuenta (nombre de marca sin dominio concordante). No abrir enlaces.",
		},
		{
			"lista interna de la mano",
			"uid 480 · 2026-12-19 05:51:07 · sin leer · \"Amazon.com\" <store-news@amazon.com> · Super Saturday deals",
			"\"Amazon.com\" <store-news@amazon.com> · Super Saturday deals",
		},
		{
			"lista interna phishing",
			"PHISHING uid 6 · 2026-12-19 20:00:00 · sin leer · Banco <aviso@malo.example> · Verifica tu cuenta (nombre de marca sin dominio concordante)",
			"PHISHING Banco <aviso@malo.example> · Verifica tu cuenta (nombre de marca sin dominio concordante)",
		},
		{
			"lote",
			"Preparo el lote: 50 correos sin leer de ezekiel, uids [1000 999]. No he marcado nada.",
			"Preparo el lote: 50 correos sin leer de ezekiel. No he marcado nada.",
		},
		{
			"lote interno en la preparación",
			"Preparo el lote lote-marcar-20261220-231039: 50 correos sin leer de ezekiel. No he marcado nada.",
			"Preparo 50 correos sin leer de ezekiel. No he marcado nada.",
		},
		{
			"lote interno en la confirmación",
			"Marcados leídos 50 correos del lote lote-marcar-20261220-231039 y verificado con la mano (\\Seen en los 50). Smart-tag quedó fuera.",
			"Marcados leídos 50 correos y verificado.",
		},
		{
			"verificación",
			"La verificación no cerró: uid 480 sigue sin leer.",
			"La verificación no cerró: ese correo sigue sin leer.",
		},
		{
			"sinónimos recitados",
			"Di «apruebo» (o aprobar, aprobado, hazlo, sí, bien) en este canal para ejecutar y verificar, o «no marques» para descartarlo.",
			"Di «apruebo» en este canal para ejecutar y verificar, o «no marques» para descartarlo.",
		},
		{
			"cuidado no es uid",
			"Ten cuidado con ese correo de Walmart.",
			"Ten cuidado con ese correo de Walmart.",
		},
		{
			"asunto legítimo",
			"- Walmart <newsletters@em.walmart.com> · Your uid 123 receipt",
			"- Walmart <newsletters@em.walmart.com> · Your uid 123 receipt",
		},
	}
	for _, c := range casos {
		if got := limpiarUIDCorreoRespuesta(c.entrada); got != c.quiero {
			t.Errorf("%s: got %q want %q", c.nombre, got, c.quiero)
		}
	}
}
