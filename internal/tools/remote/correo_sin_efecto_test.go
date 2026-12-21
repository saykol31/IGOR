package remote

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// Arreglo UIDVALIDITY (2026-12-15): un fallo de transporte
// ANTES del verbo (mailbox status, fetch de revisión) no
// tocó el buzón: lleva el centinela ErrCorreoSinEfecto y la
// propuesta aprobada no se quema. Todo lo demás —UIDVALIDITY
// cambiada, rechazo definitivo del lote, error del propio
// verbo (ambiguo) o verificación post-verbo— NO lleva el
// centinela: la propuesta se consume.

type guionSinEfecto struct {
	verbos      int
	estados     int
	fetches     int
	fallarEn    string // "status1", "status2", "fetch1", "flags", "status3", "fetch2"
	validez     []int
	remitente   string
	aplicarFlag bool
}

func (g *guionSinEfecto) ejecutar(_ context.Context, comando string) (string, error) {
	switch {
	case strings.Contains(comando, "mailbox status"):
		g.estados++
		if g.fallarEn == fmt.Sprintf("status%d", g.estados) {
			return "", errors.New("sudo: comando no permitido (simulado)")
		}
		v := g.validez[len(g.validez)-1]
		if g.estados-1 < len(g.validez) {
			v = g.validez[g.estados-1]
		}
		return fmt.Sprintf("INBOX uidvalidity=%d\n", v), nil
	case strings.Contains(comando, "flags add"):
		g.verbos++
		if g.fallarEn == "flags" {
			return "", errors.New("transporte caído a mitad del verbo (simulado)")
		}
		if g.aplicarFlag {
			// el fetch de verificación verá \Seen vía fetches>=2
		}
		return "", nil
	case strings.Contains(comando, "fetch"):
		g.fetches++
		if g.fallarEn == fmt.Sprintf("fetch%d", g.fetches) {
			return "", errors.New("ssh caído (simulado)")
		}
		flags := ""
		if g.fetches >= 2 && g.aplicarFlag {
			flags = `\Seen`
		}
		de := g.remitente
		if de == "" {
			de = "a@ejemplo.com"
		}
		return "uid: 7\nguid: guid-7\nhdr.from: Alguien <" + de + ">\nhdr.subject: Hola\ndate.received: 2026-12-15 10:00:00\nflags: " + flags + "\n", nil
	default:
		return "", nil
	}
}

func TestCorreoSinEfectoPreVerbo(t *testing.T) {
	for _, fallarEn := range []string{"status1", "fetch1", "status2"} {
		t.Run(fallarEn, func(t *testing.T) {
			g := &guionSinEfecto{fallarEn: fallarEn, validez: []int{123}, aplicarFlag: true}
			b := &Brazo{ejecutarFn: g.ejecutar}
			_, err := b.MarcarLeidoCorreo(context.Background(), "ezekiel", []int{7})
			if err == nil {
				t.Fatal("debió fallar")
			}
			if !errors.Is(err, ErrCorreoSinEfecto) {
				t.Fatalf("fallo pre-verbo sin centinela ErrCorreoSinEfecto: %v", err)
			}
			if g.verbos != 0 {
				t.Fatalf("el verbo corrió %d veces pese al fallo pre-efecto", g.verbos)
			}
		})
	}
}

func TestCorreoConEfectoORechazoNoLlevaCentinela(t *testing.T) {
	casos := []struct {
		nombre string
		guion  *guionSinEfecto
		verbos int
	}{
		{"uidvalidity cambiada", &guionSinEfecto{validez: []int{123, 124}, aplicarFlag: true}, 0},
		{"rechazo smart-tag", &guionSinEfecto{validez: []int{123}, remitente: "bus@smart-tag.net", aplicarFlag: true}, 0},
		{"flags add ambiguo", &guionSinEfecto{fallarEn: "flags", validez: []int{123}, aplicarFlag: true}, 1},
		{"status post-verbo", &guionSinEfecto{fallarEn: "status3", validez: []int{123}, aplicarFlag: true}, 1},
		{"fetch verificacion", &guionSinEfecto{fallarEn: "fetch2", validez: []int{123}, aplicarFlag: true}, 1},
		{"sin seen tras verbo", &guionSinEfecto{validez: []int{123}, aplicarFlag: false}, 1},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			b := &Brazo{ejecutarFn: caso.guion.ejecutar}
			_, err := b.MarcarLeidoCorreo(context.Background(), "ezekiel", []int{7})
			if err == nil {
				t.Fatal("debió fallar")
			}
			if errors.Is(err, ErrCorreoSinEfecto) {
				t.Fatalf("error con efecto posible/rechazo definitivo llevó centinela: %v", err)
			}
			if caso.guion.verbos != caso.verbos {
				t.Fatalf("verbos = %d, quiero %d", caso.guion.verbos, caso.verbos)
			}
		})
	}
}
