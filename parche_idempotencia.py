#!/usr/bin/env python3
# Parche S-05 COMPLETO — Idempotencia y reconciliación
# Fallo de Esequiel (2026-12-02 19:26): «no parcial no es
# suficiente, corta la idempotencia». La corrección entera de
# su hermana para S-05, contra el repo en 8832f05:
#
#   1. Identificador idempotente por operación: HuellaPaso —
#      la huella canónica (SHA-256) de la llamada: herramienta,
#      clave real (S-02) y argumentos en forma canónica, más
#      la verificación declarada. Dos llamadas con la misma
#      huella son la misma operación.
#   2. Estados persistentes por paso (tabla task_steps): cada
#      paso anota su INICIO antes de tocar el mundo y su
#      CIERRE solo tras quedar verificado. El contador
#      pasos_hechos se deriva de los cierres, en la misma
#      escritura.
#   3. Reconciliación antes de repetir: al recuperar, un paso
#      «iniciado» no se repite a ciegas — su verificación dice
#      si el efecto ya ocurrió (se cierra sin repetir), si no
#      ocurrió (se ejecuta) o si no se puede saber (el plan se
#      detiene, a fallo de Esequiel). Una huella distinta en el
#      mismo índice detiene el plan: el plan cambió tras el
#      corte. Las lecturas no dejan efecto: repetirlas es su
#      reconciliación.
#
# El diario viejo por contador (yaHechos + func) desaparece:
# lo sustituye la interfaz DiarioPasos, que el trabajador ata
# a la tarea en curso. Sin diario (planes de conversación) el
# ejecutor corre como siempre.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_idempotencia.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "planner" / "executor.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/memory/schema.sql": [
        (
            """-- El buscador de la casa: texto completo sobre mensajes, hechos y documentos.
""",
            """-- El diario por paso de cada tarea (S-05 completo): cada
-- operación deja su huella idempotente, su inicio ANTES de
-- tocar el mundo y su cierre solo tras quedar verificada. Un
-- paso que un corte deja en «iniciado» se reconcilia por su
-- verificación antes de repetirse — o no se repite.
CREATE TABLE IF NOT EXISTS task_steps (
    task_id    INTEGER NOT NULL,
    idx        INTEGER NOT NULL,
    huella     TEXT NOT NULL,
    estado     TEXT NOT NULL,
    verificado INTEGER NOT NULL DEFAULT 0,
    iniciado   TEXT NOT NULL,
    terminado  TEXT,
    PRIMARY KEY (task_id, idx)
);

-- El buscador de la casa: texto completo sobre mensajes, hechos y documentos.
""",
        ),
    ],
    "internal/planner/executor.go": [
        (
            """import (
\t"context"
\t"fmt"
\t"strings"

\t"igor/internal/contrato"
\t"igor/internal/memory"
\t"igor/internal/security"
\t"igor/internal/tools"
)
""",
            """import (
\t"context"
\t"crypto/sha256"
\t"encoding/hex"
\t"encoding/json"
\t"fmt"
\t"strings"

\t"igor/internal/contrato"
\t"igor/internal/memory"
\t"igor/internal/security"
\t"igor/internal/tools"
)
""",
        ),
        (
            """// Ejecutar corre el plan dentro de la petición dada.
func (e *Ejecutor) Ejecutar(ctx context.Context, pet contrato.Peticion, plan TareaPlan) Informe {
\treturn e.EjecutarConDiario(ctx, pet, plan, 0, nil)
}

// EjecutarConDiario corre el plan sabiendo cuántos pasos ya
// terminaron (el diario de la tarea, R-5): esos pasos NO se
// repiten — constan en el informe como hechos — y cada paso que
// termina se anota en el diario en el acto, para que un corte a
// mitad de plan no pierda lo ya hecho.
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int) error) Informe {
\tinf := Informe{Tarea: plan.Titulo}
\tfor i, paso := range plan.Pasos {
\t\tif i < yaHechos {
\t\t\tinf.Pasos = append(inf.Pasos, ResultadoPaso{
\t\t\t\tPaso:       paso,
\t\t\t\tResultado:  tools.Resultado{Texto: "ya hecho según el diario: no se repite"},
\t\t\t\tVerificado: true,
\t\t\t})
\t\t\tcontinue
\t\t}
\t\trp := ResultadoPaso{Paso: paso}
\t\th, ok := e.registro.Obtener(paso.Herramienta)
\t\tif !ok {
\t\t\trp.Error = "herramienta desconocida"
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "la herramienta «" + paso.Herramienta + "» no está en el registro"
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\t// La clave que la puerta juzga sale de la llamada real,
\t\t// no de lo que el paso declara (S-02): si la declarada no
\t\t// casa con los argumentos que se ejecutarían, el paso se
\t\t// detiene antes de tocar la puerta.
\t\tclave, claveErr := claveReal(paso)
\t\tif claveErr != "" {
\t\t\trp.Error = claveErr
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = claveErr
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\tif v := e.puerta.Autorizar(pet, h, clave); !v.Permitido {
\t\t\trp.Error = v.Motivo
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = v.Motivo
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\tres, err := h.Ejecutar(ctx, paso.Argumentos)
\t\tif err != nil {
\t\t\trp.Error = err.Error()
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = fmt.Sprintf("la herramienta «%s» falló: %v", paso.Herramienta, err)
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\trp.Resultado = res
\t\t// Verificación (S-01): un paso de lectura se prueba con
\t\t// su propio resultado. Un paso que escribe o destruye
\t\t// solo queda verificado si declara su comprobación Y el
\t\t// efecto esperado, y la salida de la comprobación lo
\t\t// contiene: que la herramienta de lectura haya corrido
\t\t// no prueba que el efecto ocurriera. La comprobación
\t\t// pasa por la puerta como cualquier llamada y solo
\t\t// puede ser de LECTURA, comprobado aquí y no en un
\t\t// comentario (R-2): una «verificación» que escriba o
\t\t// destruya no verifica, ejecuta por la puerta de atrás.
\t\trp.Verificado = false
\t\tswitch {
\t\tcase h.Permiso() == tools.PermisoLectura:
\t\t\trp.Verificado = true
\t\tcase paso.VerificarCon == "":
\t\t\trp.Error = "paso sin verificación declarada: el efecto no queda comprobado"
\t\tcase paso.VerificarEspera == "":
\t\t\trp.Error = "la verificación no declara el efecto esperado (verificar_espera): correr la comprobación no prueba el efecto"
\t\tdefault:
\t\t\tverif, vok := e.registro.Obtener(paso.VerificarCon)
\t\t\tswitch {
\t\t\tcase !vok:
\t\t\t\trp.Error = "verificación desconocida: " + paso.VerificarCon
\t\t\tcase verif.Permiso() != tools.PermisoLectura:
\t\t\t\trp.Error = "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
\t\t\tdefault:
\t\t\t\tif v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
\t\t\t\t\trp.Error = "la verificación no pasó la puerta: " + v.Motivo
\t\t\t\t} else if vres, verr := verif.Ejecutar(ctx, paso.VerificarArgs); verr != nil {
\t\t\t\t\trp.Error = "la verificación falló: " + verr.Error()
\t\t\t\t} else if !strings.Contains(vres.Texto, paso.VerificarEspera) {
\t\t\t\t\trp.Error = "la verificación no confirma el efecto: su salida no contiene «" + paso.VerificarEspera + "»"
\t\t\t\t} else {
\t\t\t\t\trp.Verificado = true
\t\t\t\t}
\t\t\t}
\t\t}
\t\tinf.Pasos = append(inf.Pasos, rp)
\t\te.anotar(ctx, paso, pet, true, res.Texto)
\t\tif !rp.Verificado {
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
\t\t\treturn inf
\t\t}
\t\tif diario != nil {
\t\t\t// Si el diario no puede anotar, el plan se detiene
\t\t\t// en el acto (S-05): seguir dejaría un efecto hecho
\t\t\t// y no anotado, y al recuperar ese paso se
\t\t\t// repetiría. La tarea queda fallida y visible,
\t\t\t// no repetida en silencio.
\t\t\tif err := diario(i + 1); err != nil {
\t\t\t\tinf.DetenidoEn = i
\t\t\t\tinf.Motivo = "el diario no pudo anotar el paso " + itoa(i+1) + " (" + err.Error() + "): el plan se detiene para no repetir su efecto al recuperar"
\t\t\t\treturn inf
\t\t\t}
\t\t}
\t}
\tinf.Completo = true
\treturn inf
}
""",
            """// Ejecutar corre el plan dentro de la petición dada.
func (e *Ejecutor) Ejecutar(ctx context.Context, pet contrato.Peticion, plan TareaPlan) Informe {
\treturn e.EjecutarConDiario(ctx, pet, plan, nil)
}

// DiarioPasos es el diario por paso de una tarea (S-05
// completo): el registro persistente que hace a cada
// operación idempotente y reconciliable. Registrados levanta
// lo que un proceso anterior dejó anotado; AnotarInicio deja
// constancia ANTES de que el paso toque el mundo, y
// AnotarCierre solo cuando el efecto quedó verificado. Sin
// diario (nil) el plan corre como siempre, sin red de
// recuperación: es el camino de los planes de conversación.
type DiarioPasos interface {
\tRegistrados(ctx context.Context) (map[int]memory.PasoRegistrado, error)
\tAnotarInicio(ctx context.Context, indice int, huella string) error
\tAnotarCierre(ctx context.Context, indice int, verificado bool) error
}

// HuellaPaso es el identificador idempotente de una operación
// (S-05): la huella canónica de la llamada — herramienta,
// clave real (S-02) y argumentos en su forma canónica (el
// JSON de un mapa ordena sus claves), más la verificación
// declarada. Dos llamadas con la misma huella son la misma
// operación; una huella distinta en el mismo índice dice que
// el plan cambió tras el corte.
func HuellaPaso(paso Paso) string {
\tclave, _ := claveReal(paso)
\treturn huellaDe(paso, clave)
}

func huellaDe(paso Paso, clave string) string {
\th := sha256.New()
\tfor _, parte := range []string{paso.Herramienta, clave, paso.VerificarCon, paso.VerificarEspera} {
\t\th.Write([]byte(parte))
\t\th.Write([]byte{0})
\t}
\targs, _ := json.Marshal(paso.Argumentos)
\th.Write(args)
\th.Write([]byte{0})
\tvargs, _ := json.Marshal(paso.VerificarArgs)
\th.Write(vargs)
\treturn hex.EncodeToString(h.Sum(nil))
}

// Los tres desenlaces de una verificación: el efecto se
// confirma, el efecto está ausente, o no se puede saber. La
// distinción manda en la reconciliación (S-05): ausente se
// puede ejecutar; incierto detiene el plan.
type resultadoVerificacion int

const (
\tverifConfirmada resultadoVerificacion = iota
\tverifAusente
\tverifIncierta
)

// verificar corre la comprobación declarada de un paso que
// escribe o destruye y dice si el efecto esperado está.
// Verificación (S-01): un paso que escribe o destruye solo
// queda verificado si declara su comprobación Y el efecto
// esperado, y la salida de la comprobación lo contiene: que
// la herramienta de lectura haya corrido no prueba que el
// efecto ocurriera. La comprobación pasa por la puerta como
// cualquier llamada y solo puede ser de LECTURA, comprobado
// aquí y no en un comentario (R-2): una «verificación» que
// escriba o destruya no verifica, ejecuta por la puerta de
// atrás.
func (e *Ejecutor) verificar(ctx context.Context, pet contrato.Peticion, paso Paso) (resultadoVerificacion, string) {
\tswitch {
\tcase paso.VerificarCon == "":
\t\treturn verifIncierta, "paso sin verificación declarada: el efecto no queda comprobado"
\tcase paso.VerificarEspera == "":
\t\treturn verifIncierta, "la verificación no declara el efecto esperado (verificar_espera): correr la comprobación no prueba el efecto"
\t}
\tverif, vok := e.registro.Obtener(paso.VerificarCon)
\tswitch {
\tcase !vok:
\t\treturn verifIncierta, "verificación desconocida: " + paso.VerificarCon
\tcase verif.Permiso() != tools.PermisoLectura:
\t\treturn verifIncierta, "la verificación «" + paso.VerificarCon + "» no es de lectura: no pasa como comprobación"
\t}
\tif v := e.puerta.Autorizar(pet, verif, ""); !v.Permitido {
\t\treturn verifIncierta, "la verificación no pasó la puerta: " + v.Motivo
\t}
\tvres, verr := verif.Ejecutar(ctx, paso.VerificarArgs)
\tif verr != nil {
\t\treturn verifIncierta, "la verificación falló: " + verr.Error()
\t}
\tif !strings.Contains(vres.Texto, paso.VerificarEspera) {
\t\treturn verifAusente, "la verificación no confirma el efecto: su salida no contiene «" + paso.VerificarEspera + "»"
\t}
\treturn verifConfirmada, ""
}

// EjecutarConDiario corre el plan con el diario por paso de
// su tarea (S-05 completo): ningún efecto se repite a ciegas.
// Un paso registrado como hecho no se repite; uno que quedó
// iniciado en un corte se RECONCILIA antes de decidir — su
// verificación dice si el efecto ya ocurrió (se cierra, no se
// repite), si no ocurrió (se ejecuta) o si no se puede saber
// (el plan se detiene, a fallo de Esequiel) —; y cada paso
// nuevo anota su inicio antes de tocar el mundo y su cierre
// solo tras quedar verificado. Si el diario no puede anotar,
// el plan se detiene: un efecto sin registro no es
// recuperable.
func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, diario DiarioPasos) Informe {
\tinf := Informe{Tarea: plan.Titulo}
\tvar previos map[int]memory.PasoRegistrado
\tif diario != nil {
\t\tp, err := diario.Registrados(ctx)
\t\tif err != nil {
\t\t\tinf.Motivo = "el diario de pasos no se pudo leer (" + err.Error() + "): sin diario no se ejecuta a ciegas"
\t\t\treturn inf
\t\t}
\t\tprevios = p
\t}
\tfor i, paso := range plan.Pasos {
\t\trp := ResultadoPaso{Paso: paso}
\t\th, ok := e.registro.Obtener(paso.Herramienta)
\t\tif !ok {
\t\t\trp.Error = "herramienta desconocida"
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "la herramienta «" + paso.Herramienta + "» no está en el registro"
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\t// La clave que la puerta juzga sale de la llamada real,
\t\t// no de lo que el paso declara (S-02): si la declarada no
\t\t// casa con los argumentos que se ejecutarían, el paso se
\t\t// detiene antes de tocar la puerta.
\t\tclave, claveErr := claveReal(paso)
\t\tif claveErr != "" {
\t\t\trp.Error = claveErr
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = claveErr
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\thuella := huellaDe(paso, clave)
\t\tif reg, existe := previos[i]; existe {
\t\t\tif reg.Huella != huella {
\t\t\t\trp.Error = "el paso registrado no es este paso (huella distinta)"
\t\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\t\tinf.DetenidoEn = i
\t\t\t\tinf.Motivo = "el paso " + itoa(i+1) + " del plan no es el paso registrado en el diario: el plan cambió tras el corte y no se continúa a ciegas"
\t\t\t\treturn inf
\t\t\t}
\t\t\tif reg.Estado == memory.PasoHecho {
\t\t\t\tinf.Pasos = append(inf.Pasos, ResultadoPaso{
\t\t\t\t\tPaso:       paso,
\t\t\t\t\tResultado:  tools.Resultado{Texto: "ya hecho y registrado en el diario: no se repite"},
\t\t\t\t\tVerificado: reg.Verificado,
\t\t\t\t})
\t\t\t\tcontinue
\t\t\t}
\t\t\t// Quedó iniciado en un corte: reconciliar antes de
\t\t\t// decidir. Una lectura no deja efecto — repetirla
\t\t\t// ES su reconciliación —; lo que escribe o destruye
\t\t\t// se juzga por su verificación.
\t\t\tif h.Permiso() != tools.PermisoLectura {
\t\t\t\testado, detalle := e.verificar(ctx, pet, paso)
\t\t\t\tswitch estado {
\t\t\t\tcase verifConfirmada:
\t\t\t\t\tif err := diario.AnotarCierre(ctx, i, true); err != nil {
\t\t\t\t\t\tinf.DetenidoEn = i
\t\t\t\t\t\tinf.Motivo = "el diario no pudo anotar el cierre del paso " + itoa(i+1) + " reconciliado (" + err.Error() + ")"
\t\t\t\t\t\treturn inf
\t\t\t\t\t}
\t\t\t\t\tinf.Pasos = append(inf.Pasos, ResultadoPaso{
\t\t\t\t\t\tPaso:       paso,
\t\t\t\t\t\tResultado:  tools.Resultado{Texto: "el efecto ya estaba aplicado al recuperar: reconciliado por su verificación, no se repite"},
\t\t\t\t\t\tVerificado: true,
\t\t\t\t\t})
\t\t\t\t\tcontinue
\t\t\t\tcase verifAusente:
\t\t\t\t\t// El efecto no ocurrió: el paso se ejecuta
\t\t\t\t\t// abajo como si nunca hubiera empezado.
\t\t\t\tdefault:
\t\t\t\t\trp.Error = detalle
\t\t\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\t\t\tinf.DetenidoEn = i
\t\t\t\t\tinf.Motivo = "el paso " + itoa(i+1) + " quedó iniciado en un corte y su efecto no se puede reconciliar (" + detalle + "): el plan se detiene, a fallo de Esequiel"
\t\t\t\t\treturn inf
\t\t\t\t}
\t\t\t}
\t\t}
\t\tif v := e.puerta.Autorizar(pet, h, clave); !v.Permitido {
\t\t\trp.Error = v.Motivo
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = v.Motivo
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\tif diario != nil {
\t\t\tif err := diario.AnotarInicio(ctx, i, huella); err != nil {
\t\t\t\trp.Error = err.Error()
\t\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\t\tinf.DetenidoEn = i
\t\t\t\tinf.Motivo = "el diario no pudo anotar el inicio del paso " + itoa(i+1) + " (" + err.Error() + "): sin registro de inicio no se ejecuta — su efecto no sería reconciliable"
\t\t\t\treturn inf
\t\t\t}
\t\t}
\t\tres, err := h.Ejecutar(ctx, paso.Argumentos)
\t\tif err != nil {
\t\t\trp.Error = err.Error()
\t\t\tinf.Pasos = append(inf.Pasos, rp)
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = fmt.Sprintf("la herramienta «%s» falló: %v", paso.Herramienta, err)
\t\t\te.anotar(ctx, paso, pet, false, rp.Error)
\t\t\treturn inf
\t\t}
\t\trp.Resultado = res
\t\t// Un paso de lectura se prueba con su propio resultado;
\t\t// el que escribe o destruye, con su verificación (S-01).
\t\t// Si no queda verificado, su registro queda «iniciado»:
\t\t// al recuperar se reconciliará, no se repetirá.
\t\trp.Verificado = false
\t\tif h.Permiso() == tools.PermisoLectura {
\t\t\trp.Verificado = true
\t\t} else if estado, detalle := e.verificar(ctx, pet, paso); estado == verifConfirmada {
\t\t\trp.Verificado = true
\t\t} else {
\t\t\trp.Error = detalle
\t\t}
\t\tinf.Pasos = append(inf.Pasos, rp)
\t\te.anotar(ctx, paso, pet, true, res.Texto)
\t\tif !rp.Verificado {
\t\t\tinf.DetenidoEn = i
\t\t\tinf.Motivo = "el paso «" + paso.Herramienta + "» no quedó verificado"
\t\t\treturn inf
\t\t}
\t\tif diario != nil {
\t\t\tif err := diario.AnotarCierre(ctx, i, true); err != nil {
\t\t\t\tinf.DetenidoEn = i
\t\t\t\tinf.Motivo = "el diario no pudo anotar el cierre del paso " + itoa(i+1) + " (" + err.Error() + "): el plan se detiene para no repetir su efecto al recuperar"
\t\t\t\treturn inf
\t\t\t}
\t\t}
\t}
\tinf.Completo = true
\treturn inf
}
""",
        ),
    ],
    "internal/jobs/queue.go": [
        (
            """// AnotarPaso escribe en el diario de la tarea cuántos pasos ya
// terminaron (R-5).
func (c *Cola) AnotarPaso(ctx context.Context, id int64, hechos int) error {
\treturn c.memoria.RegistrarPasoTarea(ctx, id, hechos)
}
""",
            """// AnotarPaso escribe en el diario de la tarea cuántos pasos ya
// terminaron (R-5).
func (c *Cola) AnotarPaso(ctx context.Context, id int64, hechos int) error {
\treturn c.memoria.RegistrarPasoTarea(ctx, id, hechos)
}

// El diario por paso (S-05 completo): la cola lo ata a la
// tarea en curso y el ejecutor lo consume por su interfaz.

// PasosRegistrados levanta los pasos que el diario guarda de
// la tarea.
func (c *Cola) PasosRegistrados(ctx context.Context, id int64) (map[int]memory.PasoRegistrado, error) {
\treturn c.memoria.PasosDeTarea(ctx, id)
}

// AnotarInicioPaso registra el inicio de un paso antes de que
// toque el mundo.
func (c *Cola) AnotarInicioPaso(ctx context.Context, id int64, indice int, huella string) error {
\treturn c.memoria.IniciarPasoTarea(ctx, id, indice, huella)
}

// AnotarCierrePaso registra el cierre verificado de un paso.
func (c *Cola) AnotarCierrePaso(ctx context.Context, id int64, indice int, verificado bool) error {
\treturn c.memoria.CerrarPasoTarea(ctx, id, indice, verificado)
}
""",
        ),
    ],
    "internal/jobs/worker.go": [
        (
            """// atenderUno reclama y ejecuta un trabajo, si lo hay.
func (t *Trabajador) atenderUno(ctx context.Context) (bool, error) {
\ttrabajo, ok, err := t.cola.Reclamar(ctx)
\tif err != nil || !ok {
\t\treturn false, err
\t}
\tid := trabajo.Plan.ID
\tif t.bitacora != nil {
\t\tt.bitacora.Evento("trabajo", "empieza «"+trabajo.Plan.Titulo+"»")
\t}
\tinf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan, trabajo.PasosHechos,
\t\tfunc(hechos int) error { return t.cola.AnotarPaso(ctx, id, hechos) })
""",
            """// diarioDeTarea ata el diario por paso del ejecutor a la
// tarea concreta que el trabajador está corriendo (S-05
// completo): cada inicio y cada cierre van a su registro.
type diarioDeTarea struct {
\tcola *Cola
\tid   int64
}

func (d diarioDeTarea) Registrados(ctx context.Context) (map[int]memory.PasoRegistrado, error) {
\treturn d.cola.PasosRegistrados(ctx, d.id)
}

func (d diarioDeTarea) AnotarInicio(ctx context.Context, indice int, huella string) error {
\treturn d.cola.AnotarInicioPaso(ctx, d.id, indice, huella)
}

func (d diarioDeTarea) AnotarCierre(ctx context.Context, indice int, verificado bool) error {
\treturn d.cola.AnotarCierrePaso(ctx, d.id, indice, verificado)
}

// atenderUno reclama y ejecuta un trabajo, si lo hay.
func (t *Trabajador) atenderUno(ctx context.Context) (bool, error) {
\ttrabajo, ok, err := t.cola.Reclamar(ctx)
\tif err != nil || !ok {
\t\treturn false, err
\t}
\tid := trabajo.Plan.ID
\tif t.bitacora != nil {
\t\tt.bitacora.Evento("trabajo", "empieza «"+trabajo.Plan.Titulo+"»")
\t}
\tinf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan,
\t\tdiarioDeTarea{cola: t.cola, id: id})
""",
        ),
        (
            """import (
\t"context"
\t"fmt"
\t"time"

\t"igor/internal/planner"
)
""",
            """import (
\t"context"
\t"fmt"
\t"time"

\t"igor/internal/memory"
\t"igor/internal/planner"
)
""",
        ),
    ],
    "internal/planner/executor_test.go": [
        (
            """// R-5: con diario, los pasos ya hechos no se repiten y cada paso
// terminado se anota en el acto.
func TestEjecutarConDiarioNoRepite(t *testing.T) {
\tllamadas := 0
\tregistro := tools.NuevoRegistro()
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.leer",
\t\tPermisoH: tools.PermisoLectura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\tllamadas++
\t\t\treturn tools.Resultado{Texto: "leído"}, nil
\t\t},
\t})
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), nil, nil)
\tplan := TareaPlan{Titulo: "Dos lecturas", Pasos: []Paso{
\t\t{Herramienta: "prueba.leer"},
\t\t{Herramienta: "prueba.leer"},
\t}}
\tvar diario []int
\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 1,
\t\tfunc(hechos int) error { diario = append(diario, hechos); return nil })
\tif !inf.Completo {
\t\tt.Fatalf("el plan debe completarse: %+v", inf)
\t}
\tif llamadas != 1 {
\t\tt.Fatalf("el paso del diario no se repite: la herramienta corrió %d veces", llamadas)
\t}
\tif len(diario) != 1 || diario[0] != 2 {
\t\tt.Fatalf("el diario anota el paso 2 al terminar: %v", diario)
\t}
}
""",
            """// diarioFalso es el DiarioPasos de las pruebas: un mapa en
// memoria con los registros previos que el caso pida.
type diarioFalso struct {
\tprevios   map[int]memory.PasoRegistrado
\tinicios   map[int]string
\tcierres   map[int]bool
\terrInicio error
}

func nuevoDiarioFalso() *diarioFalso {
\treturn &diarioFalso{
\t\tprevios: map[int]memory.PasoRegistrado{},
\t\tinicios: map[int]string{},
\t\tcierres: map[int]bool{},
\t}
}

func (d *diarioFalso) Registrados(context.Context) (map[int]memory.PasoRegistrado, error) {
\treturn d.previos, nil
}

func (d *diarioFalso) AnotarInicio(_ context.Context, indice int, huella string) error {
\tif d.errInicio != nil {
\t\treturn d.errInicio
\t}
\td.inicios[indice] = huella
\treturn nil
}

func (d *diarioFalso) AnotarCierre(_ context.Context, indice int, verificado bool) error {
\td.cierres[indice] = verificado
\treturn nil
}

// S-05: con diario, el paso registrado como hecho no se repite
// y cada paso nuevo anota su inicio y su cierre.
func TestEjecutarConDiarioNoRepite(t *testing.T) {
\tllamadas := 0
\tregistro := tools.NuevoRegistro()
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.leer",
\t\tPermisoH: tools.PermisoLectura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\tllamadas++
\t\t\treturn tools.Resultado{Texto: "leído"}, nil
\t\t},
\t})
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), nil), nil, nil)
\tplan := TareaPlan{Titulo: "Dos lecturas", Pasos: []Paso{
\t\t{Herramienta: "prueba.leer"},
\t\t{Herramienta: "prueba.leer"},
\t}}
\tdiario := nuevoDiarioFalso()
\tdiario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(plan.Pasos[0]), Estado: memory.PasoHecho, Verificado: true}
\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, diario)
\tif !inf.Completo {
\t\tt.Fatalf("el plan debe completarse: %+v", inf)
\t}
\tif llamadas != 1 {
\t\tt.Fatalf("el paso del diario no se repite: la herramienta corrió %d veces", llamadas)
\t}
\tif diario.inicios[1] == "" || !diario.cierres[1] {
\t\tt.Fatalf("el paso nuevo anota inicio y cierre verificado: %v %v", diario.inicios, diario.cierres)
\t}
}

// bancoReconciliacion monta una herramienta que escribe con
// contador de ejecuciones y su verificación con la salida
// dada, para los casos de reconciliación.
func bancoReconciliacion(salidaVerif string, ejecuciones *int) *tools.Registro {
\tregistro := tools.NuevoRegistro()
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.escribir",
\t\tPermisoH: tools.PermisoEscritura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\t*ejecuciones++
\t\t\treturn tools.Resultado{Texto: "escrito"}, nil
\t\t},
\t})
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.leer",
\t\tPermisoH: tools.PermisoLectura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\treturn tools.Resultado{Texto: salidaVerif}, nil
\t\t},
\t})
\treturn registro
}

func pasoReconciliable() Paso {
\treturn Paso{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"}
}

// S-05: un paso que quedó iniciado en un corte y cuyo efecto
// YA ocurrió se reconcilia por su verificación: se cierra sin
// repetirse.
func TestReconciliaEfectoYaAplicado(t *testing.T) {
\tejecuciones := 0
\tregistro := bancoReconciliacion("el archivo existe", &ejecuciones)
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
\tpaso := pasoReconciliable()
\tdiario := nuevoDiarioFalso()
\tdiario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado}
\tinf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
\tif !inf.Completo {
\t\tt.Fatalf("el plan reconciliado debe completarse: %+v", inf)
\t}
\tif ejecuciones != 0 {
\t\tt.Fatalf("el efecto ya aplicado no se repite: la herramienta corrió %d veces", ejecuciones)
\t}
\tif !diario.cierres[0] {
\t\tt.Fatalf("el paso reconciliado anota su cierre: %v", diario.cierres)
\t}
}

// S-05: si la verificación dice que el efecto NO ocurrió, el
// paso iniciado se ejecuta por fin — una vez. La verificación
// lee el mundo: antes de escribir no hay efecto; después, sí.
func TestReconciliaEfectoAusenteEjecuta(t *testing.T) {
\tejecuciones := 0
\tregistro := tools.NuevoRegistro()
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.escribir",
\t\tPermisoH: tools.PermisoEscritura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\tejecuciones++
\t\t\treturn tools.Resultado{Texto: "escrito"}, nil
\t\t},
\t})
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.leer",
\t\tPermisoH: tools.PermisoLectura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\tif ejecuciones > 0 {
\t\t\t\treturn tools.Resultado{Texto: "el archivo existe"}, nil
\t\t\t}
\t\t\treturn tools.Resultado{Texto: "todavía no hay nada"}, nil
\t\t},
\t})
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
\tpaso := pasoReconciliable()
\tdiario := nuevoDiarioFalso()
\tdiario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: HuellaPaso(paso), Estado: memory.PasoIniciado}
\tinf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
\tif !inf.Completo {
\t\tt.Fatalf("con el efecto ausente el plan se ejecuta y se completa: %+v", inf)
\t}
\tif ejecuciones != 1 {
\t\tt.Fatalf("el paso se ejecuta exactamente una vez: %d", ejecuciones)
\t}
}

// S-05: una huella distinta en el mismo índice es otro plan:
// nada se ejecuta y el plan se detiene.
func TestReconciliaHuellaDistintaDetiene(t *testing.T) {
\tejecuciones := 0
\tregistro := bancoReconciliacion("el archivo existe", &ejecuciones)
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
\tpaso := pasoReconciliable()
\tdiario := nuevoDiarioFalso()
\tdiario.previos[0] = memory.PasoRegistrado{Indice: 0, Huella: "otra-huella", Estado: memory.PasoIniciado}
\tinf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Reconciliar", Pasos: []Paso{paso}}, diario)
\tif inf.Completo {
\t\tt.Fatal("con la huella distinta el plan no debe completarse")
\t}
\tif ejecuciones != 0 {
\t\tt.Fatalf("nada se ejecuta: %d", ejecuciones)
\t}
}

// S-05: sin registro de inicio no hay ejecución: si el diario
// no puede anotar el inicio, el paso no toca el mundo.
func TestSinInicioRegistradoNoSeEjecuta(t *testing.T) {
\tejecuciones := 0
\tregistro := bancoReconciliacion("el archivo existe", &ejecuciones)
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()), nil, nil)
\tdiario := nuevoDiarioFalso()
\tdiario.errInicio = fmt.Errorf("disco lleno")
\tinf := ej.EjecutarConDiario(context.Background(), petAprobada, TareaPlan{Titulo: "Sin diario", Pasos: []Paso{pasoReconciliable()}}, diario)
\tif inf.Completo {
\t\tt.Fatal("sin diario el plan no debe completarse")
\t}
\tif ejecuciones != 0 {
\t\tt.Fatalf("el paso no se ejecuta sin su registro de inicio: %d", ejecuciones)
\t}
}
""",
        ),
        (
            """import (
\t"context"
\t"fmt"
\t"testing"

\t"igor/internal/contrato"
\t"igor/internal/security"
\t"igor/internal/tools"
)
""",
            """import (
\t"context"
\t"fmt"
\t"testing"

\t"igor/internal/contrato"
\t"igor/internal/memory"
\t"igor/internal/security"
\t"igor/internal/tools"
)
""",
        ),
        (
            """// S-05: si el diario no puede anotar un paso hecho, el plan se
// detiene en ese paso: seguir dejaría un efecto sin anotar que
// se repetiría al recuperar.
func TestDiarioQueFallaDetieneElPlan(t *testing.T) {
\tregistro, ap := bancoFrente1("ok")
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
\tplan := TareaPlan{Titulo: "dos lecturas", Pasos: []Paso{
\t\t{Herramienta: "prueba.leer"},
\t\t{Herramienta: "prueba.leer"},
\t}}
\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 0,
\t\tfunc(hechos int) error { return fmt.Errorf("la base no responde") })
\tif inf.Completo {
\t\tt.Fatal("con el diario caído, el plan no debe completarse")
\t}
\tif inf.DetenidoEn != 0 {
\t\tt.Fatalf("el plan debe detenerse en el primer paso sin anotar: %+v", inf)
\t}
}
""",
            """// S-05: si el diario no puede anotar, el plan se detiene:
// con el diario por paso, el fallo al anotar el INICIO
// detiene el plan antes de que el paso toque el mundo — un
// efecto sin registro no sería reconciliable.
func TestDiarioQueFallaDetieneElPlan(t *testing.T) {
\tregistro, ap := bancoFrente1("ok")
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
\tplan := TareaPlan{Titulo: "dos lecturas", Pasos: []Paso{
\t\t{Herramienta: "prueba.leer"},
\t\t{Herramienta: "prueba.leer"},
\t}}
\tdiario := nuevoDiarioFalso()
\tdiario.errInicio = fmt.Errorf("la base no responde")
\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, diario)
\tif inf.Completo {
\t\tt.Fatal("con el diario caído, el plan no debe completarse")
\t}
\tif inf.DetenidoEn != 0 {
\t\tt.Fatalf("el plan debe detenerse en el primer paso sin anotar: %+v", inf)
\t}
}
""",
        ),
    ],
}

NUEVOS = {
    "internal/memory/pasos.go": """// El diario por paso de una tarea (S-05 completo).
package memory

import (
\t"context"
\t"database/sql"
)

// Los estados de un paso en el diario: iniciado (su efecto
// puede haber ocurrido o no: reconciliable) y hecho (cerrado
// tras quedar verificado: no se repite jamás).
const (
\tPasoIniciado = "iniciado"
\tPasoHecho    = "hecho"
)

// PasoRegistrado es lo que el diario guarda de una operación:
// su índice en el plan, su huella idempotente y su estado.
type PasoRegistrado struct {
\tIndice     int
\tHuella     string
\tEstado     string
\tVerificado bool
}

// IniciarPasoTarea anota el INICIO de un paso antes de que
// toque el mundo (S-05): si el proceso muere a mitad, el
// registro queda en «iniciado» y la recuperación reconcilia
// el efecto por su verificación antes de repetirlo. Anotar
// el inicio de un paso ya iniciado (la re-ejecución tras una
// reconciliación que lo halló ausente) refresca su marca.
func (a *Almacen) IniciarPasoTarea(ctx context.Context, tareaID int64, indice int, huella string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\t_, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO task_steps (task_id, idx, huella, estado, verificado, iniciado)
\t\t\t VALUES (?, ?, ?, ?, 0, ?)
\t\t\t ON CONFLICT(task_id, idx) DO UPDATE SET
\t\t\t   huella = excluded.huella, estado = excluded.estado,
\t\t\t   verificado = 0, iniciado = excluded.iniciado, terminado = NULL`,
\t\t\ttareaID, indice, huella, PasoIniciado, ahora())
\t\treturn err
\t})
}

// CerrarPasoTarea anota el CIERRE de un paso ya verificado
// (S-05): el paso queda «hecho» y no se repite jamás. El
// contador pasos_hechos de la tarea se deriva de los cierres
// en la misma escritura: una sola verdad.
func (a *Almacen) CerrarPasoTarea(ctx context.Context, tareaID int64, indice int, verificado bool) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\tv := 0
\t\tif verificado {
\t\t\tv = 1
\t\t}
\t\tt := ahora()
\t\tif _, err := db.ExecContext(ctx,
\t\t\t`UPDATE task_steps SET estado = ?, verificado = ?, terminado = ? WHERE task_id = ? AND idx = ?`,
\t\t\tPasoHecho, v, t, tareaID, indice); err != nil {
\t\t\treturn err
\t\t}
\t\t_, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET pasos_hechos = (SELECT COUNT(*) FROM task_steps WHERE task_id = ? AND estado = ?), updated_at = ? WHERE id = ?`,
\t\t\ttareaID, PasoHecho, t, tareaID)
\t\treturn err
\t})
}

// PasosDeTarea levanta el diario por paso de una tarea: el
// mapa índice → registro que la recuperación reconcilia.
func (a *Almacen) PasosDeTarea(ctx context.Context, tareaID int64) (map[int]PasoRegistrado, error) {
\tfilas, err := a.db.QueryContext(ctx,
\t\t`SELECT idx, huella, estado, verificado FROM task_steps WHERE task_id = ?`, tareaID)
\tif err != nil {
\t\treturn nil, err
\t}
\tdefer filas.Close()
\tsalida := map[int]PasoRegistrado{}
\tfor filas.Next() {
\t\tvar p PasoRegistrado
\t\tvar v int
\t\tif err := filas.Scan(&p.Indice, &p.Huella, &p.Estado, &v); err != nil {
\t\t\treturn nil, err
\t\t}
\t\tp.Verificado = v != 0
\t\tsalida[p.Indice] = p
\t}
\treturn salida, filas.Err()
}
""",
    "internal/memory/pasos_test.go": """package memory

import (
\t"context"
\t"testing"
)

// S-05: el diario por paso guarda inicio, huella y cierre; el
// contador de la tarea se deriva de los cierres.
func TestDiarioPorPaso(t *testing.T) {
\ta := abrirPrueba(t)
\tctx := context.Background()
\tid, err := a.CrearTareaConPlan(ctx, "Tarea con diario", "", "{}")
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif err := a.IniciarPasoTarea(ctx, id, 0, "huella-0"); err != nil {
\t\tt.Fatal(err)
\t}
\tpasos, err := a.PasosDeTarea(ctx, id)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tp, ok := pasos[0]
\tif !ok || p.Estado != PasoIniciado || p.Huella != "huella-0" || p.Verificado {
\t\tt.Fatalf("el paso debía constar iniciado con su huella: %+v", pasos)
\t}
\tif err := a.CerrarPasoTarea(ctx, id, 0, true); err != nil {
\t\tt.Fatal(err)
\t}
\tpasos, err = a.PasosDeTarea(ctx, id)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tp = pasos[0]
\tif p.Estado != PasoHecho || !p.Verificado {
\t\tt.Fatalf("el paso debía constar hecho y verificado: %+v", p)
\t}
\ttarea, err := a.ObtenerTarea(ctx, id)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif tarea.PasosHechos != 1 {
\t\tt.Fatalf("el contador se deriva de los cierres: %d", tarea.PasosHechos)
\t}
}
""",
}


def traducir(texto: str, crlf: bool) -> str:
    return texto.replace("\n", "\r\n") if crlf else texto


def aplicar(ruta_rel: str, pares) -> None:
    ruta = RAIZ / ruta_rel
    crudo = ruta.read_bytes()
    crlf = b"\r\n" in crudo
    texto = crudo.decode("utf-8")
    for old, new in pares:
        o, n = traducir(old, crlf), traducir(new, crlf)
        veces = texto.count(o)
        if veces != 1:
            sys.exit(f"ERROR en {ruta_rel}: un par ancla {veces} veces (esperado: 1). Nada aplicado en este archivo.")
        texto = texto.replace(o, n)
    ruta.write_bytes(texto.encode("utf-8"))
    print(f"OK  {ruta_rel} ({len(pares)} pares)")


def crear_nuevos() -> None:
    for ruta_rel, contenido in NUEVOS.items():
        ruta = RAIZ / ruta_rel
        if ruta.exists():
            if ruta.read_bytes() == contenido.encode("utf-8"):
                print(f"OK  {ruta_rel} (ya existía, idéntico)")
                continue
            sys.exit(f"ERROR: {ruta_rel} ya existe con otro contenido. Nada creado.")
        ruta.write_bytes(contenido.encode("utf-8"))
        print(f"OK  {ruta_rel} (nuevo)")


for ruta_rel, pares in PARES.items():
    aplicar(ruta_rel, pares)
crear_nuevos()
print("S-05 completo aplicado: idempotencia y reconciliación.")
