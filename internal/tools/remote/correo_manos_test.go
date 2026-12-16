package remote

import "testing"

func TestInterpretarFetchCorreo(t *testing.T) {
	salida := "uid: 281\nhdr.from: \"Indeed\" <donotreply@jobalert.indeed.com>\nhdr.subject: =?UTF-8?q?Trabajo?=\ndate.received: 2026-12-14 01:33:42\nflags: $HasNoAttachment\n\f\nuid: 282\nhdr.from: Bus <x@smart-tag.net>\nhdr.subject: Asistencia\ndate.received: 2026-12-14 06:00:00\nflags: \\Seen\n"
	bloques := interpretarFetch(salida)
	if len(bloques) != 2 {
		t.Fatalf("bloques=%d", len(bloques))
	}
	r := resumenDe(bloques[0])
	if r.UID != 281 || r.Dominio != "jobalert.indeed.com" || r.Leido {
		t.Fatalf("resumen=%+v", r)
	}
	if resumenDe(bloques[1]).Dominio != "smart-tag.net" {
		t.Fatal("dominio smart-tag no detectado")
	}
}

func TestValidarLoteCorreo(t *testing.T) {
	if _, err := validarUIDs(nil); err == nil {
		t.Fatal("lote vacío aceptado")
	}
	if _, err := validarUIDs([]int{0}); err == nil {
		t.Fatal("uid cero aceptado")
	}
	if _, err := validarBuzon("root"); err == nil {
		t.Fatal("buzón ajeno aceptado")
	}
	if b, err := validarBuzon(""); err != nil || b != "ezekiel" {
		t.Fatalf("buzón por defecto: %s %v", b, err)
	}
}
