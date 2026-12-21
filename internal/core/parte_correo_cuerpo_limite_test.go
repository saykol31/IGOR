package core

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Fallo de Esequiel, 2026-12-20: el parte de las 8:30 tiene
// hora límite de recuperación 12:00 — pasado el mediodía no
// sale de noche; se omite, se anota y el día queda marcado.
// Corrección de la misma noche: el parte ya no lee el cuerpo
// literal de los importantes; nombra remitente y asunto, y
// el cuerpo solo se resume cuando Esequiel pregunta qué dice
// un remitente concreto.

func TestParteCorreo830HoraLimite1200(t *testing.T) {
	zona, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	// Antes de la límite sí recupera: 11:59 sale.
	c, avisador := coordinadorCorreoResumen(t)
	ctx := context.Background()
	if _, err := c.enviarParteCorreo830SiToca(ctx, time.Date(2026, 12, 15, 22, 0, 0, 0, zona)); err != nil {
		t.Fatal(err)
	}
	enviado, err := c.enviarParteCorreo830SiToca(ctx, time.Date(2026, 12, 16, 11, 59, 0, 0, zona))
	if err != nil || !enviado || len(avisador.alertas) != 1 {
		t.Fatalf("11:59 debió recuperar: enviado=%v err=%v alertas=%d", enviado, err, len(avisador.alertas))
	}

	// A las 12:00 ya no: omite, marca el día y no sale de
	// noche; al día siguiente a las 8:30 sale normal.
	c2, avisador2 := coordinadorCorreoResumen(t)
	if _, err := c2.enviarParteCorreo830SiToca(ctx, time.Date(2026, 12, 15, 22, 0, 0, 0, zona)); err != nil {
		t.Fatal(err)
	}
	for _, hora := range []time.Time{
		time.Date(2026, 12, 16, 12, 0, 0, 0, zona),
		time.Date(2026, 12, 16, 23, 0, 0, 0, zona),
	} {
		enviado, err = c2.enviarParteCorreo830SiToca(ctx, hora)
		if err != nil || enviado || len(avisador2.alertas) != 0 {
			t.Fatalf("%v debió omitir por hora límite: enviado=%v err=%v alertas=%d",
				hora, enviado, err, len(avisador2.alertas))
		}
	}
	enviado, err = c2.enviarParteCorreo830SiToca(ctx, time.Date(2026, 12, 17, 8, 30, 0, 0, zona))
	if err != nil || !enviado || len(avisador2.alertas) != 1 {
		t.Fatalf("día siguiente 8:30: enviado=%v err=%v alertas=%d", enviado, err, len(avisador2.alertas))
	}
}

func TestParteDiarioSinCuerpoLiteral(t *testing.T) {
	c, _ := coordinadorCorreoResumen(t)
	brazo := c.brazo.(*brazoMentira)
	brazo.correoLeidoPor = map[int]remote.CorreoLeido{
		10: {Cuerpo: "La reunión es mañana a las 9.\nTrae la carpeta."},
		9:  {Cuerpo: strings.Repeat("á", 900)},
		6:  {Cuerpo: "CUERPO-PHISHING-NO-LEER"},
	}
	parte, err := c.ParteDiarioCorreo(context.Background(), "ezekiel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	for _, esperado := range []string{
		"- escuela@parentsquare.com · Reunión mañana",
		"- banco@email.schwab.com · Documento listo",
	} {
		if !strings.Contains(parte, esperado) {
			t.Errorf("al parte le falta %q:\n%s", esperado, parte)
		}
	}
	for _, prohibido := range []string{
		"La reunión es mañana a las 9.",
		"Trae la carpeta.",
		"CUERPO-PHISHING-NO-LEER",
		"cuerpo recortado",
		"cuerpo solo de los primeros",
		"ááá",
	} {
		if strings.Contains(parte, prohibido) {
			t.Errorf("el parte no debe traer cuerpo literal %q:\n%s", prohibido, parte)
		}
	}
	if len(brazo.leidosUIDs) != 0 {
		t.Errorf("el parte no debe leer cuerpos: %v", brazo.leidosUIDs)
	}
}

func TestParteDiarioImportantesSinLeerCuerpos(t *testing.T) {
	c, _ := coordinadorCorreoResumen(t)
	brazo := c.brazo.(*brazoMentira)
	hoy := time.Now().Format("2006-01-02")
	brazo.correoLista = nil
	brazo.correoLeidoPor = map[int]remote.CorreoLeido{}
	for uid := 20; uid >= 14; uid-- {
		brazo.correoLista = append(brazo.correoLista, remote.CorreoResumen{
			UID: uid, De: "escuela@parentsquare.com",
			Asunto: fmt.Sprintf("Aviso %d", uid), Fecha: hoy + " 07:00:00",
			Dominio: "parentsquare.com",
		})
		brazo.correoLeidoPor[uid] = remote.CorreoLeido{Cuerpo: fmt.Sprintf("cuerpo-%d", uid)}
	}
	parte, err := c.ParteDiarioCorreo(context.Background(), "ezekiel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	for uid := 20; uid >= 14; uid-- {
		if !strings.Contains(parte, fmt.Sprintf("Aviso %d", uid)) {
			t.Errorf("falta el asunto %d:\n%s", uid, parte)
		}
		if strings.Contains(parte, fmt.Sprintf("cuerpo-%d", uid)) {
			t.Errorf("el parte trae el cuerpo literal %d:\n%s", uid, parte)
		}
	}
	if len(brazo.leidosUIDs) != 0 {
		t.Errorf("el parte no debe leer ningún cuerpo: %v", brazo.leidosUIDs)
	}
}
