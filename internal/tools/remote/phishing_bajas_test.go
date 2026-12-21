package remote

import "testing"

// Bajas familia 2 (2026-12-15): Target/Apple/Meta/Chase son
// palabras comunes y apellidos. Con coletilla de persona u
// organización que no reclama la marca («Chase Smith»,
// «Apple Valley Elementary») no se marca; la marca sola o
// con contexto de marca (bank, support, order, platforms)
// sí, desde dominio ajeno.
func TestPhishingPalabrasComunesNoReclamanMarca(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		{`"Chase Smith" <chase.smith@smithfamily.example>`, false},
		{`"Apple Valley Elementary" <office@applevalley.example>`, false},
		{`"Big Apple Tours" <hola@bigappletours.example>`, false},
		{`"Target Practice Club" <info@targetpractice.example>`, false},
		{`"Meta Johnson" <meta.johnson@johnsonfamily.example>`, false},
		{`"Apple Orchard" <ventas@manzanas.example>`, false},
		// Parte local con la palabra común sola: una persona
		// llamada Chase o una huerta Apple no reclaman marca.
		{`"John Smith" <chase@smithfamily.example>`, false},
		{`"John Smith" <apple@orchard.example>`, false},
		// La marca sola o con contexto de marca, dominio
		// ajeno: se marca (seguridad manda ante la duda).
		{`"Chase" <avisos@evil.example>`, true},
		{`"Chase Bank" <avisos@evil.example>`, true},
		{`"Chase Security Alert" <avisos@evil.example>`, true},
		{`"Apple" <avisos@evil.example>`, true},
		{`"Apple Support" <avisos@evil.example>`, true},
		{`"Target" <avisos@evil.example>`, true},
		{`"Target Order" <avisos@evil.example>`, true},
		{`"Target Store" <avisos@evil.example>`, true},
		{`"Meta" <avisos@evil.example>`, true},
		{`"Meta Platforms" <avisos@evil.example>`, true},
		{`"Meta Security" <avisos@evil.example>`, true},
		// Las mismas reclamaciones desde su dominio: no.
		{`"Chase Bank" <avisos@chase.com>`, false},
		{`"Apple Support" <avisos@apple.com>`, false},
		{`"Target" <avisos@target.com>`, false},
		{`"Meta" <avisos@meta.com>`, false},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}

// Bajas familia 2: la marca reclamada en la parte local o en
// una etiqueta del dominio, con nombre visible genérico o de
// persona, pasaba sin marca.
func TestPhishingMarcaEnParteLocalYEtiquetaDominio(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		{`"Security Alert" <amazon@evil.example>`, true},
		{`<paypal@evil.example>`, true},
		{`"John Smith" <robinhood-security@evil.example>`, true},
		{`"Account Team" <security.paypal@evil.example>`, true},
		{`"Avisos" <noreply@amazon.evil.example>`, true},
		{`"Avisos" <noreply@paypal-secure.evil.example>`, true},
		// Palabra común con contexto de marca en local o en
		// etiqueta del dominio: reclama la marca.
		{`"Avisos" <chase-bank@evil.example>`, true},
		{`"Avisos" <apple-support@evil.example>`, true},
		{`"Avisos" <noreply@chase-bank.evil.example>`, true},
		// Marca en local desde su propio dominio: no.
		{`"Security Alert" <amazon@amazon.com>`, false},
		{`<paypal@paypal.com>`, false},
		{`"Avisos" <noreply@correo.amazon.es>`, false},
		{`"Meta" <facebook@meta.com>`, false},
		// La marca como trozo de otra palabra no reclama.
		{`"Avisos" <pineapple@evil.example>`, false},
		{`"Avisos" <metaphor@evil.example>`, false},
		{`"Avisos" <amazonas@evil.example>`, false},
		{`"Avisos" <noreply@pineapple.evil.example>`, false},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}

// Bajas familia 2: homoglyphs que aún pasaban (I por l, rn
// por m, vv por w, ancho completo, alfanuméricos matemáticos,
// rho griega, ese cirílica, diacríticos latinos extendidos).
// Los ya cubiertos (cirílica а, 0 por o, invisibles) no se
// duplican aquí.
func TestPhishingHomoglyphsRestantes(t *testing.T) {
	for _, de := range []string{
		`"PayPaI" <x@evil.example>`,
		`"Arnazon" <x@evil.example>`,
		`"Ａｍａｚｏｎ" <x@evil.example>`,
		`"𝐀𝐦𝐚𝐳𝐨𝐧" <x@evil.example>`,
		`"ΡayPal" <x@evil.example>`,
		`"Μeta" <x@evil.example>`,
		`"AppIe" <x@evil.example>`,
		`"Amāzon" <x@evil.example>`,
		`"Paypał" <x@evil.example>`,
		`"Vvells Fargo" <x@evil.example>`,
		`"Microѕoft" <x@evil.example>`,
		`"Linkedln" <x@evil.example>`,
	} {
		if detectarPhishing(de, dominioDeFrom(de)) == "" {
			t.Errorf("homoglyph no detectado: %s", de)
		}
	}
}

// Productos de marca ambigua también reclaman: Apple Pay,
// Meta Quest, Chase Sapphire, Target Circle.
func TestPhishingProductoDeMarcaAmbigua(t *testing.T) {
	for _, de := range []string{
		`"Apple Pay" <avisos@evil.example>`,
		`"Apple Watch" <avisos@evil.example>`,
		`"Meta Quest" <avisos@evil.example>`,
		`"Meta Business" <avisos@evil.example>`,
		`"Chase Sapphire" <avisos@evil.example>`,
		`"Target Circle" <avisos@evil.example>`,
		`"Avisos" <applepay@evil.example>`,
		`"Avisos" <noreply@metapay.evil.example>`,
	} {
		if detectarPhishing(de, dominioDeFrom(de)) == "" {
			t.Errorf("producto de marca no detectado: %s", de)
		}
	}
	if detectarPhishing(`"Apple Pay" <avisos@apple.com>`, "apple.com") != "" {
		t.Error("Apple Pay desde apple.com marcado")
	}
}

// Sonda adversarial de la misma familia.
func TestPhishingSondaAdversarial(t *testing.T) {
	casos := []struct {
		de       string
		phishing bool
	}{
		{`"Chase Bank" <avisos@jpmorganchase.com>`, false},
		{`"Apple" <avisos@icloud.com>`, false},
		{`"Amazon" <avisos@mail.amazon.co.uk>`, false},
		{`"Syeda" <lattafa@luxamerica.net>`, false},
		{`"Avisos" <amazon@smart-tag.net>`, true}, // derogación 2026-12-20: smart-tag ya no exime de phishing
		{`"Robinhood" <avisos@robinhood.com.evil.example>`, true},
		{`"Amazon" <paypal@amazon.com>`, true},
		{`"𝐏𝐚𝐲𝐏𝐚𝐥" <x@evil.example>`, true},
		{`"ＰａｙＰａｌ" <x@evil.example>`, true},
		{`"Аpple" <x@evil.example>`, true},
		{`"Tаrget" <x@evil.example>`, true},
		{`"Chаse Bank" <x@evil.example>`, true},
		{`"Avisos" <аmazon@evil.example>`, true},
		{`"Avisos" <support@amazon.evil.example>`, true},
		{`"Apple Valley" <office@applevalley.example>`, false},
		{`"Meta" <meta@johnsonfamily.example>`, true},
		{`"John" <meta@johnsonfamily.example>`, false},
		{`"John" <chase@chase.example>`, false},
		{`"Avisos" <noreply@apple.example>`, false},
		{`"Avisos" <noreply@apple-support.example>`, true},
	}
	for _, c := range casos {
		motivo := detectarPhishing(c.de, dominioDeFrom(c.de))
		if (motivo != "") != c.phishing {
			t.Errorf("%s: phishing=%v motivo=%q", c.de, c.phishing, motivo)
		}
	}
}
