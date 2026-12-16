package remote

import "testing"

// Bajas familia 2: marca reclamada solo en el asunto. La
// función acepta el asunto y resumenDe lo pasa: el camino
// vive en producción (integración al final del archivo).
func TestPhishingMarcaEnAsunto(t *testing.T) {
	casos := []struct {
		de, asunto string
		phishing   bool
	}{
		{`"Security Team" <avisos@evil.example>`, "Amazon: verify your account now", true},
		{`"Avisos" <avisos@evil.example>`, "Your PayPal account has been limited", true},
		{`"Avisos" <avisos@evil.example>`, "Chase alert: confirm your payment", true},
		// Asunto que solo menciona la marca, sin contexto de
		// reclamación: una conversación sobre Amazon no es
		// phishing por el asunto.
		{`"John Smith" <john@smithfamily.example>`, "El paquete de Amazon llega mañana", false},
		{`"John Smith" <john@smithfamily.example>`, "Apple pie recipe for Sunday", false},
		// Marca con contexto desde su dominio: no.
		{`"Avisos" <avisos@amazon.com>`, "Amazon: verify your account", false},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de), c.asunto)
		if (motivo != "") != c.phishing {
			t.Errorf("%s asunto=%q: phishing=%v motivo=%q", c.de, c.asunto, c.phishing, motivo)
		}
	}
}

// Integración: resumenDe pasa el asunto al detector.
func TestResumenDeAsuntoPhishing(t *testing.T) {
	r := resumenDe(map[string]string{
		"uid": "1", "hdr.from": "Aviso <aviso@ejemplo.com>",
		"hdr.subject": "Amazon: verifica tu cuenta ahora",
	})
	if !r.Phishing {
		t.Fatalf("asunto con marca y contexto no marcó phishing: %+v", r)
	}
}
