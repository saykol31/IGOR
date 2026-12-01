#!/usr/bin/env python3
# Parche smart — sin veredicto no hay FAILED.
# Se aplica DESPUÉS de known_hosts.py (sobre b2d0c1a).
#
# Defecto cazado por la primera corrida (2026-12-01): en la MSI,
# Igor corre sin privilegios y smartctl devuelve un JSON SIN el
# bloque smart_status. El decodificador leía ese bloque como un
# struct con valor: la ausencia era indistinguible de un
# «passed: false», y los tres discos de la MSI salieron como
# «FAILED, 0 °C, 0 h» sin estar enfermos — un disco ilegible
# disfrazado de disco muerto.
#
# El arreglo: el bloque pasa a ser un puntero. Si no viene, no
# hay veredicto: la salud se queda en «desconocida» (su valor de
# nacimiento) y el hueco se declara en ErrorDisponible, como
# todos los demás huecos de esta herramienta. En la Legion el
# recolector corre como root y el bloque sí viene: las
# instantáneas no cambian.
#
# Uso: python3 smart.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/tools/storage/smart.go": [
        (
            """\tModelo      string `json:"model_name"`
\tFamilia     string `json:"model_family"`
\tSmartStatus struct {
\t\tPassed bool `json:"passed"`
\t} `json:"smart_status"`""",
            """\tModelo  string `json:"model_name"`
\tFamilia string `json:"model_family"`
\t// Puntero a propósito: si el bloque no viene en la salida
\t// (smartctl sin privilegios para abrir el disco), es nil y
\t// NO hay veredicto — distinto de un veredicto malo.
\tSmartStatus *struct {
\t\tPassed bool `json:"passed"`
\t} `json:"smart_status"`""",
        ),
        (
            """\tif s.SmartStatus.Passed {
\t\td.Salud = "PASSED"
\t} else {
\t\td.Salud = "FAILED"
\t}""",
            """\tif s.SmartStatus == nil {
\t\t// Sin bloque de salud no hay veredicto: la salud se
\t\t// queda en «desconocida» y el hueco se declara. Antes
\t\t// este caso salía como FAILED, y un disco ilegible se
\t\t// disfrazaba de disco muerto (primera corrida).
\t\td.ErrorDisponible = "smartctl no trajo veredicto de salud"
\t} else if s.SmartStatus.Passed {
\t\td.Salud = "PASSED"
\t} else {
\t\td.Salud = "FAILED"
\t}""",
        ),
    ],
    "internal/tools/storage/smart_test.go": [
        (
            """// R-4: la forma vieja (número pelado) también se tolera.
func TestDecodificarSMARTNumeroPelado(t *testing.T) {
\tvar d contrato.DatosSMART
\tdecodificarSMART([]byte(`{"smart_status": {"passed": true}, "power_on_time": 1234}`), &d)
\tif d.HorasEncendido != 1234 {
\t\tt.Fatalf("el número pelado debe dar sus horas: %+v", d)
\t}
}""",
            """// R-4: la forma vieja (número pelado) también se tolera.
func TestDecodificarSMARTNumeroPelado(t *testing.T) {
\tvar d contrato.DatosSMART
\tdecodificarSMART([]byte(`{"smart_status": {"passed": true}, "power_on_time": 1234}`), &d)
\tif d.HorasEncendido != 1234 {
\t\tt.Fatalf("el número pelado debe dar sus horas: %+v", d)
\t}
}

// La forma sin privilegios (primera corrida, 2026-12-01):
// smartctl responde pero sin el bloque smart_status. Sin
// veredicto no hay FAILED: la salud se queda desconocida y el
// hueco se declara.
func TestDecodificarSMARTSinVeredicto(t *testing.T) {
\td := contrato.DatosSMART{Dispositivo: "/dev/sda", Salud: "desconocida"}
\tdecodificarSMART([]byte(`{"json_format_version": [1, 0], "smartctl": {"version": [7, 4]}}`), &d)
\tif d.Salud != "desconocida" {
\t\tt.Fatalf("sin bloque de salud no hay FAILED: %+v", d)
\t}
\tif d.ErrorDisponible == "" {
\t\tt.Fatalf("el hueco debe declararse: %+v", d)
\t}
}""",
        ),
    ],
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
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nsmart aplicado: sin veredicto no hay FAILED.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
