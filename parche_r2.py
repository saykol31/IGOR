#!/usr/bin/env python3
# Parche R-2 — Blindaje: aprobaciones de un solo uso
# (plan_rebanadas_revision.md). Se aplica DESPUÉS de parche_r1.py.
#
# 1) security/approvals.go: la clave de acción casa EXACTA
#    (predicado `casa` compartido): si la aprobación trae clave, la
#    llamada debe traer la misma; sin clave no casa con con-clave.
#    Consumir comprueba y marca en la misma operación atómica.
# 2) security/security.go: la puerta, al autorizar una acción
#    destructiva, CONSUME la aprobación. Una aprobación = una
#    ejecución.
# 3) planner/executor.go: la verificación (VerificarCon) pasa por
#    la puerta y solo puede ser herramienta de LECTURA, comprobado
#    en el ejecutor, no en un comentario.
# 4) security/security_test.go: dos pruebas nuevas de la R-2.
#
# Uso: python3 parche_r2.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/security/approvals.go": [
        (
            """// Vigente dice si existe una aprobación sin consumir y sin caducar
// para esa herramienta (y esa clave de acción, si se dio al conceder).
func (a *Aprobaciones) Vigente(herramienta, claveAccion string) bool {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tahora := time.Now()
\tfor _, s := range a.solicitudes {
\t\tif s.Herramienta != herramienta || s.Consumida || ahora.After(s.Expira) {
\t\t\tcontinue
\t\t}
\t\tif s.ClaveAccion != "" && claveAccion != "" && s.ClaveAccion != claveAccion {
\t\t\tcontinue
\t\t}
\t\treturn true
\t}
\treturn false
}""",
            """// casa dice si esta solicitud sirve para la llamada: misma
// herramienta, sin consumir, sin caducar, y la clave de acción
// EXACTA (R-2): si la aprobación trae clave, la llamada debe
// traer la misma; una llamada sin clave no casa nunca con una
// aprobación con clave, ni al revés.
func (s *Solicitud) casa(herramienta, claveAccion string, ahora time.Time) bool {
\tif s.Herramienta != herramienta || s.Consumida || ahora.After(s.Expira) {
\t\treturn false
\t}
\treturn s.ClaveAccion == claveAccion
}

// Vigente dice si existe una aprobación sin consumir y sin caducar
// para esa herramienta y esa clave de acción exacta.
func (a *Aprobaciones) Vigente(herramienta, claveAccion string) bool {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tahora := time.Now()
\tfor _, s := range a.solicitudes {
\t\tif s.casa(herramienta, claveAccion, ahora) {
\t\t\treturn true
\t\t}
\t}
\treturn false
}""",
        ),
        (
            """// Consumir marca como usada la aprobación vigente de una acción:
// una aprobación sirve para la acción aprobada, no para la familia.
func (a *Aprobaciones) Consumir(herramienta, claveAccion string) bool {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tahora := time.Now()
\tfor _, s := range a.solicitudes {
\t\tif s.Herramienta != herramienta || s.Consumida || ahora.After(s.Expira) {
\t\t\tcontinue
\t\t}
\t\tif s.ClaveAccion != "" && claveAccion != "" && s.ClaveAccion != claveAccion {
\t\t\tcontinue
\t\t}
\t\ts.Consumida = true
\t\treturn true
\t}
\treturn false
}""",
            """// Consumir marca como usada la aprobación que casa con la
// acción, en la misma operación atómica en que la encuentra:
// comprobar y consumir son un solo acto bajo el mismo cerrojo, y
// una aprobación sirve para UNA ejecución de la acción aprobada,
// no para la familia (R-2).
func (a *Aprobaciones) Consumir(herramienta, claveAccion string) bool {
\ta.mu.Lock()
\tdefer a.mu.Unlock()
\tahora := time.Now()
\tfor _, s := range a.solicitudes {
\t\tif s.casa(herramienta, claveAccion, ahora) {
\t\t\ts.Consumida = true
\t\t\treturn true
\t\t}
\t}
\treturn false
}""",
        ),
    ],
    "internal/security/security.go": [
        (
            """//   - Destructivo: además, debe existir una aprobación expresa
//     registrada para esa herramienta (y su clave de acción, si
//     la política la exige).""",
            """//   - Destructivo: además, debe existir una aprobación expresa
//     registrada para esa herramienta y esa clave de acción
//     exacta; al autorizar, la puerta la CONSUME (R-2): una
//     aprobación, una ejecución.""",
        ),
        (
            """\tcase nivel == tools.PermisoDestructivo && !p.aprobadas.Vigente(h.Nombre(), claveAccion):""",
            """\tcase nivel == tools.PermisoDestructivo && !p.aprobadas.Consumir(h.Nombre(), claveAccion):""",
        ),
    ],
    "internal/planner/executor.go": [
        (
            """\t\t// Verificación: si el paso declara una comprobación, corre
\t\t// como lectura y su éxito es el sello del paso.
\t\trp.Verificado = true
\t\tif paso.VerificarCon != "" {
\t\t\tverif, vok := e.registro.Obtener(paso.VerificarCon)
\t\t\tif !vok {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "verificación desconocida: " + paso.VerificarCon
\t\t\t} else if _, verr := verif.Ejecutar(ctx, paso.VerificarArgs); verr != nil {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "la verificación falló: " + verr.Error()
\t\t\t}
\t\t}""",
            """\t\t// Verificación: si el paso declara una comprobación, esta
\t\t// pasa por la puerta como cualquier llamada y solo puede
\t\t// ser una herramienta de LECTURA, comprobado aquí y no en
\t\t// un comentario (R-2): una «verificación» que escriba o
\t\t// destruya no verifica, ejecuta por la puerta de atrás.
\t\trp.Verificado = true
\t\tif paso.VerificarCon != "" {
\t\t\tverif, vok := e.registro.Obtener(paso.VerificarCon)
\t\t\tif !vok {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "verificación desconocida: " + paso.VerificarCon
\t\t\t} else if verif.Permiso() != tools.PermisoLectura {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
\t\t\t} else if v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "la verificación no pasó la puerta: " + v.Motivo
\t\t\t} else if _, verr := verif.Ejecutar(ctx, paso.VerificarArgs); verr != nil {
\t\t\t\trp.Verificado = false
\t\t\t\trp.Error = "la verificación falló: " + verr.Error()
\t\t\t}
\t\t}""",
        ),
    ],
    "internal/security/security_test.go": [
        (
            """\tif v := p.Autorizar(pet, h, "cmd-2"); v.Permitido {
\t\tt.Fatal("la aprobación es para una acción, no para la familia")
\t}
}""",
            """\tif v := p.Autorizar(pet, h, "cmd-2"); v.Permitido {
\t\tt.Fatal("la aprobación es para una acción, no para la familia")
\t}
}

// R-2: autorizar una acción destructiva consume su aprobación;
// la misma aprobación no autoriza una segunda ejecución.
func TestDestructivoConsumeLaAprobacion(t *testing.T) {
\tap := NuevasAprobaciones()
\tp := NuevaPuerta(PoliticaDeLaCasa(), ap)
\th := herramientaDePrueba(tools.PermisoDestructivo)
\tpet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
\tap.Conceder("prueba.herramienta", "cmd-1", "una sola vez")
\tif v := p.Autorizar(pet, h, "cmd-1"); !v.Permitido {
\t\tt.Fatal("la primera ejecución con aprobación expresa debe pasar")
\t}
\tif v := p.Autorizar(pet, h, "cmd-1"); v.Permitido {
\t\tt.Fatal("la aprobación ya se consumió: la segunda ejecución no debe pasar")
\t}
}

// R-2: la clave de acción es exacta — una llamada sin clave no
// casa nunca con una aprobación concedida con clave.
func TestClaveEstrictaSinClaveNoCasa(t *testing.T) {
\tap := NuevasAprobaciones()
\tp := NuevaPuerta(PoliticaDeLaCasa(), ap)
\th := herramientaDePrueba(tools.PermisoDestructivo)
\tpet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
\tap.Conceder("prueba.herramienta", "cmd-1", "con clave")
\tif v := p.Autorizar(pet, h, ""); v.Permitido {
\t\tt.Fatal("sin clave no se casa con una aprobación con clave")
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
    print("\nR-2 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
