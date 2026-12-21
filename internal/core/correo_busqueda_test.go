package core

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/behavior"
	"igor/internal/memory"
	"igor/internal/tools/remote"
)

// Fallo de campo 2026-12-16: «Revisa si tengo align correo
// de la Killough» cayó al conteo («correo»+«tengo»), entregó
// la ficha del parte de la casa y el RAA premió +10 los
// números exactos sin cotejar que se preguntaba por un
// remitente. La búsqueda por remitente va antes que el
// conteo y el RAA no premia la ficha robada.

func TestBusquedaCorreoRemitenteAntiSecuestro(t *testing.T) {
	si := map[string]string{
		"revisa si tengo align correo de la killough": "killough",
		"¿tengo algún correo de killough?":            "killough",
		"hay correo de smart-tag":                     "smart-tag",
		"busca correos de parentsquare":               "parentsquare",
		"¿cuántos correos de killough tengo?":         "killough",
		"correo de propel":                            "propel",
	}
	for texto, quiero := range si {
		termino, ok := busquedaCorreoRemitente(texto)
		if !ok || termino != quiero {
			t.Errorf("%q: termino=%q ok=%v, quiero %q", texto, termino, ok, quiero)
		}
		if preguntaDeCorreo(texto) {
			t.Errorf("%q: el conteo secuestró la búsqueda por remitente", texto)
		}
	}
	no := []string{
		"¿cuántos correos tengo?",
		"cuantos correos hay sin leer",
		"envía un correo a yolaymis",
		"dame el resumen del correo",
		"¿llegaron correos hoy?",
	}
	for _, texto := range no {
		if termino, ok := busquedaCorreoRemitente(texto); ok {
			t.Errorf("%q: no es búsqueda por remitente, termino=%q", texto, termino)
		}
	}
}

func TestBuscarCorreoRemitenteKillough(t *testing.T) {
	brazo := &brazoMentira{correoLista: []remote.CorreoResumen{
		{UID: 311, De: "KILLOUGH MIDDLE SCHOOL via ParentSquare <donotreply@parentsquare.com>", Asunto: "Vales para pavo", Fecha: "2026-12-14 18:00:53", Dominio: "parentsquare.com"},
		{UID: 340, De: "Transportation <do_not_reply@smart-tag.net>", Asunto: "Bus Delay", Fecha: "2026-12-15 13:11:22", Dominio: "smart-tag.net"},
	}}
	c := &Coordinador{brazo: brazo}
	resp, err := c.buscarCorreoRemitente(context.Background(), "killough", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	for _, quiero := range []string{"1 correo", "killough", "- KILLOUGH MIDDLE SCHOOL via ParentSquare <donotreply@parentsquare.com> · Vales para pavo"} {
		if !strings.Contains(strings.ToLower(resp), strings.ToLower(quiero)) {
			t.Errorf("respuesta sin %q:\n%s", quiero, resp)
		}
	}
	if strings.Contains(strings.ToLower(resp), "uid") {
		t.Errorf("el uid es identificador interno y no se dice:\n%s", resp)
	}
	if strings.Contains(resp, "smart-tag") || strings.Contains(resp, "parte vigente") {
		t.Errorf("respuesta contaminada con otro remitente o la ficha del conteo:\n%s", resp)
	}
	resp, err = c.buscarCorreoRemitente(context.Background(), "propel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "No encontré") {
		t.Errorf("sin coincidencias debe decirlo, no inventar:\n%s", resp)
	}
}

func TestRAANoPremiaFichaRobadaKillough(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	ctx := context.Background()
	parte := "Correo de la casa — parte vigente: ezekiel 356 correos (hoy 10, sin leer 162); total 365 correos en los buzones (hoy 11, sin leer 163)."
	if err := mem.FijarEstado(ctx, "correo", parte); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{memoria: mem}
	hechos := c.hechosDurosRAA(ctx, "Revisa si tengo align correo de la Killough", parte)
	for _, h := range hechos {
		if h.Tipo == behavior.HechoConfirmado {
			t.Fatalf("RAA premió la ficha robada: %+v", hechos)
		}
	}
	// La respuesta que sí contesta la búsqueda tampoco se
	// premia por números del parte: sin evidencia dura de
	// la búsqueda, cuarentena.
	hechos = c.hechosDurosRAA(ctx, "Revisa si tengo align correo de la Killough",
		"Sí: 1 correo de killough: Vales para pavo.")
	for _, h := range hechos {
		if h.Tipo == behavior.HechoConfirmado {
			t.Fatalf("RAA premió sin evidencia de la búsqueda: %+v", hechos)
		}
	}
}
