package scheduler

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Bajas familia 9: apartar un estado corrupto no debe pisar
// el apartado anterior — cada corrupto conserva su evidencia.
func TestCorruptoNoPisaApartadoAnterior(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	if err := os.WriteFile(ruta+".corrupto", []byte("apartado viejo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ruta, []byte("{corrupto nuevo"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), &bitacoraFalsa{}, ruta)
	p.cargarEstado()
	viejo, err := os.ReadFile(ruta + ".corrupto")
	if err != nil || string(viejo) != "apartado viejo" {
		t.Fatalf("el apartado anterior fue pisado: %q, %v", viejo, err)
	}
	// El corrupto nuevo quedó apartado en alguna parte, intacto.
	entradas, err := os.ReadDir(filepath.Dir(ruta))
	if err != nil {
		t.Fatal(err)
	}
	hallado := false
	for _, e := range entradas {
		if e.Name() == filepath.Base(ruta) || e.Name() == filepath.Base(ruta)+".corrupto" {
			continue
		}
		crudo, err := os.ReadFile(filepath.Join(filepath.Dir(ruta), e.Name()))
		if err == nil && strings.Contains(string(crudo), "corrupto nuevo") {
			hallado = true
		}
	}
	if !hallado {
		t.Fatal("el corrupto nuevo no quedó apartado intacto")
	}
}

// Bajas familia 9: una vigilia con periodo no positivo no
// encola — sin esto disparaba en cada tic, cada minuto.
func TestPeriodoNoPositivoNoEncola(t *testing.T) {
	for _, periodo := range []time.Duration{0, -time.Hour} {
		cola, almacen := colaDeVigilias(t)
		vigilias := []Vigilia{{Nombre: "rota", Periodo: periodo, TituloTrabajo: "Revisión de la casa"}}
		p := NuevoPlanificador(cola, vigilias, &bitacoraFalsa{})
		ahora := time.Now()
		proximas := []time.Time{ahora.Add(-time.Hour)}
		p.disparar(context.Background(), vigilias[0], proximas, map[string]string{}, 0, ahora)
		if n := pendientes(t, almacen); n != 0 {
			t.Fatalf("periodo %v: encoló %d trabajos, no debía encolar ninguno", periodo, n)
		}
	}
}

// Bajas familia 9: dos vigilias con el mismo nombre no
// comparten estado — manda la primera y la duplicada no
// dispara ni pisa el calendario de la primera.
func TestNombreDuplicadoNoComparteEstado(t *testing.T) {
	cola, almacen := colaDeVigilias(t)
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	vigilias := []Vigilia{
		{Nombre: "misma", Periodo: 5 * 24 * time.Hour, TituloTrabajo: "Revisión de la casa"},
		{Nombre: "misma", Periodo: 30 * 24 * time.Hour, TituloTrabajo: "Revisión de la casa"},
	}
	p := NuevoPlanificadorConEstado(cola, vigilias, &bitacoraFalsa{}, ruta)
	primera := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	segunda := time.Date(2027, 1, 20, 9, 0, 0, 0, time.UTC)
	if err := p.guardarEstado([]time.Time{primera, segunda}, map[string]string{}); err != nil {
		t.Fatal(err)
	}
	estado := p.cargarEstado()
	if estado.Proximas["misma"] != primera.UTC().Format(time.RFC3339) {
		t.Fatalf("la duplicada pisó el calendario de la primera: %v", estado.Proximas)
	}
	ahora := time.Now()
	proximas := []time.Time{ahora.Add(24 * time.Hour), ahora.Add(-time.Hour)}
	p.disparar(context.Background(), vigilias[1], proximas, map[string]string{}, 1, ahora)
	if n := pendientes(t, almacen); n != 0 {
		t.Fatalf("la vigilia duplicada disparó: %d pendientes", n)
	}
}

// Bajas familia 9: una próxima imposiblemente futura (año
// 2999) no duerme la vigilia en silencio — se acota a un
// periodo desde ahora y se avisa por bitácora.
func TestProximaMuyFuturaSeAcotaYAvisa(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "vigilias.json")
	if err := os.WriteFile(ruta, []byte(`{"proximas":{"revision-corta":"2999-01-01T00:00:00Z"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	bit := &bitacoraFalsa{}
	p := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), bit, ruta)
	antes := time.Now()
	estado := p.cargarEstado()
	proxima, err := time.Parse(time.RFC3339, estado.Proximas["revision-corta"])
	if err != nil {
		t.Fatalf("próxima ilegible tras cargar: %v", estado.Proximas)
	}
	techo := antes.Add(5*24*time.Hour + time.Minute)
	if proxima.After(techo) {
		t.Fatalf("la próxima del 2999 no se acotó: %v (techo %v)", proxima, techo)
	}
	if len(bit.errores) == 0 {
		t.Fatal("la próxima imposible debió avisarse por bitácora")
	}
}
