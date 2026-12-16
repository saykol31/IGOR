package scheduler

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type bitacoraFalsa struct{ errores []string }

func (b *bitacoraFalsa) Aviso(string, ...any) {}
func (b *bitacoraFalsa) Error(formato string, args ...any) {
	b.errores = append(b.errores, formato)
}

// Medias repasada: estado corrupto no se traga en silencio
// ni se sobrescribe: se aparta con su nombre, se avisa por
// bitácora y el calendario nace vacío declarado.
func TestEstadoCorruptoSeApartaYAvisa(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	if err := os.WriteFile(ruta, []byte("{esto no es json"), 0o644); err != nil {
		t.Fatal(err)
	}
	bit := &bitacoraFalsa{}
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), bit, ruta)
	estado := p.cargarEstado()
	if len(estado.Proximas) != 0 {
		t.Fatalf("corrupto debió nacer vacío: %+v", estado)
	}
	if len(bit.errores) == 0 {
		t.Fatal("el estado corrupto debió avisarse por bitácora")
	}
	apartado := ruta + ".corrupto"
	crudo, err := os.ReadFile(apartado)
	if err != nil || !strings.Contains(string(crudo), "esto no es json") {
		t.Fatalf("el corrupto debió apartarse intacto en %s: %v", apartado, err)
	}
	if _, err := os.Stat(ruta); !os.IsNotExist(err) {
		t.Fatalf("la ruta original debió quedar libre: %v", err)
	}
}

// Medias repasada: un estado con deudas y sin próximas no
// pierde las deudas al cargar.
func TestEstadoDebidasSinProximasNoSePierden(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	if err := os.WriteFile(ruta, []byte(`{"debidas":{"revision-corta":"2026-12-15T09:00:00Z"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), nil, ruta)
	estado := p.cargarEstado()
	if estado.Debidas["revision-corta"] == "" {
		t.Fatalf("la deuda se perdió: %+v", estado)
	}
}
