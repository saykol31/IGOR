package remote

import "testing"

func TestDetectarPhishing(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		// Caso de campo 2026-12-14.
		{`"Robinhood Security Account" <cc@segurosge.pt>`, true},
		{`"Robinhood" <noreply@robinhood.com>`, false},
		{`"AT&T" <avisos@att.com>`, false},
		{`"AT&T" <avisos@att-seguridad.example>`, true},
		{`"Amazon Business" <x@business.amazon.com>`, false},
		{`"Amazon" <x@amazon-ofertas.example>`, true},
		{`"Indeed" <donotreply@jobalert.indeed.com>`, false},
		{`"Smart Tag" <avisos@smart-tag.net>`, false},
		{`"Healthcare.gov" <x@healthcare.gov>`, false},
		{`"Bank of America" <x@bankofamerica.com>`, false},
		{`"Bank of America" <x@bofa-seguro.example>`, true},
		{"\"Ro󠁢binhood Security Account\" <cc@segurosge.pt>", true},
		{"\"Amazon Music\" <no-reply@amazonmusic.com>", false},
		{"\"Meta\" <email@marketing.metamail.com>", false},
		// Nombre de persona: no reclama marca, no se marca.
		{`"Syeda Zainab" <syeda.zainab@intenseoud.com>`, false},
		{`x@segurosge.pt`, false},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}
