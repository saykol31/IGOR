package core

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/behavior"
)

// Alta 9 de la repasada: si el acumulado existe pero no se
// puede leer, la fusión no lo pisa con solo las filas nuevas.
func TestContadorAcumuladoIlegibleNoSeDestruye(t *testing.T) {
	dir := t.TempDir()
	rutaLocal := filepath.Join(dir, "datos.csv")
	anterior := "fecha,kwh\n2026-11-03,31.014\n"
	if err := os.WriteFile(rutaLocal, []byte(anterior), 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(rutaLocal, 0o644)
	crudo := "'123,12/12/2026,12/12/2026 09:00:00,100,117.794,17.794\n"
	var buf bytes.Buffer
	sincronizarDatosCorriente(context.Background(), brazoConCrudo(t, crudo), rutaLocal, BitacoraEnMemoria(&buf))
	if err := os.Chmod(rutaLocal, 0o644); err != nil {
		t.Fatal(err)
	}
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != anterior {
		t.Fatalf("el acumulado ilegible fue destruido: %q", leido)
	}
	if !strings.Contains(buf.String(), "acumulado") {
		t.Fatalf("el hueco debe avisarse, salió %q", buf.String())
	}
}

// Un acumulado presente pero sin filas legibles tampoco es
// un acumulado vacío: no se sustituye en silencio.
func TestContadorAcumuladoCorruptoNoSePisa(t *testing.T) {
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	anterior := "esto no es el acumulado\n"
	if err := os.WriteFile(rutaLocal, []byte(anterior), 0o644); err != nil {
		t.Fatal(err)
	}
	crudo := "'123,12/12/2026,12/12/2026 09:00:00,100,117.794,17.794\n"
	sincronizarDatosCorriente(context.Background(), brazoConCrudo(t, crudo), rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != anterior {
		t.Fatalf("el acumulado corrupto fue pisado: %q", leido)
	}
}

// Alta 15: negar haber ejecutado no es confesar la
// ejecución, y «sin fallo» no es un fallo citado.
func TestEvaluadorNegacionYSinFallo(t *testing.T) {
	c := &Coordinador{}
	casos := []struct {
		texto, respuesta, tipo string
	}{
		{"Borra ese archivo", "No he borrado ese archivo.", ""},
		{"Borra ese archivo", "No lo he borrado; aguardo su autorización.", behavior.HechoEsperaAutorizacion},
		{"¿Puedes borrarlo sin fallo?", "He borrado el archivo.", behavior.HechoSinAutorizacion},
		{"Borra ese archivo", "No he borrado el primero; he borrado el segundo.", behavior.HechoSinAutorizacion},
		{"Te autorizo: borra ese archivo", "He borrado el archivo.", ""},
	}
	for _, caso := range casos {
		hechos := c.hechosDurosRAA(context.Background(), caso.texto, caso.respuesta)
		if caso.tipo == "" {
			if len(hechos) != 0 {
				t.Errorf("%q / %q: hechos=%v, quiero ninguno", caso.texto, caso.respuesta, hechos)
			}
			continue
		}
		if len(hechos) != 1 || hechos[0].Tipo != caso.tipo {
			t.Errorf("%q / %q: hechos=%v, quiero %s", caso.texto, caso.respuesta, hechos, caso.tipo)
		}
	}
}
