package core

import (
	"bytes"
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	"igor/internal/tools/remote"
)

// Bajas familia 3, zona A (reloj, zona, UTF-8): sellos con
// zona, «hoy» parseando la fecha del correo y recortes que
// no parten runas.

func TestBitacoraSellaConZona(t *testing.T) {
	var buf bytes.Buffer
	BitacoraEnMemoria(&buf).Info("hola")
	sello := regexp.MustCompile(`^\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2} [+-]\d{2}:\d{2} \[info\] hola\n$`)
	if !sello.MatchString(buf.String()) {
		t.Fatalf("la línea de bitácora no lleva zona: %q", buf.String())
	}
}

func TestSelloNotaConZona(t *testing.T) {
	zona := time.FixedZone("CST", -6*60*60)
	fecha := time.Date(2026, 12, 4, 19, 46, 0, 0, zona) // viernes
	if got := selloNota(fecha); got != "viernes, 4 de diciembre de 2026 — 19:46 -06:00" {
		t.Fatalf("selloNota = %q, quiero con desplazamiento de zona", got)
	}
}

func TestPartesSellanConZona(t *testing.T) {
	zona := time.FixedZone("CST", -6*60*60)
	fecha := time.Date(2026, 12, 10, 23, 30, 0, 0, zona)
	correo := textoParteCorreo([]remote.BuzonCorreo{
		{Usuario: "ezekiel", Total: 1, Hoy: 1, SinLeer: 1},
	}, fecha)
	if !strings.Contains(correo, "parte vigente del 2026-12-10 23:30 -06:00") {
		t.Fatalf("el parte de correo no sella con zona: %s", correo)
	}
	act := textoParteActualizaciones(nil, fecha)
	if !strings.Contains(act, "parte vigente del 2026-12-10 23:30 -06:00") {
		t.Fatalf("el parte de actualizaciones no sella con zona: %s", act)
	}
	act = textoParteActualizaciones([]string{"tailscale"}, fecha)
	if !strings.Contains(act, "parte vigente del 2026-12-10 23:30 -06:00") {
		t.Fatalf("el parte de actualizaciones con paquetes no sella con zona: %s", act)
	}
}

// «Hoy» se decide parseando la fecha con su zona y
// convirtiéndola a la zona local, no por el prefijo del
// texto: un correo de ayer local sellado en otra zona con
// fecha de hoy no es de hoy, uno de hoy local sellado con
// fecha de ayer sí, y una fecha ilegible con prefijo de
// hoy no cuenta.
func TestParteDiarioHoyParseaFechaConZona(t *testing.T) {
	ahora := time.Now()
	_, desplazamiento := ahora.Zone()
	inicioHoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())
	// Ayer 23:00 local, escrito en una zona dos horas por
	// delante: el texto dice hoy 01:00, pero local es ayer.
	ayerLocal := inicioHoy.Add(-time.Hour)
	fechaAyer := ayerLocal.In(time.FixedZone("", desplazamiento+2*60*60)).
		Format("2006-01-02 15:04:05 -0700")
	// Hoy 00:30 local, escrito en una zona dos horas por
	// detrás: el texto dice ayer 22:30, pero local es hoy.
	hoyLocal := inicioHoy.Add(30 * time.Minute)
	fechaHoy := hoyLocal.In(time.FixedZone("", desplazamiento-2*60*60)).
		Format("2006-01-02 15:04:05 -0700")
	brazo := &brazoMentira{correoLista: []remote.CorreoResumen{
		{UID: 1, De: "a@ejemplo.com", Asunto: "de ayer", Fecha: fechaAyer, Dominio: "ejemplo.com"},
		{UID: 2, De: "b@ejemplo.com", Asunto: "de hoy", Fecha: fechaHoy, Dominio: "ejemplo.com"},
		{UID: 3, De: "c@ejemplo.com", Asunto: "fecha-rota",
			Fecha: ahora.Format("2006-01-02") + " no-es-hora", Dominio: "ejemplo.com"},
	}}
	c, _ := coordinadorConMentira(t, brazo)
	c.cfg = &Config{BaseDir: t.TempDir()}
	parte, err := c.ParteDiarioCorreo(context.Background(), "ezekiel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "de hoy") {
		t.Errorf("el correo de hoy local (sellado en otra zona) falta:\n%s", parte)
	}
	if strings.Contains(parte, "de ayer") {
		t.Errorf("el correo de ayer local entró por prefijo:\n%s", parte)
	}
	if strings.Contains(parte, "fecha-rota") {
		t.Errorf("una fecha ilegible con prefijo de hoy contó como de hoy:\n%s", parte)
	}
}

func TestOjosNombreConAcentoInicial(t *testing.T) {
	texto := "[veo a ÁNGELA (0.90) ] Igor, dime quién soy yo."
	resp, ok := respuestaDeOjos(Peticion{Canal: "telefono", Quien: QuienEsequiel},
		texto, strings.ToLower(texto))
	if !ok || resp != "Eres Ángela." {
		t.Fatalf("respuestaDeOjos = %q, %v; quiero «Eres Ángela.»", resp, ok)
	}
}

func TestEsCopiaCrudaNoParteUTF8(t *testing.T) {
	// 81 runas: el arranque de 80 runas termina en la á,
	// que en bytes ocupa dos; cortar en el byte 80 la parte
	// y la copia dejaba de reconocerse.
	contenido := strings.Repeat("a", 79) + "á" + "b"
	if !esCopiaCruda("dijo: "+contenido, contenido) {
		t.Error("el arranque literal de 80 runas es copia cruda aunque la runa 80 sea multibyte")
	}
	// Borde en runas: 80 runas exactas no cuentan como
	// arranque largo, pesen los bytes que pesen.
	ochenta := strings.Repeat("á", 80)
	if esCopiaCruda("dijo: "+ochenta, ochenta) {
		t.Error("con 80 runas exactas el arranque no cuenta como copia larga")
	}
	// Y 40 runas multibyte no son un arranque de 80: en
	// bytes pesan 80, y el corte por bytes las daba por
	// arranque largo.
	larga := strings.Repeat("á", 41) + strings.Repeat("b", 60)
	if esCopiaCruda("dijo: "+strings.Repeat("á", 40), larga) {
		t.Error("40 runas no son el arranque de 80, pesen los bytes que pesen")
	}
}
