package storage

import (
	"testing"

	"igor/internal/contrato"
)

// R-4: las muestras reproducen la FORMA REAL de smartctl en los
// discos de la Legion (capturadas el 2026-12-01): power_on_time
// como objeto {hours}, no como número. Con la forma vieja del
// código (int), ambas decodificaciones fallaban enteras.
const muestraATA = `{
	"model_name": "WDC WD40EMRX-82UZ0N0",
	"smart_status": {"passed": true},
	"temperature": {"current": 38},
	"power_on_time": {"hours": 17745},
	"ata_smart_attributes": {"table": [
		{"id": 5, "name": "Reallocated_Sector_Ct", "raw": {"value": 0}},
		{"id": 197, "name": "Current_Pending_Sector", "raw": {"value": 0}}
	]}
}`

const muestraNVMe = `{
	"model_name": "WD_BLACK SN7100 1TB",
	"smart_status": {"passed": true},
	"temperature": {"current": 35},
	"power_on_time": {"hours": 44},
	"nvme_smart_health_information_log": {"percentage_used": 0, "available_spare": 100, "power_on_hours": 44}
}`

func TestDecodificarSMARTReal(t *testing.T) {
	var d contrato.DatosSMART
	decodificarSMART([]byte(muestraATA), &d)
	if d.ErrorDisponible != "" {
		t.Fatalf("la salida ATA real debe decodificar: %s", d.ErrorDisponible)
	}
	if d.HorasEncendido == nil || *d.HorasEncendido != 17745 || d.TemperaturaC == nil || *d.TemperaturaC != 38 || d.Salud != "PASSED" || d.Modelo != "WDC WD40EMRX-82UZ0N0" {
		t.Fatalf("datos ATA mal volcados: %+v", d)
	}

	d = contrato.DatosSMART{}
	decodificarSMART([]byte(muestraNVMe), &d)
	if d.ErrorDisponible != "" {
		t.Fatalf("la salida NVMe real debe decodificar: %s", d.ErrorDisponible)
	}
	if d.HorasEncendido == nil || *d.HorasEncendido != 44 || d.TemperaturaC == nil || *d.TemperaturaC != 35 || d.Salud != "PASSED" {
		t.Fatalf("datos NVMe mal volcados: %+v", d)
	}
}

// R-4: la forma vieja (número pelado) también se tolera.
func TestDecodificarSMARTNumeroPelado(t *testing.T) {
	var d contrato.DatosSMART
	decodificarSMART([]byte(`{"smart_status": {"passed": true}, "power_on_time": 1234}`), &d)
	if d.HorasEncendido == nil || *d.HorasEncendido != 1234 {
		t.Fatalf("el número pelado debe dar sus horas: %+v", d)
	}
}

// La forma sin privilegios (primera corrida, 2026-12-01):
// smartctl responde pero sin el bloque smart_status. Sin
// veredicto no hay FAILED: la salud se queda desconocida y el
// hueco se declara.
func TestDecodificarSMARTSinVeredicto(t *testing.T) {
	d := contrato.DatosSMART{Dispositivo: "/dev/sda", Salud: "desconocida"}
	decodificarSMART([]byte(`{"json_format_version": [1, 0], "smartctl": {"version": [7, 4]}}`), &d)
	if d.Salud != "desconocida" {
		t.Fatalf("sin bloque de salud no hay FAILED: %+v", d)
	}
	if d.ErrorDisponible == "" {
		t.Fatalf("el hueco debe declararse: %+v", d)
	}
}
