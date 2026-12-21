package main

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestTroceoWakuCortoIntacto(t *testing.T) {
	texto := "Cuento y le digo, señor."
	partes := trocearWaku(texto)
	if len(partes) != 1 || partes[0] != texto {
		t.Fatalf("corto alterado: %#v", partes)
	}
}

func TestTroceoWakuLargoNumeradoBajoTechoYReensambla(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 160; i++ {
		fmt.Fprintf(&b, "- uid %d · Transportation <do_not_reply@smart-tag.net> · Bus Delay Afternoon Route áéíóú ñ (2026-12-15 13:11:22)\n", 300+i)
	}
	original := b.String()
	partes := trocearWaku(original)
	if len(partes) < 3 {
		t.Fatalf("esperaba cadena de varias partes, salieron %d", len(partes))
	}
	var armado strings.Builder
	for i, p := range partes {
		if len(p) >= 4096 {
			t.Fatalf("parte %d con %d bytes, techo Waku 4096", i+1, len(p))
		}
		if len(p) > techoTextoWaku {
			t.Fatalf("parte %d con %d bytes sobre techo propio %d", i+1, len(p), techoTextoWaku)
		}
		if !utf8.ValidString(p) {
			t.Fatalf("parte %d parte una runa UTF-8", i+1)
		}
		cabecera := fmt.Sprintf("[parte %d/%d]\n", i+1, len(partes))
		if !strings.HasPrefix(p, cabecera) {
			t.Fatalf("parte %d sin cabecera %q: %.40q", i+1, cabecera, p)
		}
		armado.WriteString(strings.TrimPrefix(p, cabecera))
	}
	if armado.String() != original {
		t.Fatalf("reensamblado no reproduce el original: %d contra %d bytes", armado.Len(), len(original))
	}
}

func TestTroceoWakuLineaGiganteSinSaltos(t *testing.T) {
	original := strings.Repeat("á", 5000) // 10000 bytes, sin saltos
	partes := trocearWaku(original)
	var armado strings.Builder
	for i, p := range partes {
		if len(p) > techoTextoWaku || !utf8.ValidString(p) {
			t.Fatalf("parte %d inválida: %d bytes utf8=%v", i+1, len(p), utf8.ValidString(p))
		}
		armado.WriteString(strings.TrimPrefix(p, fmt.Sprintf("[parte %d/%d]\n", i+1, len(partes))))
	}
	if armado.String() != original {
		t.Fatal("línea gigante no reensambla")
	}
}

func TestEnviarTroceadoEnOrdenYFalloDetiene(t *testing.T) {
	texto := strings.Repeat("línea de parte de correo con áéíóú\n", 300)
	var enviados []string
	if err := enviarTroceado(texto, func(p string) error {
		enviados = append(enviados, p)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if len(enviados) < 2 {
		t.Fatalf("salió en %d mensajes", len(enviados))
	}
	for i, p := range enviados {
		if !strings.HasPrefix(p, fmt.Sprintf("[parte %d/%d]\n", i+1, len(enviados))) {
			t.Fatalf("orden roto en %d", i+1)
		}
	}
	// Fallo en la segunda: no sigue con la tercera y el error
	// dice en qué parte cayó (sin confirmar entrega completa).
	n := 0
	err := enviarTroceado(texto, func(p string) error {
		n++
		if n == 2 {
			return errors.New("red caída")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "parte 2/") {
		t.Fatalf("fallo sin parte nombrada: %v", err)
	}
	if n != 2 {
		t.Fatalf("siguió tras el fallo: %d envíos", n)
	}
}
