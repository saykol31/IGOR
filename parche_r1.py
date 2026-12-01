#!/usr/bin/env python3
# Parche R-1 — Blindaje: identidad y llave (plan_rebanadas_revision.md)
#
# 1) La identidad nace de la credencial: una llave por identidad
#    (Esequiel y Muse). Fuera la cabecera X-Igor-Quien y fuera el
#    defecto «esequiel»: sin identidad válida no hay petición.
# 2) El campo `aprobada` desaparece del cable (handlers, websocket,
#    PeticionEntrante). La aprobación vive solo en el registro,
#    concedida por Esequiel fuera de banda.
#
# Uso: python3 parche_r1.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script se detiene sin tocar nada más y lo dice.
import sys
from pathlib import Path

PARES = {
    "internal/core/config.go": [
        (
            """\t// La llave de la API no vive en config.json: llega por el entorno
\t// o por config.local.json, que está fuera del repositorio.
\tAPIKey string `json:"-"`""",
            """\t// Las llaves de la API no viven en config.json: llegan por el
\t// entorno o por config.local.json, que está fuera del
\t// repositorio. Hay una por identidad (R-1): la llave presentada
\t// dice quién llama; ninguna cabecera puede declararlo.
\tAPIKeyEsequiel string `json:"-"`
\tAPIKeyClaude   string `json:"-"`""",
        ),
        (
            """type configLocal struct {
\tAPIKey string `json:"api_key"`
}""",
            """type configLocal struct {
\tAPIKeyEsequiel string `json:"api_key_esequiel"`
\tAPIKeyClaude   string `json:"api_key_claude"`
}""",
        ),
        (
            """\t// La llave: primero el entorno, después el archivo local.
\tcfg.APIKey = os.Getenv("IGOR_API_KEY")
\tif cfg.APIKey == "" {
\t\tif crudoLocal, err := os.ReadFile(filepath.Join(baseDir, "config.local.json")); err == nil {
\t\t\tvar local configLocal
\t\t\tif err := json.Unmarshal(crudoLocal, &local); err == nil {
\t\t\t\tcfg.APIKey = local.APIKey
\t\t\t}
\t\t}
\t}""",
            """\t// Las llaves: primero el entorno, después el archivo local;
\t// cada identidad se resuelve por separado.
\tcfg.APIKeyEsequiel = os.Getenv("IGOR_API_KEY_ESEQUIEL")
\tcfg.APIKeyClaude = os.Getenv("IGOR_API_KEY_CLAUDE")
\tif cfg.APIKeyEsequiel == "" || cfg.APIKeyClaude == "" {
\t\tif crudoLocal, err := os.ReadFile(filepath.Join(baseDir, "config.local.json")); err == nil {
\t\t\tvar local configLocal
\t\t\tif err := json.Unmarshal(crudoLocal, &local); err == nil {
\t\t\t\tif cfg.APIKeyEsequiel == "" {
\t\t\t\t\tcfg.APIKeyEsequiel = local.APIKeyEsequiel
\t\t\t\t}
\t\t\t\tif cfg.APIKeyClaude == "" {
\t\t\t\t\tcfg.APIKeyClaude = local.APIKeyClaude
\t\t\t\t}
\t\t\t}
\t\t}
\t}""",
        ),
    ],
    "internal/api/auth.go": [
        (
            """import (
\t"crypto/subtle"
\t"net/http"
\t"strings"
)""",
            """import (
\t"context"
\t"crypto/subtle"
\t"net/http"
\t"strings"

\t"igor/internal/core"
)""",
        ),
        (
            """// quienDe lee la identidad declarada: esequiel o Muse. La llave
// autentica la petición; el quién elige el registro de permisos.
func quienDe(r *http.Request) string {
\tq := r.Header.Get("X-Igor-Quien")
\tif q == "esequiel" || q == "Muse" {
\t\treturn q
\t}
\treturn "esequiel" // el canal por defecto es el del señor de la casa
}""",
            """// claveContexto es la llave del contexto donde autenticar guarda
// la identidad demostrada por la llave presentada.
type claveContexto struct{}

// identidadDe devuelve el quién demostrado en autenticar. La
// identidad nace de la credencial, nunca de una cabecera que el
// cliente declare; sin identidad demostrada, el quién es el
// sistema: el defecto jamás es el señor de la casa.
func identidadDe(r *http.Request) string {
\tif id, ok := r.Context().Value(claveContexto{}).(identidad); ok && id.Quien != "" {
\t\treturn id.Quien
\t}
\treturn core.QuienSistema
}

// quienAutenticado resuelve la llave presentada contra las
// credenciales por identidad: cada quién tiene la suya y la llave
// presentada dice quién llama. Sin coincidencia no hay identidad.
func (s *Servidor) quienAutenticado(dada string) (string, bool) {
\tcoincide := func(llave string) bool {
\t\treturn llave != "" && subtle.ConstantTimeCompare([]byte(dada), []byte(llave)) == 1
\t}
\tswitch {
\tcase coincide(s.igor.Cfg.APIKeyEsequiel):
\t\treturn core.QuienEsequiel, true
\tcase coincide(s.igor.Cfg.APIKeyClaude):
\t\treturn core.QuienMuse, true
\t}
\treturn "", false
}""",
        ),
        (
            """// autenticar envuelve un manejador exigiendo la llave de la API.
// Sin llave configurada, la API se niega a servir rutas con
// llave: una puerta sin llave no se deja abierta por descuido.
func (s *Servidor) autenticar(next http.HandlerFunc) http.HandlerFunc {
\treturn func(w http.ResponseWriter, r *http.Request) {
\t\tif s.igor.Cfg.APIKey == "" {
\t\t\tescribirError(w, http.StatusServiceUnavailable, "la API no tiene llave configurada (IGOR_API_KEY o config.local.json)")
\t\t\treturn
\t\t}
\t\tdada := claveDe(r)
\t\tif subtle.ConstantTimeCompare([]byte(dada), []byte(s.igor.Cfg.APIKey)) != 1 {
\t\t\tescribirError(w, http.StatusUnauthorized, "llave no válida")
\t\t\treturn
\t\t}
\t\tnext(w, r)
\t}
}""",
            """// autenticar envuelve un manejador exigiendo una llave con
// identidad: la llave presentada fija el quién de la petición y
// viaja en el contexto. Sin ninguna llave configurada, la API se
// niega a servir: una puerta sin llave no se deja abierta por
// descuido. Lo no reconocido no hereda el canal de nadie: sin
// identidad válida no hay petición.
func (s *Servidor) autenticar(next http.HandlerFunc) http.HandlerFunc {
\treturn func(w http.ResponseWriter, r *http.Request) {
\t\tif s.igor.Cfg.APIKeyEsequiel == "" && s.igor.Cfg.APIKeyClaude == "" {
\t\t\tescribirError(w, http.StatusServiceUnavailable, "la API no tiene llaves configuradas (IGOR_API_KEY_ESEQUIEL e IGOR_API_KEY_CLAUDE, o config.local.json)")
\t\t\treturn
\t\t}
\t\tquien, ok := s.quienAutenticado(claveDe(r))
\t\tif !ok {
\t\t\tescribirError(w, http.StatusUnauthorized, "llave no válida")
\t\t\treturn
\t\t}
\t\tctx := context.WithValue(r.Context(), claveContexto{}, identidad{Quien: quien})
\t\tnext(w, r.WithContext(ctx))
\t}
}""",
        ),
    ],
    "internal/api/handlers.go": [
        (
            """\tvar entrada struct {
\t\tTexto    string `json:"texto"`
\t\tAprobada bool   `json:"aprobada"`
\t}""",
            """\tvar entrada struct {
\t\tTexto string `json:"texto"`
\t}""",
        ),
        (
            """\t\tQuien: quienDe(r), Canal: "api", Texto: entrada.Texto, Aprobada: entrada.Aprobada,""",
            """\t\tQuien: identidadDe(r), Canal: "api", Texto: entrada.Texto,""",
        ),
        (
            """\tvar entrada struct {
\t\tTitulo   string `json:"titulo"`
\t\tObjetivo string `json:"objetivo"`
\t\tAprobada bool   `json:"aprobada"`
\t}""",
            """\tvar entrada struct {
\t\tTitulo   string `json:"titulo"`
\t\tObjetivo string `json:"objetivo"`
\t}""",
        ),
        (
            """\t\t\tQuien: quienDe(r), Canal: "api",
\t\t\tObjetivo: plan.Objetivo, ConAprobacion: entrada.Aprobada,""",
            """\t\t\tQuien: identidadDe(r), Canal: "api",
\t\t\tObjetivo: plan.Objetivo,""",
        ),
        (
            """\tif quienDe(r) != core.QuienEsequiel {""",
            """\tif identidadDe(r) != core.QuienEsequiel {""",
        ),
    ],
    "internal/api/websocket.go": [
        (
            """\t\tvar entrada struct {
\t\t\tTexto    string `json:"texto"`
\t\t\tAprobada bool   `json:"aprobada"`
\t\t}""",
            """\t\tvar entrada struct {
\t\t\tTexto string `json:"texto"`
\t\t}""",
        ),
        (
            """\t\t\tQuien: quienDe(r), Canal: "telefono", Texto: entrada.Texto, Aprobada: entrada.Aprobada,""",
            """\t\t\tQuien: identidadDe(r), Canal: "telefono", Texto: entrada.Texto,""",
        ),
    ],
    "internal/communication/request.go": [
        (
            """// PeticionEntrante es lo que llega por cualquier canal (consola,
// teléfono, Muse) una vez autenticado: quién, por dónde y qué pide.
type PeticionEntrante struct {
\tID       string `json:"id"`
\tQuien    string `json:"quien"` // esequiel | Muse
\tCanal    string `json:"canal"` // consola | api | telefono
\tTexto    string `json:"texto"`
\tAprobada bool   `json:"aprobada"` // trae la aprobación de Esequiel para ejecutar
}""",
            """// PeticionEntrante es lo que llega por cualquier canal (consola,
// teléfono, Muse) una vez autenticado: quién, por dónde y qué
// pide. La aprobación NO viaja aquí (R-1): vive solo en el registro
// de aprobaciones, concedida por Esequiel fuera de banda; ningún
// cliente la declara en su propia petición.
type PeticionEntrante struct {
\tID    string `json:"id"`
\tQuien string `json:"quien"` // esequiel | Muse — lo fija la autenticación, no el cliente
\tCanal string `json:"canal"` // consola | api | telefono
\tTexto string `json:"texto"`
}""",
        ),
        (
            """\treturn core.Peticion{
\t\tID: p.ID, Quien: quien, Canal: canal,
\t\tObjetivo: p.Texto, ConAprobacion: p.Aprobada,
\t}""",
            """\treturn core.Peticion{
\t\tID: p.ID, Quien: quien, Canal: canal,
\t\tObjetivo: p.Texto,
\t}""",
        ),
    ],
    "internal/contrato/peticion.go": [
        (
            """\tConAprobacion bool   // la petición ya trae la aprobación de Esequiel para ejecutar""",
            """\tConAprobacion bool   // aprobación de Esequiel nacida dentro del proceso: jamás llega por la red (R-1)""",
        ),
    ],
    "config.json": [
        (
            """o en la variable IGOR_API_KEY.\"""",
            """o en las variables IGOR_API_KEY_ESEQUIEL e IGOR_API_KEY_CLAUDE (una llave por identidad, R-1).\"""",
        ),
    ],
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            print(f"ok    {ruta_rel} par {i}")
        if fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-1 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
