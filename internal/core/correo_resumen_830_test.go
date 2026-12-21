package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Fallo 2026-12-15: «dame el resumen del correo» caía al
// motor, que usó una ficha vieja con fecha falsa. El resumen
// es mano medular, como el parte diario.
func TestPideResumenCorreoEsRutaMedular(t *testing.T) {
	si := []string{
		"dame el resumen del correo",
		"resúmeme el correo",
		"qué correos importantes llegaron",
		"novedades del buzón",
		"parte diario del correo",
	}
	for _, texto := range si {
		if !pideParteDiarioCorreo(texto) {
			t.Errorf("debió pedir parte diario: %q", texto)
		}
		if r := rutaRealAproximada(Peticion{Quien: QuienEsequiel}, texto, texto); r != "reflejo-medular" {
			t.Errorf("%q ruta=%q, quiero reflejo-medular", texto, r)
		}
	}
	no := []string{
		"envía el resumen por correo",
		"escribe un correo importante",
		"cuéntame un chiste",
	}
	for _, texto := range no {
		if pideParteDiarioCorreo(texto) {
			t.Errorf("no debió pedir parte diario: %q", texto)
		}
	}
}

func coordinadorCorreoResumen(t *testing.T) (*Coordinador, *avisadorMentira) {
	t.Helper()
	hoy := time.Now().Format("2006-01-02")
	ayer := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	brazo := &brazoMentira{
		buzones: []remote.BuzonCorreo{{Usuario: "ezekiel", Total: 351, Hoy: 37, SinLeer: 181}},
		correoLista: []remote.CorreoResumen{
			{UID: 10, De: "escuela@parentsquare.com", Asunto: "Reunión mañana", Fecha: hoy + " 07:00:00", Dominio: "parentsquare.com"},
			{UID: 9, De: "banco@email.schwab.com", Asunto: "Documento listo", Fecha: ayer + " 18:00:00", Dominio: "email.schwab.com"},
			{UID: 8, De: "tienda@ejemplo.com", Asunto: "Oferta", Fecha: hoy + " 06:00:00", Dominio: "ejemplo.com"},
			{UID: 7, De: "pizza@my.pizzahut.com", Asunto: "Cupón", Fecha: hoy + " 05:00:00", Dominio: "my.pizzahut.com"},
			{UID: 6, De: "Banco <aviso@malo.example>", Asunto: "Verifica tu cuenta", Fecha: ayer + " 20:00:00", Dominio: "malo.example", Phishing: true, Motivo: "nombre de marca sin dominio concordante"},
		},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	libreta := "## Importantes\n- parentsquare.com\n- email.schwab.com\n\n## Ruido\n- my.pizzahut.com\n"
	if err := os.WriteFile(filepath.Join(dir, "memory", "REMITENTES.md"), []byte(libreta), 0o644); err != nil {
		t.Fatal(err)
	}
	c.cfg = &Config{BaseDir: dir}
	return c, avisador
}

func TestParteDiarioResumenDeterminista(t *testing.T) {
	c, _ := coordinadorCorreoResumen(t)
	parte, err := c.ParteDiarioCorreo(context.Background(), "ezekiel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	// Fallo de Esequiel, 2026-12-20: la cabecera con fecha
	// y hora es para consumo interno del motor (historia
	// estampada y línea «Ahora»), no se dice en el chat.
	for _, prohibido := range []string{
		"Parte de correo de ezekiel",
		"America/Chicago",
		"cuenta exacta de la mano",
		"uid ",
	} {
		if strings.Contains(parte, prohibido) {
			t.Errorf("el parte no debe decir la cabecera interna %q:\n%s", prohibido, parte)
		}
	}
	if !strings.HasPrefix(parte, "total 351, hoy 37, sin leer 181") {
		t.Errorf("el parte debe abrir con la cuenta, sin cabecera:\n%s", parte)
	}
	for _, esperado := range []string{
		"total 351, hoy 37, sin leer 181",
		"Lo importante",
		"- escuela@parentsquare.com · Reunión mañana",
		"- banco@email.schwab.com · Documento listo", // importante sin leer de ayer: en el parte de la mañana no se pierde
		"- tienda@ejemplo.com · Oferta",
		"- PHISHING Banco <aviso@malo.example> · Verifica tu cuenta",
		"PHISHING",
		"1 de ruido conocido",
	} {
		if !strings.Contains(parte, esperado) {
			t.Errorf("al parte le falta %q:\n%s", esperado, parte)
		}
	}
}

func TestParteCorreo830UnaVezAlDia(t *testing.T) {
	c, avisador := coordinadorCorreoResumen(t)
	ctx := context.Background()
	zona, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	// Primera vez, de noche: línea base, no manda el parte
	// de la mañana a las 22:00.
	noche := time.Date(2026, 12, 15, 22, 0, 0, 0, zona)
	enviado, err := c.enviarParteCorreo830SiToca(ctx, noche)
	if err != nil || enviado || len(avisador.alertas) != 0 {
		t.Fatalf("línea base: enviado=%v err=%v alertas=%d", enviado, err, len(avisador.alertas))
	}
	antes := time.Date(2026, 12, 16, 8, 29, 0, 0, zona)
	if enviado, err = c.enviarParteCorreo830SiToca(ctx, antes); err != nil || enviado {
		t.Fatalf("antes de las 8:30: enviado=%v err=%v", enviado, err)
	}
	hora := time.Date(2026, 12, 16, 8, 30, 0, 0, zona)
	if enviado, err = c.enviarParteCorreo830SiToca(ctx, hora); err != nil || !enviado {
		t.Fatalf("a las 8:30: enviado=%v err=%v", enviado, err)
	}
	if len(avisador.alertas) != 1 || !strings.Contains(avisador.alertas[0].Titulo, "8:30") ||
		!strings.Contains(avisador.alertas[0].Detalle, "total 351, hoy 37, sin leer 181") {
		t.Fatalf("alerta del parte: %+v", avisador.alertas)
	}
	if enviado, err = c.enviarParteCorreo830SiToca(ctx, hora.Add(time.Minute)); err != nil || enviado || len(avisador.alertas) != 1 {
		t.Fatalf("duplicado: enviado=%v err=%v alertas=%d", enviado, err, len(avisador.alertas))
	}
}

func TestProximaParteCorreo830ZonaYDST(t *testing.T) {
	zona, err := time.LoadLocation("America/Chicago")
	if err != nil {
		t.Fatal(err)
	}
	antes := time.Date(2026, 3, 7, 9, 0, 0, 0, zona) // víspera del salto de primavera
	proxima := proximaParteCorreo830(antes)
	if proxima.Day() != 8 || proxima.Hour() != 8 || proxima.Minute() != 30 {
		t.Fatalf("próxima=%v", proxima)
	}
	if _, desplazamiento := proxima.Zone(); desplazamiento != -5*60*60 {
		t.Fatalf("desplazamiento CDT=%d, quiero -18000 (%v)", desplazamiento, proxima)
	}
}

// Fallo 2026-12-16: noreply@propel.app es la comida EBT;
// importante destacado en el parte, sin hacerlo intocable.
func TestPropelImportanteDestacadoNoIntocable(t *testing.T) {
	dir := t.TempDir()
	libreta := "## Importantes destacados\n- propel.app — noreply@propel.app, la comida EBT\n\n## Ruido\n- my.pizzahut.com\n"
	if err := os.WriteFile(filepath.Join(dir, "REMITENTES.md"), []byte(libreta), 0o644); err != nil {
		t.Fatal(err)
	}
	importantes, ruido, err := clasesRemitentes(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !importantes["propel.app"] || ruido["propel.app"] {
		t.Fatalf("propel.app debe ser importante y no ruido: imp=%v ruido=%v", importantes, ruido)
	}
}
