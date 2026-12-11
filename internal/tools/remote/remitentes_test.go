package remote

import "testing"

// El examen de la mano de los remitentes: la cabecera
// From se lee en sus formas reales y la cuenta sale por
// dominio.

func TestDominioDeFrom(t *testing.T) {
	casos := map[string]string{
		"From: BestEgg <offers@mail.bestegg.com>":    "mail.bestegg.com",
		"From: sales@lendzi.com":                     "lendzi.com",
		"from: \"Smart Tag\" <avisos@smart-tag.net>": "smart-tag.net",
		"From: sin direccion legible":                "",
		"":                                           "",
	}
	for linea, esperado := range casos {
		if dominio := dominioDeFrom(linea); dominio != esperado {
			t.Fatalf("%q dio %q, esperaba %q", linea, dominio, esperado)
		}
	}
}

func TestInterpretarRemitentes(t *testing.T) {
	salida := "From: a@bestegg.com\nFrom: b@bestegg.com\nFrom: c@smart-tag.net\nruido\n"
	cuentas := interpretarRemitentes(salida)
	if cuentas["bestegg.com"] != 2 || cuentas["smart-tag.net"] != 1 || len(cuentas) != 2 {
		t.Fatalf("cuenta mal: %v", cuentas)
	}
}
