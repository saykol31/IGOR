#!/usr/bin/env python3
# Parche Frente 1 — La puerta y la aprobación (S-06, S-03, S-02, S-01, S-04)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en c291024 (Frente 0 ya aplicado).
#
#   S-04  security.go: la puerta consulta la lista negra primero —
#         una herramienta prohibida no pasa ni con aprobación.
#   S-06  security.go + handlers.go + queue.go: la delegación vive
#         en el registro. Escribir pasa con la bandera de la petición
#         O con una aprobación expresa vigente; lo destructivo pasa
#         con la aprobación expresa (consumida), que es la de
#         Esequiel nacida en el registro (R-1). Y un trabajo creado
#         con la llave de Esequiel nace con su petición aprobada:
#         la aprobación nace en el servidor desde la identidad
#         demostrada, jamás de un campo del cliente.
#   S-02  executor.go + steps.go: la clave que juzga la puerta sale
#         de la llamada real. En remoto.comando la clave ES el
#         comando (argumento «comando»); una clave declarada que no
#         case con él detiene el paso antes de la puerta.
#   S-01  executor.go + steps.go + planner.go: un paso que escribe
#         o destruye solo queda verificado si declara verificación
#         (herramienta de lectura) y efecto esperado
#         (verificar_espera), y la salida de la verificación lo
#         contiene. Correr la comprobación ya no basta.
#   S-03  handlers.go: POST /ingresos/ejecutar exige la identidad
#         de Esequiel y su aprobación expresa vigente para la
#         acción de la casa «ingresos»/«ejecutar», que se consume
#         solo si la corrida arranca. Conceder acepta «ingresos»
#         como acción de la casa además de las herramientas.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente1.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "security" / "security.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/security/security.go": [
        (
            """// Autorizar decide si una llamada a herramienta puede ejecutarse
// dentro de esta petición.
//
//   - Lectura: siempre permitido.
//   - Escritura: la petición debe traer la aprobación de Esequiel.
//   - Destructivo: además, debe existir una aprobación expresa
//     registrada para esa herramienta y esa clave de acción
//     exacta; al autorizar, la puerta la CONSUME (R-2): una
//     aprobación, una ejecución.
func (p *Puerta) Autorizar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
\tnivel := h.Permiso()
\tswitch {
\tcase nivel == tools.PermisoLectura:
\t\treturn Veredicto{Permitido: true, Motivo: "lectura libre"}
\tcase !pet.PuedeEjecutar():
\t\treturn Veredicto{Permitido: false,
\t\t\tMotivo: fmt.Sprintf("«%s» es de nivel %s y esta petición no trae aprobación de Esequiel", h.Nombre(), nivel)}
\tcase nivel == tools.PermisoDestructivo && !p.aprobadas.Consumir(h.Nombre(), claveAccion):
\t\treturn Veredicto{Permitido: false,
\t\t\tMotivo: fmt.Sprintf("«%s» es destructiva y no hay aprobación expresa registrada para esta acción", h.Nombre())}
\t}
\treturn Veredicto{Permitido: true, Motivo: "aprobado"}
}
""",
            """// Autorizar decide si una llamada a herramienta puede ejecutarse
// dentro de esta petición. La ley, en orden:
//
//   - Lista negra: una herramienta prohibida no pasa nunca,
//     aunque la petición traiga aprobación y exista aprobación
//     expresa (S-04): la lista se consulta aquí, no es decoración.
//   - Lectura: siempre permitido.
//   - Escritura: la petición trae la aprobación de Esequiel, o
//     existe una aprobación expresa vigente para esa herramienta
//     y esa clave — la delegación de Esequiel vive en el registro
//     (S-06): concedida por él, dentro del proceso (R-1).
//   - Destructivo: debe existir una aprobación expresa registrada
//     para esa herramienta y esa clave de acción exacta; al
//     autorizar, la puerta la CONSUME (R-2): una aprobación, una
//     ejecución. La expresa es la aprobación de Esequiel — nace
//     de su mano en el registro — y no pide además la bandera de
//     la petición, que una delegación suya no puede traer (S-06).
func (p *Puerta) Autorizar(pet contrato.Peticion, h tools.Herramienta, claveAccion string) Veredicto {
\tif p.politica.Prohibida(h.Nombre()) {
\t\treturn Veredicto{Permitido: false,
\t\t\tMotivo: fmt.Sprintf("«%s» está en la lista negra de la casa: prohibida siempre, aunque haya aprobación", h.Nombre())}
\t}
\tnivel := h.Permiso()
\tswitch {
\tcase nivel == tools.PermisoLectura:
\t\treturn Veredicto{Permitido: true, Motivo: "lectura libre"}
\tcase nivel == tools.PermisoDestructivo:
\t\tif !p.aprobadas.Consumir(h.Nombre(), claveAccion) {
\t\t\treturn Veredicto{Permitido: false,
\t\t\t\tMotivo: fmt.Sprintf("«%s» es destructiva y no hay aprobación expresa registrada para esta acción", h.Nombre())}
\t\t}
\tcase !pet.PuedeEjecutar() && !p.aprobadas.Vigente(h.Nombre(), claveAccion):
\t\treturn Veredicto{Permitido: false,
\t\t\tMotivo: fmt.Sprintf("«%s» es de nivel %s y no hay aprobación de Esequiel: ni la petición la trae ni el registro guarda una expresa vigente", h.Nombre(), nivel)}
\t}
\treturn Veredicto{Permitido: true, Motivo: "aprobado"}
}
""",
        ),
    ],
    "internal/planner/steps.go": [
        (
            """\t// VerificarCon es la herramienta de lectura que comprueba el
\t// efecto del paso (vacío = el propio resultado hace de prueba).
\tVerificarCon  string           `json:"verificar_con,omitempty"`
\tVerificarArgs tools.Argumentos `json:"verificar_args,omitempty"`
\t// ClaveAccion identifica la acción concreta ante la puerta
\t// (p. ej. el comando exacto de un remoto.comando).
\tClaveAccion string `json:"clave_accion,omitempty"`
""",
            """\t// VerificarCon es la herramienta de lectura que comprueba el
\t// efecto del paso. En un paso de lectura el propio resultado
\t// hace de prueba; en uno que escribe o destruye, la
\t// verificación es obligada y debe declarar su efecto esperado
\t// (S-01): sin ella el paso no se da por hecho.
\tVerificarCon  string           `json:"verificar_con,omitempty"`
\tVerificarArgs tools.Argumentos `json:"verificar_args,omitempty"`
\t// VerificarEspera es el texto que la salida de la verificación
\t// debe contener para dar el efecto por comprobado (S-01): la
\t// puerta no acepta «la comprobación corrió» como prueba.
\tVerificarEspera string `json:"verificar_espera,omitempty"`
\t// ClaveAccion identifica la acción concreta ante la puerta.
\t// En remoto.comando la clave ES el comando: el ejecutor la
\t// deriva de los argumentos reales y una clave declarada que
\t// no case con ellos detiene el paso (S-02).
\tClaveAccion string `json:"clave_accion,omitempty"`
""",
        ),
    ],
    "internal/planner/executor.go": [
        (
            """import (
\t"context"
\t"fmt"
""",
            """import (
\t"context"
\t"fmt"
\t"strings"
""",
        ),
        (
            """\t\tif v := e.puerta.Autorizar(pet, h, paso.ClaveAccion); !v.Permitido {
""",
            """\t\t// La clave que la puerta juzga sale de la llamada real,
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
""",
        ),
        (
            """\t\trp.Resultado = res
\t\t// Verificación: si el paso declara una comprobación, esta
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
\t\t}
""",
            """\t\trp.Resultado = res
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
""",
        ),
        (
            """// anotar deja la operación en la memoria y en la bitácora.
func (e *Ejecutor) anotar(ctx context.Context, paso Paso, pet contrato.Peticion, autorizada bool, resultado string) {
\tif e.memoria != nil {
\t\t_ = e.memoria.RegistrarOperacion(ctx, paso.Herramienta, paso.Descripcion, autorizada, resultado)
\t}
\tif e.bitacora != nil {
\t\te.bitacora.Evento("herramienta", paso.Herramienta+" — "+resultado)
\t}
}
""",
            """// anotar deja la operación en la memoria y en la bitácora.
func (e *Ejecutor) anotar(ctx context.Context, paso Paso, pet contrato.Peticion, autorizada bool, resultado string) {
\tif e.memoria != nil {
\t\t_ = e.memoria.RegistrarOperacion(ctx, paso.Herramienta, paso.Descripcion, autorizada, resultado)
\t}
\tif e.bitacora != nil {
\t\te.bitacora.Evento("herramienta", paso.Herramienta+" — "+resultado)
\t}
}

// claveReal deriva la clave de acción de la llamada que de
// verdad se ejecutaría (S-02): la aprobación se concede para
// una acción concreta, y lo concreto son los argumentos, no la
// etiqueta que el paso declara. En remoto.comando la clave ES
// el comando; una clave declarada distinta del comando, o un
// paso sin comando, detiene el plan antes de la puerta.
func claveReal(paso Paso) (string, string) {
\tif paso.Herramienta != "remoto.comando" {
\t\treturn paso.ClaveAccion, ""
\t}
\tcomando := paso.Argumentos.Texto("comando")
\tif comando == "" {
\t\treturn "", "remoto.comando sin argumento «comando»: no hay acción concreta que autorizar"
\t}
\tif paso.ClaveAccion != "" && paso.ClaveAccion != comando {
\t\treturn "", "la clave de acción declarada no es el comando real: la aprobación no casa con lo que se ejecutaría"
\t}
\treturn comando, ""
}
""",
        ),
    ],
    "internal/planner/planner.go": [
        (
            """\t\t`{"titulo": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "..."}]}` +
\t\t"\\nUsa únicamente herramientas de la lista. Si el objetivo se cumple solo observando, usa herramientas de lectura."
""",
            """\t\t`{"titulo": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "...", "clave_accion": "...", "verificar_con": "herramienta de lectura", "verificar_args": {}, "verificar_espera": "texto que la salida de la verificación debe contener"}]}` +
\t\t"\\nUsa únicamente herramientas de la lista. Si el objetivo se cumple solo observando, usa herramientas de lectura." +
\t\t"\\nTodo paso que escriba o destruya debe declarar verificar_con y verificar_espera: sin efecto comprobado, el plan se detiene. En remoto.comando, clave_accion es el comando exacto."
""",
        ),
    ],
    "internal/api/handlers.go": [
        (
            """// manejarSalud dice si Igor vive y qué cerebro responde.
""",
            """// accionIngresos nombra, ante el registro de aprobaciones,
// la orden de ejecutar el ingreso de fotos: una acción de la
// casa que no es una herramienta del registro (S-03).
const accionIngresos = "ingresos"

// claveEjecutarIngreso es la clave de acción de esa orden.
const claveEjecutarIngreso = "ejecutar"

// manejarSalud dice si Igor vive y qué cerebro responde.
""",
        ),
        (
            """\tid, err := s.igor.Cola.EncolarTrabajo(ctx, jobs.Trabajo{
\t\tPlan: plan,
\t\tPeticion: core.Peticion{
\t\t\tQuien: identidadDe(r), Canal: "api",
\t\t\tObjetivo: plan.Objetivo,
\t\t},
\t})
""",
            """\t// La aprobación de la petición nace aquí, dentro del
\t// proceso, desde la identidad demostrada por la llave
\t// (S-06): si quien crea el trabajo es Esequiel, su petición
\t// nace aprobada; la de Muse nace sin ella y sus escrituras
\t// pasan por la aprobación expresa del registro. El cliente
\t// no declara la aprobación en el cuerpo: jamás llega por
\t// la red (R-1).
\tid, err := s.igor.Cola.EncolarTrabajo(ctx, jobs.Trabajo{
\t\tPlan: plan,
\t\tPeticion: core.Peticion{
\t\t\tQuien: identidadDe(r), Canal: "api",
\t\t\tObjetivo:      plan.Objetivo,
\t\t\tConAprobacion: identidadDe(r) == core.QuienEsequiel,
\t\t},
\t})
""",
        ),
        (
            """\tif _, ok := s.igor.Registro.Obtener(entrada.Herramienta); !ok {
\t\tescribirError(w, http.StatusBadRequest, "herramienta desconocida: "+entrada.Herramienta)
\t\treturn
\t}
""",
            """\t// La aprobación expresa nombra una herramienta del
\t// registro o una acción de la casa sin herramienta propia:
\t// «ingresos», la orden de lanzar la mano de fotos (S-03).
\tif _, ok := s.igor.Registro.Obtener(entrada.Herramienta); !ok && entrada.Herramienta != accionIngresos {
\t\tescribirError(w, http.StatusBadRequest, "herramienta desconocida: "+entrada.Herramienta)
\t\treturn
\t}
""",
        ),
        (
            """// manejarEjecutarIngreso recibe la orden de Esequiel: Igor
// manda al brazo lanzar la mano en la Legion y vigila el
// ciclo. La respuesta es el acuse; la cuenta y la
// comprobación llegan por el difusor al cerrar el ciclo.
func (s *Servidor) manejarEjecutarIngreso(w http.ResponseWriter, r *http.Request) {
\terr := s.igor.Coordinador.EjecutarIngreso(r.Context())
\tif errors.Is(err, core.ErrCorridaEnCurso) {
\t\tescribirError(w, http.StatusConflict, err.Error())
\t\treturn
\t}
\tif err != nil {
\t\tescribirError(w, http.StatusBadGateway, err.Error())
\t\treturn
\t}
\tescribirJSON(w, http.StatusAccepted, map[string]any{"estado": "lanzada"})
}
""",
            """// manejarEjecutarIngreso recibe la orden de Esequiel: Igor
// manda al brazo lanzar la mano en la Legion y vigila el
// ciclo. La ruta pasa por la misma ley que todo lo que hace
// efectos (S-03): solo la identidad de Esequiel ordena, y
// solo con su aprobación expresa vigente para esta acción
// (POST /aprobaciones, herramienta «ingresos», clave
// «ejecutar»), que se consume únicamente si la corrida
// arranca (R-2): una orden que no lanza nada no quema la
// aprobación. La respuesta es el acuse; la cuenta y la
// comprobación llegan por el difusor al cerrar el ciclo.
func (s *Servidor) manejarEjecutarIngreso(w http.ResponseWriter, r *http.Request) {
\tif identidadDe(r) != core.QuienEsequiel {
\t\tescribirError(w, http.StatusForbidden, "solo Esequiel ordena el ingreso de fotos")
\t\treturn
\t}
\tif !s.igor.Aprobaciones.Vigente(accionIngresos, claveEjecutarIngreso) {
\t\tescribirError(w, http.StatusForbidden, "falta la aprobación expresa de Esequiel para ejecutar el ingreso (POST /aprobaciones: ingresos/ejecutar)")
\t\treturn
\t}
\terr := s.igor.Coordinador.EjecutarIngreso(r.Context())
\tif errors.Is(err, core.ErrCorridaEnCurso) {
\t\tescribirError(w, http.StatusConflict, err.Error())
\t\treturn
\t}
\tif err != nil {
\t\tescribirError(w, http.StatusBadGateway, err.Error())
\t\treturn
\t}
\ts.igor.Aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso)
\tescribirJSON(w, http.StatusAccepted, map[string]any{"estado": "lanzada"})
}
""",
        ),
    ],
    "internal/jobs/queue.go": [
        (
            """\t\t\tt = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion}
\t\t\t// La aprobación no sobrevive al proceso que la vio
\t\t\t// nacer: lo recuperado vuelve sin ella, y lo
\t\t\t// destructivo pedirá aprobación expresa nueva.
\t\t\tt.Peticion.ConAprobacion = false
""",
            """\t\t\tt = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion}
\t\t\t// La aprobación no sobrevive al proceso que la vio
\t\t\t// nacer: lo recuperado vuelve sin ella. La vuelta
\t\t\t// existe (S-06): la puerta acepta la aprobación
\t\t\t// expresa nueva del registro también para escribir,
\t\t\t// no solo para lo destructivo.
\t\t\tt.Peticion.ConAprobacion = false
""",
        ),
    ],
    "internal/security/security_test.go": [
        (
            """\tap.Conceder("prueba.herramienta", "cmd-1", "con clave")
\tif v := p.Autorizar(pet, h, ""); v.Permitido {
\t\tt.Fatal("sin clave no se casa con una aprobación con clave")
\t}
}
""",
            """\tap.Conceder("prueba.herramienta", "cmd-1", "con clave")
\tif v := p.Autorizar(pet, h, ""); v.Permitido {
\t\tt.Fatal("sin clave no se casa con una aprobación con clave")
\t}
}

// S-04: la lista negra se aplica — una herramienta prohibida no
// pasa ni con la bandera de la petición ni con aprobación
// expresa, ni siquiera para leer.
func TestListaNegraSeAplica(t *testing.T) {
\tpol := PoliticaDeLaCasa()
\tpol.Prohibidas["prueba.herramienta"] = true
\tap := NuevasAprobaciones()
\tp := NuevaPuerta(pol, ap)
\tpet := contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}
\tap.Conceder("prueba.herramienta", "cmd-1", "concedida pero prohibida")
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoDestructivo), "cmd-1"); v.Permitido {
\t\tt.Fatal("la lista negra debe ganar a la aprobación expresa")
\t}
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoLectura), ""); v.Permitido {
\t\tt.Fatal("la lista negra también cierra la lectura")
\t}
}

// S-06: la delegación vive en el registro — una petición sin la
// bandera (la de Muse, o una recuperada tras un reinicio)
// puede escribir y destruir si Esequiel dejó su aprobación
// expresa; y la destructiva delegada también se consume.
func TestDelegacionDesdeElRegistro(t *testing.T) {
\tap := NuevasAprobaciones()
\tp := NuevaPuerta(PoliticaDeLaCasa(), ap)
\tpet := contrato.Peticion{Quien: contrato.QuienMuse} // sin ConAprobacion
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoEscritura), ""); v.Permitido {
\t\tt.Fatal("sin bandera ni expresa, escribir no debe pasar")
\t}
\tap.Conceder("prueba.herramienta", "", "delegación de escritura")
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoEscritura), ""); !v.Permitido {
\t\tt.Fatal("con la expresa vigente, la escritura delegada debe pasar")
\t}
\tap.Conceder("prueba.herramienta", "cmd-9", "delegación destructiva")
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoDestructivo), "cmd-9"); !v.Permitido {
\t\tt.Fatal("con la expresa, lo destructivo delegado debe pasar")
\t}
\tif v := p.Autorizar(pet, herramientaDePrueba(tools.PermisoDestructivo), "cmd-9"); v.Permitido {
\t\tt.Fatal("la expresa delegada también se consume: una aprobación, una ejecución")
\t}
}
""",
        ),
    ],
    "internal/planner/executor_test.go": [
        (
            """\tif len(diario) != 1 || diario[0] != 2 {
\t\tt.Fatalf("el diario anota el paso 2 al terminar: %v", diario)
\t}
}
""",
            """\tif len(diario) != 1 || diario[0] != 2 {
\t\tt.Fatalf("el diario anota el paso 2 al terminar: %v", diario)
\t}
}

// bancoFrente1 monta un registro con una herramienta que
// escribe, una de lectura que hace de verificación con la
// salida dada, y el remoto.comando.
func bancoFrente1(salidaVerif string) (*tools.Registro, *security.Aprobaciones) {
\tregistro := tools.NuevoRegistro()
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "prueba.escribir",
\t\tPermisoH: tools.PermisoEscritura,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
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
\tregistro.DebeRegistrar(tools.HerramientaFunc{
\t\tNombreH:  "remoto.comando",
\t\tPermisoH: tools.PermisoDestructivo,
\t\tFuncion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
\t\t\treturn tools.Resultado{Texto: "remoto hecho"}, nil
\t\t},
\t})
\treturn registro, security.NuevasAprobaciones()
}

var petAprobada = contrato.Peticion{Quien: contrato.QuienEsequiel, ConAprobacion: true}

// S-01: un paso que escribe sin verificación declarada no se
// da por hecho; con verificación cuyo efecto no aparece en la
// salida, tampoco; con el efecto presente, el plan cierra.
func TestEscribirExigeVerificacionConEfecto(t *testing.T) {
\tregistro, ap := bancoFrente1("el archivo existe")
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)

\tsin := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "sin", Pasos: []Paso{
\t\t{Herramienta: "prueba.escribir"},
\t}})
\tif sin.Completo {
\t\tt.Fatal("escribir sin verificación no debe completar el plan")
\t}
\tsinEfecto := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "sin efecto", Pasos: []Paso{
\t\t{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo NO existe"},
\t}})
\tif sinEfecto.Completo {
\t\tt.Fatal("una verificación cuya salida no contiene el efecto esperado no debe completar el plan")
\t}
\tcon := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "con", Pasos: []Paso{
\t\t{Herramienta: "prueba.escribir", VerificarCon: "prueba.leer", VerificarEspera: "el archivo existe"},
\t}})
\tif !con.Completo {
\t\tt.Fatalf("con la verificación y su efecto, el plan debe completarse: %+v", con)
\t}
}

// S-02: en remoto.comando la aprobación es para el comando
// real: una clave declarada que no es el comando detiene el
// paso sin consumir la aprobación, la aprobación de un comando
// no abre otro, y el comando aprobado pasa tal cual.
func TestRemotoComandoClaveEsElComando(t *testing.T) {
\tregistro, ap := bancoFrente1("ok")
\tej := NuevoEjecutor(registro, security.NuevaPuerta(security.PoliticaDeLaCasa(), ap), nil, nil)
\tap.Conceder("remoto.comando", "ls /Igor", "el comando aprobado")

\tmentira := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "mentira", Pasos: []Paso{
\t\t{Herramienta: "remoto.comando", ClaveAccion: "ls /Igor",
\t\t\tArgumentos:   tools.Argumentos{"comando": "rm -rf /Igor"},
\t\t\tVerificarCon: "prueba.leer", VerificarEspera: "ok"},
\t}})
\tif mentira.Completo {
\t\tt.Fatal("una clave que no es el comando real no debe ejecutar nada")
\t}
\totro := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "otro", Pasos: []Paso{
\t\t{Herramienta: "remoto.comando",
\t\t\tArgumentos:   tools.Argumentos{"comando": "cat /Igor/config.json"},
\t\t\tVerificarCon: "prueba.leer", VerificarEspera: "ok"},
\t}})
\tif otro.Completo {
\t\tt.Fatal("la aprobación de un comando no abre otro comando")
\t}
\treal := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "real", Pasos: []Paso{
\t\t{Herramienta: "remoto.comando",
\t\t\tArgumentos:   tools.Argumentos{"comando": "ls /Igor"},
\t\t\tVerificarCon: "prueba.leer", VerificarEspera: "ok"},
\t}})
\tif !real.Completo {
\t\tt.Fatalf("el comando aprobado, declarado tal cual, debe ejecutarse: %+v", real)
\t}
}
""",
        ),
    ],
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


for ruta_rel, pares in PARES.items():
    aplicar(ruta_rel, pares)
print("Frente 1 aplicado: S-06, S-03, S-02, S-01, S-04.")
