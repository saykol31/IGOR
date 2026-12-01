#!/usr/bin/env python3
# Parche R-4 — Fiabilidad: SMART contra los discos reales
# (plan_rebanadas_revision.md). Se aplica DESPUÉS de parche_r3.py.
#
# El fallo: salidaSmartctl declaraba `power_on_time` como int y
# smartctl lo devuelve como OBJETO {hours, minutes} — verificado
# en campo contra los dos discos de la Legion (SN7100 NVMe:
# {"hours": 44}; WD40EMRX ATA/SAT: {"hours": 17745}). El int
# hacía fallar TODA la decodificación: SMART siempre «ilegible».
#
# 1) Tipo horasSmartctl con UnmarshalJSON que tolera el objeto
#    actual y el número pelado de las versiones viejas.
# 2) Respaldo NVMe: si no hay power_on_time arriba, las horas
#    salen de power_on_hours del registro de salud NVMe.
# 3) La decodificación se separa de la llamada (decodificarSMART)
#    para probarla contra salidas reales.
# 4) smart_test.go (nuevo): las formas reales de ambos discos.
#
# Uso: python3 parche_r4.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/tools/storage/smart.go": [
        (
            """// salidaSmartctl es la parte del JSON de smartctl que Igor lee.""",
            """// horasSmartctl es el power_on_time de smartctl tal como sale
// de los discos reales (R-4): un OBJETO {hours, minutes} en las
// versiones actuales — verificado contra el SN7100 y el
// WD40EMRX de la Legion — y un número pelado en las viejas. Se
// toleran las dos formas; lo que Igor guarda es el número de
// horas.
type horasSmartctl struct {
\tHoras int
}

// UnmarshalJSON acepta el objeto y el número.
func (h *horasSmartctl) UnmarshalJSON(crudo []byte) error {
\tvar objeto struct {
\t\tHours int `json:"hours"`
\t}
\tif err := json.Unmarshal(crudo, &objeto); err == nil {
\t\th.Horas = objeto.Hours
\t\treturn nil
\t}
\tvar numero int
\tif err := json.Unmarshal(crudo, &numero); err != nil {
\t\treturn err
\t}
\th.Horas = numero
\treturn nil
}

// salidaSmartctl es la parte del JSON de smartctl que Igor lee.""",
        ),
        (
            """\tHorasEncendido int `json:"power_on_time"`""",
            """\tHorasEncendido horasSmartctl `json:"power_on_time"`""",
        ),
        (
            """\tSaludNVMe struct {
\t\tPctUsado      int `json:"percentage_used"`
\t\tRepuestosDisp int `json:"available_spare"`
\t} `json:"nvme_smart_health_information_log"`""",
            """\tSaludNVMe struct {
\t\tPctUsado      int `json:"percentage_used"`
\t\tRepuestosDisp int `json:"available_spare"`
\t\tPowerOnHours  int `json:"power_on_hours"`
\t} `json:"nvme_smart_health_information_log"`""",
        ),
        (
            """\tvar s salidaSmartctl
\tif err := json.Unmarshal(salida, &s); err != nil {
\t\td.ErrorDisponible = "respuesta de smartctl ilegible"
\t\treturn d, nil
\t}
\td.Modelo = s.Modelo
\tif d.Modelo == "" {
\t\td.Modelo = s.Familia
\t}
\tif s.SmartStatus.Passed {
\t\td.Salud = "PASSED"
\t} else {
\t\td.Salud = "FAILED"
\t}
\td.TemperaturaC = s.Temperatura.Actual
\td.HorasEncendido = s.HorasEncendido
\tfor _, a := range s.TablaATA.Atributos {
\t\tswitch a.ID {
\t\tcase 5: // Reallocated_Sector_Ct
\t\t\td.SectoresReasignados = a.Crudo.Valor
\t\tcase 197: // Current_Pending_Sector
\t\t\td.SectoresPendientes = a.Crudo.Valor
\t\t}
\t}
\treturn d, nil
}""",
            """\tdecodificarSMART(salida, &d)
\treturn d, nil
}

// decodificarSMART vuelca la salida JSON de smartctl en los datos
// de la instantánea. Vive separada de la llamada para poder
// probarla contra salidas reales capturadas de los discos (R-4).
func decodificarSMART(salida []byte, d *contrato.DatosSMART) {
\tvar s salidaSmartctl
\tif err := json.Unmarshal(salida, &s); err != nil {
\t\td.ErrorDisponible = "respuesta de smartctl ilegible"
\t\treturn
\t}
\td.Modelo = s.Modelo
\tif d.Modelo == "" {
\t\td.Modelo = s.Familia
\t}
\tif s.SmartStatus.Passed {
\t\td.Salud = "PASSED"
\t} else {
\t\td.Salud = "FAILED"
\t}
\td.TemperaturaC = s.Temperatura.Actual
\td.HorasEncendido = s.HorasEncendido.Horas
\tif d.HorasEncendido == 0 {
\t\t// NVMe sin power_on_time arriba: su registro de salud
\t\t// trae las horas como número pelado.
\t\td.HorasEncendido = s.SaludNVMe.PowerOnHours
\t}
\tfor _, a := range s.TablaATA.Atributos {
\t\tswitch a.ID {
\t\tcase 5: // Reallocated_Sector_Ct
\t\t\td.SectoresReasignados = a.Crudo.Valor
\t\tcase 197: // Current_Pending_Sector
\t\t\td.SectoresPendientes = a.Crudo.Valor
\t\t}
\t}
}""",
        ),
    ],
}

NUEVOS = {
    "internal/tools/storage/smart_test.go": '''package storage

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
	if d.HorasEncendido != 17745 || d.TemperaturaC != 38 || d.Salud != "PASSED" || d.Modelo != "WDC WD40EMRX-82UZ0N0" {
		t.Fatalf("datos ATA mal volcados: %+v", d)
	}

	d = contrato.DatosSMART{}
	decodificarSMART([]byte(muestraNVMe), &d)
	if d.ErrorDisponible != "" {
		t.Fatalf("la salida NVMe real debe decodificar: %s", d.ErrorDisponible)
	}
	if d.HorasEncendido != 44 || d.TemperaturaC != 35 || d.Salud != "PASSED" {
		t.Fatalf("datos NVMe mal volcados: %+v", d)
	}
}

// R-4: la forma vieja (número pelado) también se tolera.
func TestDecodificarSMARTNumeroPelado(t *testing.T) {
	var d contrato.DatosSMART
	decodificarSMART([]byte(`{"smart_status": {"passed": true}, "power_on_time": 1234}`), &d)
	if d.HorasEncendido != 1234 {
		t.Fatalf("el número pelado debe dar sus horas: %+v", d)
	}
}
''',
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        tocado = False
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            tocado = True
            print(f"ok    {ruta_rel} par {i}")
        if tocado and fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    for ruta_rel, contenido in NUEVOS.items():
        ruta = raiz / ruta_rel
        if ruta.exists():
            if ruta.read_text(encoding="utf-8") == contenido:
                print(f"ok    {ruta_rel} (nuevo, ya estaba idéntico)")
            else:
                print(f"FALLO {ruta_rel}: ya existe con otro contenido")
                fallos += 1
        else:
            ruta.write_text(contenido, encoding="utf-8")
            print(f"ok    {ruta_rel} (nuevo, creado)")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-4 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
