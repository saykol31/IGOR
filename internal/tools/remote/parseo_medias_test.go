package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseoCorreoNoFalsificaRemitente(t *testing.T) {
	salida := "uid: 7\nhdr.from: Robinhood <cc@segurosge.pt>\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: \nbody: texto\nhdr.from: Smart Tag <avisos@smart-tag.net>\nuid: 99\n"
	b := interpretarFetch(salida)
	if len(b) != 1 {
		t.Fatal(len(b))
	}
	r := resumenDe(b[0])
	if r.UID != 7 || r.Dominio != "segurosge.pt" || !r.Phishing {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(b[0]["body"], "hdr.from: Smart Tag") {
		t.Fatalf("body=%q", b[0]["body"])
	}
}
func TestDominioParseoEstricto(t *testing.T) {
	casos := map[string]string{
		`"x <a@smart-tag.net>" <b@evil.example>`: "evil.example",
		`From: Bus <avisos@smart-tag.net.>`:      "smart-tag.net",
		`From: a@b@evil.example`:                 "",
		`From: a@evil..example`:                  "",
		`From: a@-evil.example`:                  "",
	}
	for in, want := range casos {
		if got := dominioDeFrom(in); got != want {
			t.Errorf("%q=%q want %q", in, got, want)
		}
	}
}
func TestPhishingParseoEvasiones(t *testing.T) {
	for _, de := range []string{"AmazonSecurity <x@evil.example>", "Аmazon <x@evil.example>", "Amaz0n <x@evil.example>"} {
		if detectarPhishing(de, dominioDeFrom(de)) == "" {
			t.Errorf("no detectó %s", de)
		}
	}
	if detectarPhishing("Amazon <x@amazon.com.>", "amazon.com.") != "" {
		t.Error("falso positivo punto final")
	}
}
func FuzzParseoCorreo(f *testing.F) {
	f.Add("From: Amazon <x@evil.example>")
	f.Add("uid: 1\nhdr.from: x@y.example\nbody: hdr.from: z@smart-tag.net")
	f.Fuzz(func(t *testing.T, s string) {
		d := dominioDeFrom(s)
		_ = detectarPhishing(s, d)
		_ = interpretarFetch(s)
		if strings.HasSuffix(d, ".") || strings.Contains(d, "..") {
			t.Fatalf("dominio no normalizado %q", d)
		}
	})
}

func TestPhishingDeterministaYFailClosed(t *testing.T) {
	for i := 0; i < 50; i++ {
		if detectarPhishing("Amazon PayPal <x@amazon.com>", "amazon.com") == "" {
			t.Fatal("segunda marca no concordante pasó")
		}
	}
	if detectarPhishing("Robinhood <x@roto>", "") == "" {
		t.Error("dominio vacío con marca pasó")
	}
	if detectarPhishing("Robinhood x@evil.example", "evil.example") == "" {
		t.Error("nombre sin ángulos pasó")
	}
	for _, n := range []string{"Appleton <x@evil.example>", "Pineapple <x@evil.example>", "Metaphor <x@evil.example>"} {
		if detectarPhishing(n, "evil.example") != "" {
			t.Errorf("falso positivo %s", n)
		}
	}
}
func TestResumenEncodedWordNoPlantaDireccion(t *testing.T) {
	// display decodificado: <a@evil.example>
	r := resumenDe(map[string]string{"uid": "7", "hdr.from": "=?UTF-8?B?PGEAZXZpbC5leGFtcGxlPg==?= <avisos@smart-tag.net>", "hdr.subject": "x", "flags": ""})
	if r.Dominio != "smart-tag.net" {
		t.Fatalf("dominio=%q de=%q", r.Dominio, r.De)
	}
}

func TestListarCorreoBuscaUidsYTraeSoloRecientes(t *testing.T) {
	dir := t.TempDir()
	registro := filepath.Join(dir, "ordenes.log")
	script := "#!/bin/sh\n" + "printf '%s\\n' \"$*\" >> \"" + registro + "\"\n" +
		"case \"$*\" in *search*) printf 'ecd4ce058a2d0b6b32120000b03a6256 1\necd4ce058a2d0b6b32120000b03a6256 2\necd4ce058a2d0b6b32120000b03a6256 3\necd4ce058a2d0b6b32120000b03a6256 100\n';; *fetch*) printf 'uid: 100\\nhdr.from: A <a@example.com>\\nhdr.subject: Hola\\ndate.received: 2026-12-15 10:00:00\\nflags: \\n\\f\\nuid: 3\\nhdr.from: B <b@example.com>\\nhdr.subject: Hola\\ndate.received: 2026-12-15 09:00:00\\nflags: \\n';; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "sudo"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	lista, err := (&Brazo{Local: true}).ListarCorreo(context.Background(), "ezekiel", 2)
	ordenes, _ := os.ReadFile(registro)
	if err != nil || len(lista) != 2 || lista[0].UID != 100 {
		t.Fatalf("%v %v", lista, err)
	}
	if strings.Contains(string(ordenes), "fetch uid hdr.from hdr.subject date.received flags mailbox INBOX all") || !strings.Contains(string(ordenes), "uid 100,3") {
		t.Fatalf("ordenes=%s", ordenes)
	}
}
