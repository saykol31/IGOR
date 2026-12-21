package remote

import "testing"

// El examen de la mano del correo: la sonda se interpreta
// línea a línea, lo ilegible se salta y la frase dice la
// cuenta con el total de la casa.

func TestInterpretarCorreo(t *testing.T) {
	salida := "BUZON|yolaymis|40|5|2\n" +
		"ruido de la sonda\n" +
		"BUZON|ezekiel|123|34|7\n" +
		"BUZON|postmaster|8|0|8\n" +
		""
	lista, err := interpretarCorreo(salida)
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 3 || lista[0].Usuario != "ezekiel" || lista[1].Usuario != "postmaster" || lista[2].Usuario != "yolaymis" {
		t.Fatalf("cuenta mal interpretada: %+v", lista)
	}
	if lista[0].Total != 123 || lista[0].Hoy != 34 || lista[0].SinLeer != 7 {
		t.Fatalf("números de ezekiel mal: %+v", lista[0])
	}
}

func TestTextoCorreo(t *testing.T) {
	texto := textoCorreo([]BuzonCorreo{
		{Usuario: "ezekiel", Total: 123, Hoy: 34, SinLeer: 7},
		{Usuario: "yolaymis", Total: 40, Hoy: 5, SinLeer: 2},
	})
	esperado := "Correo de la casa — ezekiel: 123 correos (hoy 34, sin leer 7); " +
		"yolaymis: 40 correos (hoy 5, sin leer 2). Total: 163 correos (hoy 39, sin leer 9)."
	if texto != esperado {
		t.Fatalf("frase mal:\n%s\n%s", texto, esperado)
	}
}

func TestDecodificarCabeceraRellenoDeMas(t *testing.T) {
	// Campo real 2026-12-15: encoded-word con ==== al final.
	s := "=?UTF-8?B?WW91ciBwaG9uZSBudW1iZXIgdXBkYXRlIHJlcXVlc3QgaGFzIGJlZW4gc3VibWl0dGVkLg====?="
	if got := decodificarCabecera(s); got != "Your phone number update request has been submitted." {
		t.Fatalf("asunto sin decodificar: %q", got)
	}
}
