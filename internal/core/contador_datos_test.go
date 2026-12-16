package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/tools/remote"
)

// La alimentación del contador por el brazo (2026-12-05,
// curada 2026-12-14): el crudo de la Legion aterriza en
// datos-crudo.csv y la ruta del contador recibe la
// fusión convertida fecha,kwh — nunca el crudo pisando
// el acumulado. Una traída fallida o ilegible no toca la
// copia que ya había.

func brazoConCrudo(t *testing.T, crudo string) *remote.Brazo {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, remote.NombreDatosCorriente), []byte(crudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return &remote.Brazo{Local: true, DirInstantaneas: dir}
}

func TestSincronizarDatosCorrienteSeparaYConvierte(t *testing.T) {
	crudo := "ESIID,USAGE_DATE,REVISION_DATE,START_READING,END_READING,USAGE_KWH\n" +
		"'123,12/04/2026,12/04/2026 08:33:14,100,127.002,27.002\n"
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	sincronizarDatosCorriente(context.Background(), brazoConCrudo(t, crudo), rutaLocal, BitacoraEnMemoria(nil))

	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != "fecha,kwh\n2026-12-04,27.002\n" {
		t.Fatalf("la ruta del contador lleva fecha,kwh convertido: %q", leido)
	}
	enCrudo, err := os.ReadFile(filepath.Join(filepath.Dir(rutaLocal), NombreDatosCrudo))
	if err != nil {
		t.Fatal(err)
	}
	if string(enCrudo) != crudo {
		t.Fatalf("el crudo vive en su ruta separada: %q", enCrudo)
	}
}

func TestSincronizarDatosCorrienteFundeSinPerderViejos(t *testing.T) {
	// El acumulado trae días viejos que el crudo ya no
	// trae y un 13-dic más nuevo que la copia del brazo:
	// la fusión conserva todo y el crudo manda en su
	// fecha.
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	anterior := "fecha,kwh\n2026-11-03,31.014\n2026-12-12,17.794\n2026-12-13,21.216\n"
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
		t.Fatalf("la fusión conserva viejos y el 13-dic: %q", leido)
	}
}

func TestSincronizarDatosCorrienteCuraAcumuladoEnCrudo(t *testing.T) {
	// El defecto viejo dejó el acumulado en crudo: la
	// fusión lo lee igual y lo devuelve convertido.
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	pisado := "'123,12/11/2026,12/11/2026 09:00:00,100,139.825,39.825\n"
	if err := os.WriteFile(rutaLocal, []byte(pisado), 0o644); err != nil {
		t.Fatal(err)
	}
	crudo := "'123,12/12/2026,12/12/2026 09:00:00,100,117.794,17.794\n"
	sincronizarDatosCorriente(context.Background(), brazoConCrudo(t, crudo), rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	esperado := "fecha,kwh\n2026-12-11,39.825\n2026-12-12,17.794\n"
	if string(leido) != esperado {
		t.Fatalf("el acumulado pisado se cura solo: %q", leido)
	}
}

func TestSincronizarDatosCorrienteSinCopiaNoToca(t *testing.T) {
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	anterior := "fecha,kwh\n2026-12-01,3\n"
	if err := os.WriteFile(rutaLocal, []byte(anterior), 0o644); err != nil {
		t.Fatal(err)
	}
	brazo := &remote.Brazo{Local: true, DirInstantaneas: t.TempDir()}
	sincronizarDatosCorriente(context.Background(), brazo, rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != anterior {
		t.Fatalf("sin traída, la copia anterior se queda: %q", leido)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(rutaLocal), NombreDatosCrudo)); !os.IsNotExist(err) {
		t.Fatalf("sin traída no nace crudo: %v", err)
	}
}

func TestSincronizarDatosCorrienteIlegibleNoToca(t *testing.T) {
	rutaLocal := filepath.Join(t.TempDir(), "datos.csv")
	anterior := "fecha,kwh\n2026-12-01,3\n"
	if err := os.WriteFile(rutaLocal, []byte(anterior), 0o644); err != nil {
		t.Fatal(err)
	}
	sincronizarDatosCorriente(context.Background(), brazoConCrudo(t, "esto,no,es,un,csv,de,corriente\n"), rutaLocal, BitacoraEnMemoria(nil))
	leido, err := os.ReadFile(rutaLocal)
	if err != nil {
		t.Fatal(err)
	}
	if string(leido) != anterior || strings.Contains(string(leido), "esto") {
		t.Fatalf("una traída ilegible no toca la copia: %q", leido)
	}
}
