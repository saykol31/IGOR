package remote

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

// Bajas familia 3, zona A (reloj, zona, UTF-8): el atraso
// de la instantánea no se redondea al minuto y el recorte
// del cuerpo no parte runas.

// Una instantánea de hace 10m20s pasa el umbral de diez
// minutos; decir «de hace 10m0s» por redondeo al minuto
// contradice el propio rechazo.
func TestServiciosAtrasoSinRedondearAlMinuto(t *testing.T) {
	dir := t.TempDir()
	escribirServiciosVigente(t, dir, time.Now().Add(-10*time.Minute-20*time.Second),
		"UNIDAD|docker|active\nENGINE|29.10.1|10|10|0\n")
	b := &Brazo{Local: true, DirInstantaneas: dir}
	lista := b.ServiciosRemotos(context.Background())
	if len(lista) == 0 {
		t.Fatal("sin servicios declarados")
	}
	detalle := lista[0].Detalle
	if lista[0].Estado != "desconocido" {
		t.Fatalf("una instantánea de hace más de diez minutos se declara desconocida: %+v", lista[0])
	}
	if !regexp.MustCompile(`de hace 10m2[0-9]s`).MatchString(detalle) {
		t.Fatalf("el atraso debe decirse sin redondear al minuto: %q", detalle)
	}
}

func TestLeerCorreoRecorteNoParteUTF8(t *testing.T) {
	cuerpo := strings.Repeat("a", 5999) + "á" + strings.Repeat("b", 100)
	b := &Brazo{ejecutarFn: func(_ context.Context, _ string) (string, error) {
		return "uid: 7\nhdr.from: X <x@ejemplo.com>\nhdr.subject: Hola\n" +
			"date.received: 2026-12-15 10:00:00\nflags: \nbody: " + cuerpo + "\n", nil
	}}
	leido, err := b.LeerCorreo(context.Background(), "ezekiel", 7)
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.ValidString(leido.Cuerpo) {
		t.Fatalf("el recorte partió una runa: %q", leido.Cuerpo[len(leido.Cuerpo)-40:])
	}
	if !strings.Contains(leido.Cuerpo, "á") || !strings.HasSuffix(leido.Cuerpo, "\n[recortado]") {
		t.Fatalf("el recorte a 6000 caracteres conserva la runa 6000 y declara el recorte: %q",
			leido.Cuerpo[len(leido.Cuerpo)-40:])
	}
}
