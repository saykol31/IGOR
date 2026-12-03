#!/usr/bin/env python3
# Parche Frente 2 — Que ningún efecto se repita ni se pierda
# (S-05, C-08, C-06, C-05, C-07)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en 66fd3bc (Frentes 0 y 1 ya aplicados).
#
#   S-05  executor.go + worker.go: el diario devuelve error y el
#         ejecutor lo honra — si anotar un paso hecho falla, el
#         plan se detiene ahí (la tarea queda fallida y visible)
#         en vez de seguir con un efecto sin anotar que se
#         repetiría al recuperar. El trabajador ya no se traga
#         el error de AnotarPaso.
#   C-08  status.go + worker.go + tasks.go: el cierre de un
#         trabajo completo es UNA escritura (reclamada →
#         verificada, sin estado intermedio), y la recuperación
#         rescata lo que un corte viejo dejó en «ejecutada»
#         pasándolo a en_espera, a fallo de Esequiel — sin
#         devolverlo a la cola, porque sus efectos pueden
#         haber ocurrido.
#   C-06  memory.go + coordinator.go: con el cercado levantado,
#         la época 0 ya no es un pase libre; y el coordinador
#         comprueba el arrendamiento (igualdad + caducidad) en
#         el punto de escritura de las palabras del cerebro —
#         la memoria no puede consultar el arrendamiento sin
#         ciclo de paquetes, así que la consulta vive donde se
#         escribe.
#   C-05  scheduler.go + lifecycle.go: el calendario de las
#         vigilias se persiste en data/vigilias.json. Un
#         reinicio ya no retrasa cada vigilia un periodo: la
#         vencida durante el apagón se debe y corre al primer
#         tic tras arrancar.
#   C-07  monitor.go + coordinator.go + ejecutar_ingreso.go: el
#         avisador se fija y se lee bajo llave (RWMutex) en el
#         monitor y en el coordinador, y todas las alertas del
#         coordinador salen por un único camino (avisar). La
#         fijación tras el arranque deja de ser una carrera.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente2.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "jobs" / "worker.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/planner/executor.go": [
        (
            """func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int)) Informe {
""",
            """func (e *Ejecutor) EjecutarConDiario(ctx context.Context, pet contrato.Peticion, plan TareaPlan, yaHechos int, diario func(hechos int) error) Informe {
""",
        ),
        (
            """\t\tif diario != nil {
\t\t\tdiario(i + 1)
\t\t}
""",
            """\t\tif diario != nil {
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
""",
        ),
    ],
    "internal/jobs/worker.go": [
        (
            """\tinf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan, trabajo.PasosHechos,
\t\tfunc(hechos int) { _ = t.cola.AnotarPaso(ctx, id, hechos) })
""",
            """\tinf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan, trabajo.PasosHechos,
\t\tfunc(hechos int) error { return t.cola.AnotarPaso(ctx, id, hechos) })
""",
        ),
        (
            """\tif inf.Completo {
\t\t_, _ = t.cola.MarcarEjecutada(ctx, id, inf.Texto())
\t\t_, _ = t.cola.MarcarVerificada(ctx, id, "plan completo y verificado paso a paso")
""",
            """\tif inf.Completo {
\t\t// El cierre es UNA escritura (C-08): reclamada →
\t\t// verificada, sin estado intermedio que un corte
\t\t// pudiera dejar huérfano.
\t\t_, _ = t.cola.MarcarCompleta(ctx, id, "plan completo y verificado paso a paso")
""",
        ),
    ],
    "internal/jobs/status.go": [
        (
            """// MarcarVerificada cierra el ciclo: ejecutada → verificada.
func (c *Cola) MarcarVerificada(ctx context.Context, id int64, detalle string) (bool, error) {
\treturn c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaVerificada, detalle)
}
""",
            """// MarcarVerificada cierra el ciclo: ejecutada → verificada.
func (c *Cola) MarcarVerificada(ctx context.Context, id int64, detalle string) (bool, error) {
\treturn c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaEjecutada, memory.TareaVerificada, detalle)
}

// MarcarCompleta cierra el ciclo en UNA escritura (C-08):
// reclamada → verificada, sin pasar por «ejecutada». El estado
// intermedio era una ventana: un corte entre las dos marcas
// dejaba la tarea ejecutada para siempre, sin verificar y sin
// que nadie la retomara.
func (c *Cola) MarcarCompleta(ctx context.Context, id int64, detalle string) (bool, error) {
\treturn c.memoria.CambiarEstadoTarea(ctx, id, memory.TareaReclamada, memory.TareaVerificada, detalle)
}
""",
        ),
    ],
    "internal/memory/tasks.go": [
        (
            """// RecuperarReclamadas devuelve a pendiente las tareas que un
// proceso muerto dejó reclamadas (R-5): su plan persistido y su
// diario las hacen recuperables sin repetir pasos. Devuelve
// cuántas se recuperaron.
func (a *Almacen) RecuperarReclamadas(ctx context.Context) (int64, error) {
\tvar n int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
\t\t\tTareaPendiente, ahora(), TareaReclamada)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tn, err = res.RowsAffected()
\t\treturn err
\t})
\treturn n, err
}
""",
            """// RecuperarReclamadas devuelve a pendiente las tareas que un
// proceso muerto dejó reclamadas (R-5): su plan persistido y su
// diario las hacen recuperables sin repetir pasos. Y rescata
// las que un corte dejó en «ejecutada» (C-08): no vuelven a la
// cola — sus efectos pueden haber ocurrido —, pasan a
// en_espera, a fallo de Esequiel. Ningún estado queda sin
// salida. Devuelve cuántas se movieron en total.
func (a *Almacen) RecuperarReclamadas(ctx context.Context) (int64, error) {
\tvar n int64
\terr := a.escribir(ctx, func(db *sql.DB) error {
\t\tres, err := db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
\t\t\tTareaPendiente, ahora(), TareaReclamada)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tn, err = res.RowsAffected()
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\tres, err = db.ExecContext(ctx,
\t\t\t`UPDATE tasks SET status = ?, updated_at = ? WHERE status = ?`,
\t\t\tTareaEnEspera, ahora(), TareaEjecutada)
\t\tif err != nil {
\t\t\treturn err
\t\t}
\t\thuerfanas, err := res.RowsAffected()
\t\tn += huerfanas
\t\treturn err
\t})
\treturn n, err
}
""",
        ),
    ],
    "internal/memory/memory.go": [
        (
            """// ComprobarEpoca valida el token de cercado de una escritura.
func (a *Almacen) ComprobarEpoca(epoca uint64) error {
\tif epoca != 0 && epoca < a.epocaMinima.Load() {
\t\treturn fmt.Errorf("escritura rechazada: época %d vieja (mínima %d)", epoca, a.epocaMinima.Load())
\t}
\treturn nil
}
""",
            """// ComprobarEpoca valida el token de cercado de una escritura.
// Con el cercado levantado (época mínima > 0), la época 0 ya
// no es un pase libre (C-06): «sin época» no es un token, y una
// escritura de pensamiento sin época se rechaza igual que una
// vieja. Sin cercado (mínima 0: Igor en modo script, sin cerebro
// al que relevar), la época 0 sigue valiendo.
func (a *Almacen) ComprobarEpoca(epoca uint64) error {
\tminima := a.epocaMinima.Load()
\tif epoca < minima {
\t\treturn fmt.Errorf("escritura rechazada: época %d vieja (mínima %d)", epoca, minima)
\t}
\treturn nil
}
""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\tif convID != 0 {
\t\tif c.epoca != 0 {
\t\t\t// Las palabras del cerebro escriben con su época
\t\t\t// (R-5): si ya fue relevado, la memoria las rechaza.
\t\t\tif _, err := c.memoria.AnotarMensajeConEpoca(ctx, c.epoca, convID, "igor", respuesta); err != nil {
\t\t\t\tc.log.Aviso("coordinador: respuesta no anotada: %v", err)
\t\t\t}
\t\t} else {
\t\t\t_, _ = c.memoria.AnotarMensaje(ctx, convID, "igor", respuesta)
\t\t}
\t}
""",
            """\tif convID != 0 {
\t\tswitch {
\t\tcase c.epoca == 0:
\t\t\t// Sin cerebro que haya hablado (modo script), no
\t\t\t// hay época que cercar: la respuesta es de la casa.
\t\t\t_, _ = c.memoria.AnotarMensaje(ctx, convID, "igor", respuesta)
\t\tcase c.arrend != nil && !c.arrend.Vigente(c.epoca):
\t\t\t// La época ya no está vigente (C-06): el
\t\t\t// arrendamiento caducó o el titular cambió. La
\t\t\t// memoria no puede consultar el arrendamiento
\t\t\t// sin un ciclo de paquetes, así que igualdad y
\t\t\t// caducidad se comprueban aquí, en el punto de
\t\t\t// escritura: las palabras de un cerebro relevado
\t\t\t// no se anotan por ninguna vía.
\t\t\tc.log.Aviso("coordinador: respuesta no anotada: la época %d ya no está vigente", c.epoca)
\t\tdefault:
\t\t\t// Las palabras del cerebro escriben con su época
\t\t\t// (R-5): si ya fue relevado, la memoria las rechaza.
\t\t\tif _, err := c.memoria.AnotarMensajeConEpoca(ctx, c.epoca, convID, "igor", respuesta); err != nil {
\t\t\t\tc.log.Aviso("coordinador: respuesta no anotada: %v", err)
\t\t\t}
\t\t}
\t}
""",
        ),
        (
            """\t// avisador es el difusor del flujo 2 (R-6): por él salen las
\t// alertas de las instantáneas, como las del monitor.
\tavisador monitor.Avisador
}
""",
            """\t// avisador es el difusor del flujo 2 (R-6): por él salen las
\t// alertas de las instantáneas, como las del monitor. Se lee
\t// y se fija bajo muAvisador (C-07): el difusor se conecta
\t// después del arranque, con los servicios ya corriendo.
\tavisador   monitor.Avisador
\tmuAvisador sync.RWMutex
}
""",
        ),
        (
            """// FijarAvisador conecta el difusor (el flujo 2): las alertas
// de las instantáneas salen por él, igual que las del monitor
// (R-6).
func (c *Coordinador) FijarAvisador(a monitor.Avisador) { c.avisador = a }
""",
            """// FijarAvisador conecta el difusor (el flujo 2): las alertas
// de las instantáneas salen por él, igual que las del monitor
// (R-6). La fijación va bajo llave (C-07): llega después del
// arranque, mientras los ciclos de fondo ya pueden avisar.
func (c *Coordinador) FijarAvisador(a monitor.Avisador) {
\tc.muAvisador.Lock()
\tdefer c.muAvisador.Unlock()
\tc.avisador = a
}

// avisar entrega una alerta al difusor si está conectado: es
// el único camino de salida de las alertas del coordinador,
// y lee el avisador bajo la misma llave que lo fija (C-07).
func (c *Coordinador) avisar(a monitor.Alerta) {
\tc.muAvisador.RLock()
\tav := c.avisador
\tc.muAvisador.RUnlock()
\tif av != nil {
\t\tav.Avisar(a)
\t}
}
""",
        ),
        (
            """\t// Las alertas salen también al difusor (R-6): el flujo 2 no
\t// espera a que pregunten; Igor llama.
\tif c.avisador != nil {
\t\tfor _, a := range alertas {
\t\t\tc.avisador.Avisar(a)
\t\t}
\t}
""",
            """\t// Las alertas salen también al difusor (R-6): el flujo 2 no
\t// espera a que pregunten; Igor llama.
\tfor _, a := range alertas {
\t\tc.avisar(a)
\t}
""",
        ),
        (
            """\t\t_ = c.memoria.Aprender(ctx, "inventarios", resumen, "inventario")
\t\tif c.avisador != nil {
\t\t\tc.avisador.Avisar(monitor.Alerta{
\t\t\t\tNivel:  monitor.NivelInfo,
\t\t\t\tTitulo: "Inventario de fotos listo",
\t\t\t\tDetalle: fmt.Sprintf("%d registradas, %d huérfanas: %d ya en Immich, %d únicas, %d raras",
\t\t\t\t\tinv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras),
\t\t\t})
\t\t}
""",
            """\t\t_ = c.memoria.Aprender(ctx, "inventarios", resumen, "inventario")
\t\tc.avisar(monitor.Alerta{
\t\t\tNivel:  monitor.NivelInfo,
\t\t\tTitulo: "Inventario de fotos listo",
\t\t\tDetalle: fmt.Sprintf("%d registradas, %d huérfanas: %d ya en Immich, %d únicas, %d raras",
\t\t\t\tinv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras),
\t\t})
""",
        ),
        (
            """\t\t_ = c.memoria.Aprender(ctx, "inventarios", remote.ResumenIngreso(ing), "ingreso")
\t\tif c.avisador != nil {
\t\t\tc.avisador.Avisar(monitor.Alerta{
\t\t\t\tNivel:  monitor.NivelInfo,
\t\t\t\tTitulo: "Ingreso de fotos terminado",
\t\t\t\tDetalle: fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
\t\t\t\t\ting.Subidas, ing.YaEstaban, ing.Fallidas),
\t\t\t})
\t\t}
""",
            """\t\t_ = c.memoria.Aprender(ctx, "inventarios", remote.ResumenIngreso(ing), "ingreso")
\t\tc.avisar(monitor.Alerta{
\t\t\tNivel:  monitor.NivelInfo,
\t\t\tTitulo: "Ingreso de fotos terminado",
\t\t\tDetalle: fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
\t\t\t\ting.Subidas, ing.YaEstaban, ing.Fallidas),
\t\t})
""",
        ),
    ],
    "internal/core/ejecutar_ingreso.go": [
        (
            """\tif c.avisador != nil {
\t\tc.avisador.Avisar(monitor.Alerta{
\t\t\tNivel:   monitor.NivelInfo,
\t\t\tTitulo:  "Ingreso de fotos lanzado",
\t\t\tDetalle: "La mano está pasando las únicas a Immich; la cuenta y la comprobación llegan al cerrar el ciclo.",
\t\t})
\t}
""",
            """\tc.avisar(monitor.Alerta{
\t\tNivel:   monitor.NivelInfo,
\t\tTitulo:  "Ingreso de fotos lanzado",
\t\tDetalle: "La mano está pasando las únicas a Immich; la cuenta y la comprobación llegan al cerrar el ciclo.",
\t})
""",
        ),
        (
            """func (c *Coordinador) avisarFalloCiclo(detalle string) {
\tif c.avisador != nil {
\t\tc.avisador.Avisar(monitor.Alerta{
\t\t\tNivel:   monitor.NivelActuar,
\t\t\tTitulo:  "Ciclo de ingreso de fotos incompleto",
\t\t\tDetalle: detalle,
\t\t})
\t}
""",
            """func (c *Coordinador) avisarFalloCiclo(detalle string) {
\tc.avisar(monitor.Alerta{
\t\tNivel:   monitor.NivelActuar,
\t\tTitulo:  "Ciclo de ingreso de fotos incompleto",
\t\tDetalle: detalle,
\t})
""",
        ),
        (
            """\tif c.avisador != nil {
\t\tc.avisador.Avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
\t}
\tc.log.Evento("ingreso", titulo+": "+detalle)
""",
            """\tc.avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
\tc.log.Evento("ingreso", titulo+": "+detalle)
""",
        ),
    ],
    "internal/monitor/monitor.go": [
        (
            """import (
\t"context"
\t"time"
)
""",
            """import (
\t"context"
\t"sync"
\t"time"
)
""",
        ),
        (
            """type Monitor struct {
\tbitacora Registro
\tchequeo  ChequeoSalud
\tavisador Avisador
\tperiodo  time.Duration
}
""",
            """type Monitor struct {
\tbitacora Registro
\tchequeo  ChequeoSalud
\t// avisador se fija y se lee bajo mu (C-07): el difusor se
\t// conecta después del arranque, con la vigilia ya corriendo.
\tavisador Avisador
\tmu       sync.RWMutex
\tperiodo  time.Duration
}
""",
        ),
        (
            """// FijarAvisador conecta el canal de avisos (el flujo 2) una vez
// creado el difusor: el monitor nace con el arranque y el difusor
// llega con la capa de comunicación.
func (m *Monitor) FijarAvisador(a Avisador) { m.avisador = a }
""",
            """// FijarAvisador conecta el canal de avisos (el flujo 2) una vez
// creado el difusor: el monitor nace con el arranque y el difusor
// llega con la capa de comunicación. La fijación va bajo llave
// (C-07): la vigilia puede estar avisando en el mismo instante.
func (m *Monitor) FijarAvisador(a Avisador) {
\tm.mu.Lock()
\tdefer m.mu.Unlock()
\tm.avisador = a
}
""",
        ),
        (
            """\tfor _, s := range salud.Servicios {
\t\tif s.Estado == "caido" && m.avisador != nil {
\t\t\tm.avisador.Avisar(Alerta{Nivel: NivelVigilar,
\t\t\t\tTitulo:  "Servicio caído: " + s.Nombre,
\t\t\t\tDetalle: s.Detalle})
\t\t}
\t}
""",
            """\tm.mu.RLock()
\tavisador := m.avisador
\tm.mu.RUnlock()
\tfor _, s := range salud.Servicios {
\t\tif s.Estado == "caido" && avisador != nil {
\t\t\tavisador.Avisar(Alerta{Nivel: NivelVigilar,
\t\t\t\tTitulo:  "Servicio caído: " + s.Nombre,
\t\t\t\tDetalle: s.Detalle})
\t\t}
\t}
""",
        ),
    ],
    "internal/scheduler/scheduler.go": [
        (
            """import (
\t"context"
\t"time"

\t"igor/internal/contrato"
\t"igor/internal/jobs"
)
""",
            """import (
\t"context"
\t"encoding/json"
\t"os"
\t"time"

\t"igor/internal/contrato"
\t"igor/internal/jobs"
)
""",
        ),
        (
            """type PlanificadorVigilias struct {
\tcola     *jobs.Cola
\tvigilias []Vigilia
\tbitacora Registro
}
""",
            """type PlanificadorVigilias struct {
\tcola     *jobs.Cola
\tvigilias []Vigilia
\tbitacora Registro
\t// rutaEstado es dónde vive el calendario persistido de las
\t// vigilias (C-05); vacía = calendario solo en RAM.
\trutaEstado string
}
""",
        ),
        (
            """// NuevoPlanificador crea el planificador de vigilias.
func NuevoPlanificador(c *jobs.Cola, v []Vigilia, b Registro) *PlanificadorVigilias {
\treturn &PlanificadorVigilias{cola: c, vigilias: v, bitacora: b}
}
""",
            """// NuevoPlanificador crea el planificador de vigilias.
func NuevoPlanificador(c *jobs.Cola, v []Vigilia, b Registro) *PlanificadorVigilias {
\treturn &PlanificadorVigilias{cola: c, vigilias: v, bitacora: b}
}

// NuevoPlanificadorConEstado crea el planificador con el
// calendario persistido en la ruta dada (C-05): las próximas
// corridas sobreviven al proceso.
func NuevoPlanificadorConEstado(c *jobs.Cola, v []Vigilia, b Registro, rutaEstado string) *PlanificadorVigilias {
\tp := NuevoPlanificador(c, v, b)
\tp.rutaEstado = rutaEstado
\treturn p
}
""",
        ),
        (
            """// Servir corre los relojes de todas las vigilias hasta cancelar.
// Cada vigilia espera su periodo completo antes de la primera
// corrida: Igor no nace atosigando; la primera revisión la pide
// una persona o llega a su hora.
func (p *PlanificadorVigilias) Servir(ctx context.Context) {
\tproximas := make([]time.Time, len(p.vigilias))
\tahora := time.Now()
\tfor i, v := range p.vigilias {
\t\tproximas[i] = ahora.Add(v.Periodo)
\t\t_ = v
\t}
\treloj := time.NewTicker(time.Minute)
\tdefer reloj.Stop()
\tfor {
\t\tselect {
\t\tcase <-ctx.Done():
\t\t\treturn
\t\tcase ahora := <-reloj.C:
\t\t\tfor i, v := range p.vigilias {
\t\t\t\tif ahora.Before(proximas[i]) {
\t\t\t\t\tcontinue
\t\t\t\t}
\t\t\t\tproximas[i] = ahora.Add(v.Periodo)
\t\t\t\tp.encolar(ctx, v)
\t\t\t}
\t\t}
\t}
}
""",
            """// Servir corre los relojes de todas las vigilias hasta cancelar.
// Igor no nace atosigando: la primera vez de la casa cada vigilia
// espera su periodo completo; después manda el calendario
// guardado (C-05) y un reinicio no retrasa ninguna vigilia.
func (p *PlanificadorVigilias) Servir(ctx context.Context) {
\tproximas := make([]time.Time, len(p.vigilias))
\tahora := time.Now()
\t// El calendario sobrevive al proceso (C-05): las próximas
\t// corridas se levantan del estado guardado. Una vigilia
\t// vencida durante el apagón se debe: corre al primer tic,
\t// no un periodo después. Solo sin estado (la primera vez
\t// de la casa) cada vigilia espera su periodo completo.
\tguardadas := p.cargarCalendario()
\tfor i, v := range p.vigilias {
\t\tif t, ok := guardadas[v.Nombre]; ok {
\t\t\tproximas[i] = t
\t\t} else {
\t\t\tproximas[i] = ahora.Add(v.Periodo)
\t\t}
\t}
\treloj := time.NewTicker(time.Minute)
\tdefer reloj.Stop()
\tfor {
\t\tselect {
\t\tcase <-ctx.Done():
\t\t\treturn
\t\tcase ahora := <-reloj.C:
\t\t\tfor i, v := range p.vigilias {
\t\t\t\tif ahora.Before(proximas[i]) {
\t\t\t\t\tcontinue
\t\t\t\t}
\t\t\t\tproximas[i] = ahora.Add(v.Periodo)
\t\t\t\tp.guardarCalendario(proximas)
\t\t\t\tp.encolar(ctx, v)
\t\t\t}
\t\t}
\t}
}

// cargarCalendario lee las próximas corridas guardadas (nombre
// → instante). Sin archivo o ilegible, devuelve el mapa vacío:
// la casa arranca su calendario de cero, como la primera vez.
func (p *PlanificadorVigilias) cargarCalendario() map[string]time.Time {
\tsalida := map[string]time.Time{}
\tif p.rutaEstado == "" {
\t\treturn salida
\t}
\tcrudo, err := os.ReadFile(p.rutaEstado)
\tif err != nil {
\t\treturn salida
\t}
\tvar guardado map[string]string
\tif json.Unmarshal(crudo, &guardado) != nil {
\t\treturn salida
\t}
\tfor nombre, texto := range guardado {
\t\tif t, err := time.Parse(time.RFC3339, texto); err == nil {
\t\t\tsalida[nombre] = t
\t\t}
\t}
\treturn salida
}

// guardarCalendario persiste las próximas corridas. Un fallo al
// guardar se anota y no detiene las vigilias: el calendario en
// RAM sigue mandando hasta el próximo reinicio.
func (p *PlanificadorVigilias) guardarCalendario(proximas []time.Time) {
\tif p.rutaEstado == "" {
\t\treturn
\t}
\tguardado := map[string]string{}
\tfor i, v := range p.vigilias {
\t\tguardado[v.Nombre] = proximas[i].UTC().Format(time.RFC3339)
\t}
\tcrudo, err := json.Marshal(guardado)
\tif err == nil {
\t\terr = os.WriteFile(p.rutaEstado, crudo, 0o644)
\t}
\tif err != nil && p.bitacora != nil {
\t\tp.bitacora.Error("vigilias: guardar el calendario: %v", err)
\t}
}
""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\t\tscheduler.NuevoPlanificador(cola, scheduler.VigiliasDeLaCasa(), log).Servir(ctx)
""",
            """\t\tscheduler.NuevoPlanificadorConEstado(cola, scheduler.VigiliasDeLaCasa(), log,
\t\t\tfilepath.Join(cfg.DirDatos(), "vigilias.json")).Servir(ctx)
""",
        ),
    ],
    "internal/planner/executor_test.go": [
        (
            """import (
\t"context"
\t"testing"
""",
            """import (
\t"context"
\t"fmt"
\t"testing"
""",
        ),
        (
            """\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 1,
\t\tfunc(hechos int) { diario = append(diario, hechos) })
""",
            """\tinf := ej.EjecutarConDiario(context.Background(), contrato.Peticion{Quien: contrato.QuienSistema}, plan, 1,
\t\tfunc(hechos int) error { diario = append(diario, hechos); return nil })
""",
        ),
        (
            """\treal := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "real", Pasos: []Paso{
\t\t{Herramienta: "remoto.comando",
\t\t\tArgumentos:   tools.Argumentos{"comando": "ls /Igor"},
\t\t\tVerificarCon: "prueba.leer", VerificarEspera: "ok"},
\t}})
\tif !real.Completo {
\t\tt.Fatalf("el comando aprobado, declarado tal cual, debe ejecutarse: %+v", real)
\t}
}
""",
            """\treal := ej.Ejecutar(context.Background(), petAprobada, TareaPlan{Titulo: "real", Pasos: []Paso{
\t\t{Herramienta: "remoto.comando",
\t\t\tArgumentos:   tools.Argumentos{"comando": "ls /Igor"},
\t\t\tVerificarCon: "prueba.leer", VerificarEspera: "ok"},
\t}})
\tif !real.Completo {
\t\tt.Fatalf("el comando aprobado, declarado tal cual, debe ejecutarse: %+v", real)
\t}
}

// S-05: si el diario no puede anotar un paso hecho, el plan se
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
        ),
    ],
    "internal/memory/memory_test.go": [
        (
            """func TestCercadoDeEpoca(t *testing.T) {
\ta := abrirPrueba(t)
\ta.FijarEpocaMinima(3)
\tif err := a.ComprobarEpoca(2); err == nil {
\t\tt.Fatal("una época vieja debe ser rechazada")
\t}
\tif err := a.ComprobarEpoca(3); err != nil {
\t\tt.Fatalf("la época vigente debe pasar: %v", err)
\t}
}
""",
            """func TestCercadoDeEpoca(t *testing.T) {
\ta := abrirPrueba(t)
\ta.FijarEpocaMinima(3)
\tif err := a.ComprobarEpoca(2); err == nil {
\t\tt.Fatal("una época vieja debe ser rechazada")
\t}
\tif err := a.ComprobarEpoca(3); err != nil {
\t\tt.Fatalf("la época vigente debe pasar: %v", err)
\t}
\t// C-06: con el cercado levantado, «sin época» no es un pase.
\tif err := a.ComprobarEpoca(0); err == nil {
\t\tt.Fatal("con cercado, la época 0 debe ser rechazada")
\t}
}

// C-08: una tarea que un corte dejó en «ejecutada» no se queda
// sin salida: la recuperación la pasa a en_espera, a fallo de
// Esequiel, sin devolverla a la cola (sus efectos pueden haber
// ocurrido ya).
func TestRecuperarEjecutadaNoQuedaHuerfana(t *testing.T) {
\ta := abrirPrueba(t)
\tctx := context.Background()
\tid, err := a.CrearTareaConPlan(ctx, "Cortada", "objetivo", `{"titulo":"Cortada"}`)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif _, err := a.ReclamarTarea(ctx, id); err != nil {
\t\tt.Fatal(err)
\t}
\tif _, err := a.CambiarEstadoTarea(ctx, id, TareaReclamada, TareaEjecutada, "hecha, sin verificar"); err != nil {
\t\tt.Fatal(err)
\t}
\tif _, err := a.RecuperarReclamadas(ctx); err != nil {
\t\tt.Fatal(err)
\t}
\ttarea, err := a.ObtenerTarea(ctx, id)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif tarea.Estado != TareaEnEspera {
\t\tt.Fatalf("la ejecutada huérfana debe quedar en espera, no en %q", tarea.Estado)
\t}
}
""",
        ),
    ],
}

NUEVOS = {
    "internal/scheduler/scheduler_test.go": """package scheduler

import (
\t"path/filepath"
\t"testing"
\t"time"
)

// C-05: el calendario de las vigilias sobrevive al proceso: lo
// que un planificador guarda, el siguiente lo levanta tal cual.
func TestCalendarioSobreviveAlProceso(t *testing.T) {
\truta := filepath.Join(t.TempDir(), "vigilias.json")
\tvigilias := VigiliasDeLaCasa()
\tinstantes := []time.Time{
\t\ttime.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC),
\t\ttime.Date(2027, 1, 1, 9, 0, 0, 0, time.UTC),
\t}
\tp := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
\tp.guardarCalendario(instantes)

\tq := NuevoPlanificadorConEstado(nil, vigilias, nil, ruta)
\tcargado := q.cargarCalendario()
\tfor i, v := range vigilias {
\t\tif !cargado[v.Nombre].Equal(instantes[i]) {
\t\t\tt.Fatalf("la vigilia %s no recuperó su hora: %v", v.Nombre, cargado[v.Nombre])
\t\t}
\t}
}

// C-05: sin archivo de estado, el calendario nace vacío y la
// primera corrida espera su periodo, como la primera vez.
func TestCalendarioSinArchivoNaceVacio(t *testing.T) {
\tp := NuevoPlanificadorConEstado(nil, VigiliasDeLaCasa(), nil,
\t\tfilepath.Join(t.TempDir(), "no-esta.json"))
\tif n := len(p.cargarCalendario()); n != 0 {
\t\tt.Fatalf("sin archivo, el calendario debe nacer vacío: %d entradas", n)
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
print("Frente 2 aplicado: S-05, C-08, C-06, C-05, C-07.")
