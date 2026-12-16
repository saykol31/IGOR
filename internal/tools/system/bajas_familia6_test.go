package system

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Familia 6: guest/guest_nice ya están contados dentro de
// user/nice en /proc/stat; sumarlos otra vez dobla ese tiempo
// en el total y rebaja el uso medido.
func TestBajasCPUGuestNoDoble(t *testing.T) {
	// user nice system idle iowait irq softirq steal guest guest_nice
	ocioso, total, err := parsearStat("cpu  100 50 50 800 0 0 0 0 40 10\ncpu0 1 1 1 1 1 1 1 1 1 1\n")
	if err != nil {
		t.Fatal(err)
	}
	if total != 1000 || ocioso != 800 {
		t.Fatalf("guest contado dos veces: ocioso=%d total=%d", ocioso, total)
	}
	if _, _, err := parsearStat("cpu  1 2 3\n"); err == nil {
		t.Fatal("línea cpu sin idle/iowait aceptada: saldría 100% inventado")
	}
	if _, _, err := parsearStat("sin cpu aquí\n"); err == nil {
		t.Fatal("sin línea cpu debe ser error, no cero medido")
	}
}

// Familia 6: ventana sin ticks no es 0% medido; es no medido.
func TestBajasCPUVentanaSinTicks(t *testing.T) {
	if _, err := calcularUsoCPU(800, 1000, 800, 1000); err == nil {
		t.Fatal("dt=0 devolvió un porcentaje inventado")
	}
	if pct, err := calcularUsoCPU(800, 1000, 900, 1200); err != nil || pct != 50 {
		t.Fatalf("uso normal: %v %v", pct, err)
	}
	if _, err := calcularUsoCPU(800, 1000, 700, 1200); err == nil {
		t.Fatal("contador que retrocede aceptado")
	}
}

// Familia 6: sin MemAvailable no es RAM al 100%; es desconocido.
func TestBajasRAMSinMemAvailable(t *testing.T) {
	if _, err := parsearMeminfo("MemTotal: 1000 kB\nMemFree: 100 kB\n"); err == nil {
		t.Fatal("sin MemAvailable se inventó el porcentaje")
	}
	m, err := parsearMeminfo("MemTotal: 1000 kB\nMemAvailable: 250 kB\nBasura: xyz kB\n")
	if err != nil || m.UsadaPct != 75 || m.TotalKB != 1000 || m.DisponibleKB != 250 {
		t.Fatalf("meminfo normal: %+v %v", m, err)
	}
	if _, err := parsearMeminfo("MemTotal: xyz kB\nMemAvailable: 1 kB\n"); err == nil {
		t.Fatal("MemTotal ilegible aceptado como cero")
	}
	if _, err := parsearMeminfo("MemTotal: 100 kB\nMemAvailable: 200 kB\n"); err == nil {
		t.Fatal("disponible mayor que total aceptado: porcentaje negativo")
	}
}

// Familia 6: uptime/loadavg ilegibles no son cero medido, y el
// texto no trunca a días y horas perdiendo los minutos.
func TestBajasUptimeIlegibleYFormato(t *testing.T) {
	if _, err := parsearUptime("basura 1.0\n"); err == nil {
		t.Fatal("uptime ilegible aceptado como 0 segundos")
	}
	if _, err := parsearLoadavg("0.10 0.20\n"); err == nil {
		t.Fatal("loadavg incompleta aceptada con ceros inventados")
	}
	casos := map[float64]string{
		45:                      "45 segundos",
		3600 + 60:               "1 hora y 1 minuto",
		2*86400 + 3*3600 + 4*60: "2 días, 3 horas y 4 minutos",
		59 * 60:                 "59 minutos",
	}
	for seg, esperado := range casos {
		if got := formatearEncendido(seg); got != esperado {
			t.Errorf("formatearEncendido(%v) = %q, esperaba %q", seg, got, esperado)
		}
	}
}

// Familia 6: temperaturas sin truncar a entero, zonas con el
// mismo tipo no se pisan, la ilegible se declara y el texto
// sale en orden fijo, no en orden de mapa.
func TestBajasTemperaturas(t *testing.T) {
	dir := t.TempDir()
	zonas := map[string][2]string{
		"thermal_zone0": {"acpitz", "45900"},
		"thermal_zone1": {"acpitz", "50100"},
		"thermal_zone2": {"x86_pkg_temp", "62000"},
		"thermal_zone3": {"roto", "no-es-numero"},
	}
	for zona, tipoTemp := range zonas {
		if err := os.MkdirAll(filepath.Join(dir, zona), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, zona, "type"), []byte(tipoTemp[0]+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, zona, "temp"), []byte(tipoTemp[1]+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	temps, ilegibles, err := temperaturasEn(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(temps) != 3 {
		t.Fatalf("zonas del mismo tipo se pisaron: %v", temps)
	}
	if temps["acpitz"] != 45.9 {
		t.Fatalf("temperatura truncada: %v", temps)
	}
	if len(ilegibles) != 1 || ilegibles[0] != "thermal_zone3" {
		t.Fatalf("zona ilegible no declarada: %v", ilegibles)
	}
	texto := formatearTemperaturas(temps)
	if !strings.HasPrefix(texto, "acpitz: 45.9 °C; acpitz (thermal_zone1): 50.1 °C; x86_pkg_temp: 62.0 °C") {
		t.Fatalf("texto desordenado o truncado: %q", texto)
	}
}
