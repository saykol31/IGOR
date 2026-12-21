package remote

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Caracterización rebanada 5: un sudo de mentira en PATH
// registra cada orden; smart-tag ya no rechaza (ley
// derogada 2026-12-20): se marca/archiva como cualquiera.
func brazoCorreoMentira(t *testing.T, remitente string) (*Brazo, string) {
	t.Helper()
	dir := t.TempDir()
	registro := filepath.Join(dir, "ordenes.log")
	// Sudo de mentira con estado: UIDVALIDITY fija, el fetch
	// refleja el efecto del verbo (Seen tras marcar, vacío
	// tras archivar) y el GUID consta en Archive.
	script := "#!/bin/sh\n" +
		"printf '%s\\n' \"$*\" >> \"" + registro + "\"\n" +
		"case \"$*\" in\n" +
		"  *'mailbox status'*) echo 'INBOX uidvalidity=123' ;;\n" +
		"  *'search mailbox Archive'*) echo 99 ;;\n" +
		"  *'flags add'*) touch \"" + dir + "/marcado\" ;;\n" +
		"  *'move Archive'*) touch \"" + dir + "/movido\" ;;\n" +
		"  *'mailbox create'*) exit 1 ;;\n" +
		"  *'fetch'*'mailbox Archive'*)\n" +
		"    printf 'uid: 99\\nguid: guid-7\\nhdr.from: X <x@" + remitente + ">\\nhdr.subject: Hola\\ndate.received: 2026-12-15 10:00:00\\nflags: \\n' ;;\n" +
		"  *fetch*)\n" +
		"    if [ -f \"" + dir + "/movido\" ]; then exit 0; fi\n" +
		"    flags=''\n" +
		"    if [ -f \"" + dir + "/marcado\" ]; then flags='\\Seen'; fi\n" +
		"    printf 'uid: 7\\nguid: guid-7\\nhdr.from: X <x@" + remitente + ">\\nhdr.subject: Hola\\ndate.received: 2026-12-15 10:00:00\\nflags: %s\\n' \"$flags\" ;;\n" +
		"esac\n"
	if err := os.WriteFile(filepath.Join(dir, "sudo"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return &Brazo{Local: true}, registro
}

func TestCorreoVerbosCaracterizacion(t *testing.T) {
	ctx := context.Background()
	for _, caso := range []struct {
		nombre, orden string
		llamar        func(*Brazo) ([]CorreoResumen, error)
	}{
		{"marcar", "flags add", func(b *Brazo) ([]CorreoResumen, error) {
			return b.MarcarLeidoCorreo(ctx, "ezekiel", []int{7})
		}},
		{"archivar", "move Archive", func(b *Brazo) ([]CorreoResumen, error) {
			return b.ArchivarCorreo(ctx, "ezekiel", []int{7})
		}},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			brazo, registro := brazoCorreoMentira(t, "example.com")
			lista, err := caso.llamar(brazo)
			ordenes, _ := os.ReadFile(registro)
			if err != nil || len(lista) != 1 || !strings.Contains(string(ordenes), caso.orden) {
				t.Fatalf("%v %v ordenes=%s", lista, err, ordenes)
			}
			brazo, registro = brazoCorreoMentira(t, "smart-tag.net")
			if _, err = caso.llamar(brazo); err != nil {
				t.Fatalf("smart-tag debió pasar al verbo tras la derogación: %v", err)
			}
			ordenes, _ = os.ReadFile(registro)
			if !strings.Contains(string(ordenes), caso.orden) {
				t.Fatalf("smart-tag no llegó al verbo: %s", ordenes)
			}
		})
	}
}
