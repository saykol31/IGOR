package remote

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

// correoDeMentira simula doveadm con estado: el verbo puede
// aplicar el efecto o no, y UIDVALIDITY puede cambiar.
type correoDeMentira struct {
	visto     bool
	enInbox   bool
	enArchive bool
	validez   []int
	llamadas  int
	verbos    int
	aplicar   bool
}

func (m *correoDeMentira) ejecutar(_ context.Context, comando string) (string, error) {
	switch {
	case strings.Contains(comando, "mailbox status"):
		v := m.validez[len(m.validez)-1]
		if m.llamadas < len(m.validez) {
			v = m.validez[m.llamadas]
		}
		m.llamadas++
		return fmt.Sprintf("INBOX uidvalidity=%d\n", v), nil
	case strings.Contains(comando, "search mailbox Archive guid"):
		if m.enArchive {
			return "99\n", nil
		}
		return "", nil
	case strings.Contains(comando, "fetch") && strings.Contains(comando, "mailbox Archive"):
		if !m.enArchive {
			return "", nil
		}
		return "uid: 99\nguid: guid-7\nhdr.from: Alguien <a@ejemplo.com>\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: \n", nil
	case strings.Contains(comando, "fetch"):
		if !m.enInbox {
			return "", nil
		}
		flags := ""
		if m.visto {
			flags = `\Seen`
		}
		return "uid: 7\nguid: guid-7\nhdr.from: Alguien <a@ejemplo.com>\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: " + flags + "\n", nil
	case strings.Contains(comando, "flags add"):
		m.verbos++
		if m.aplicar {
			m.visto = true
		}
		return "", nil
	case strings.Contains(comando, "move Archive"):
		m.verbos++
		if m.aplicar {
			m.enInbox = false
			m.enArchive = true
		}
		return "", nil
	default:
		return "", nil
	}
}

func brazoCorreo(m *correoDeMentira) *Brazo {
	return &Brazo{ejecutarFn: m.ejecutar}
}

// Alta 29: marcar se afirma solo si al re-leer consta \Seen.
func TestMarcarVerificaEfecto(t *testing.T) {
	m := &correoDeMentira{enInbox: true, validez: []int{123}, aplicar: true}
	lista, err := brazoCorreo(m).MarcarLeidoCorreo(context.Background(), "ezekiel", []int{7})
	if err != nil {
		t.Fatal(err)
	}
	if len(lista) != 1 || !lista[0].Leido {
		t.Fatalf("lista verificada: %+v", lista)
	}
}

func TestMarcarSinEfectoNoAfirma(t *testing.T) {
	m := &correoDeMentira{enInbox: true, validez: []int{123}, aplicar: false}
	if _, err := brazoCorreo(m).MarcarLeidoCorreo(context.Background(), "ezekiel", []int{7}); err == nil {
		t.Fatal("marcar sin efecto verificado debió ser error, no éxito afirmado")
	}
}

// Alta 29: archivar se afirma solo si salió de INBOX y su GUID
// consta en Archive.
func TestArchivarVerificaEfecto(t *testing.T) {
	m := &correoDeMentira{enInbox: true, validez: []int{123}, aplicar: true}
	if _, err := brazoCorreo(m).ArchivarCorreo(context.Background(), "ezekiel", []int{7}); err != nil {
		t.Fatal(err)
	}
}

func TestArchivarSinEfectoNoAfirma(t *testing.T) {
	m := &correoDeMentira{enInbox: true, validez: []int{123}, aplicar: false}
	if _, err := brazoCorreo(m).ArchivarCorreo(context.Background(), "ezekiel", []int{7}); err == nil {
		t.Fatal("archivar sin efecto verificado debió ser error")
	}
}

// Alta 29: si UIDVALIDITY cambia entre revisar el lote y el
// verbo, los uids ya no nombran los mismos correos: no se toca.
func TestCorreoUidvalidityCambiadaNoToca(t *testing.T) {
	m := &correoDeMentira{enInbox: true, validez: []int{123, 124}, aplicar: true}
	if _, err := brazoCorreo(m).MarcarLeidoCorreo(context.Background(), "ezekiel", []int{7}); err == nil {
		t.Fatal("UIDVALIDITY cambiada debió detener el verbo")
	}
	if m.verbos != 0 {
		t.Fatalf("el verbo corrió con UIDVALIDITY cambiada: %d", m.verbos)
	}
}
