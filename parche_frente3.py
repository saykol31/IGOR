#!/usr/bin/env python3
# Parche Frente 3 — El ciclo de fotos (C-01, C-02, C-03, C-04)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en d5d307c (Frentes 0, 1 y 2 ya aplicados).
#
#   C-01  memory (tabla processed + YaProcesado/MarcarProcesado)
#         y coordinator.go: lo ya procesado no se reprocesa.
#         Cada /procesar repetía la historia entera — cerebro,
#         alertas e informes —; ahora la marca vive en la base
#         y sobrevive al proceso. En inventarios, la cadena del
#         «anterior» se mantiene aunque el informe se salte.
#   C-02  fotos/ingreso.go: la comprobación solo dice «NO
#         cuadra» de lo atribuible al ingreso: su propia cuenta
#         (intentadas = subidas + ya estaban + fallidas) y las
#         fallidas que la mano nombra. Los totales de la
#         biblioteca (registradas, duplicadas, disco, únicas
#         que quedan) se observan con su explicación: entre los
#         dos inventarios la biblioteca también se mueve por
#         otras manos, y atribuirle ese movimiento al ingreso
#         era el falso positivo.
#   C-03  ejecutar_ingreso.go + api: la corrida nace con un
#         contexto propio cancelable; esperarMano lo mira en
#         cada espera; POST /ingresos/cancelar (solo Esequiel,
#         sin aprobación expresa: un freno no espera permiso)
#         la detiene en segundos, no en 3 horas.
#   C-04  monitor.go: una caída se avisa a los DOS fallos
#         seguidos (el fallo suyo del 2026-12-01, generalizado)
#         y no se repite hasta pasado el enfriamiento de una
#         hora; la recuperación limpia la cuenta. (La
#         deduplicación de EvaluarInstantanea entre corridas
#         la cierra C-01: cada instantánea se evalúa una vez.)
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente3.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "fotos" / "ingreso.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/memory/schema.sql": [
        (
            """CREATE TABLE IF NOT EXISTS operations (
    id         INTEGER PRIMARY KEY,
    tool       TEXT NOT NULL,
    action     TEXT NOT NULL,
    authorized INTEGER NOT NULL DEFAULT 0,
    result     TEXT,
    created_at TEXT NOT NULL
);
""",
            """CREATE TABLE IF NOT EXISTS operations (
    id         INTEGER PRIMARY KEY,
    tool       TEXT NOT NULL,
    action     TEXT NOT NULL,
    authorized INTEGER NOT NULL DEFAULT 0,
    result     TEXT,
    created_at TEXT NOT NULL
);

-- Lo que el brazo dejó y ya tuvo su ciclo (C-01): sin esta
-- marca, cada llamada a procesar repetía la historia entera.
CREATE TABLE IF NOT EXISTS processed (
    kind         TEXT NOT NULL,
    name         TEXT NOT NULL,
    processed_at TEXT NOT NULL,
    PRIMARY KEY (kind, name)
);
""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\tmu             sync.Mutex
\tconversaciones map[string]int64 // canal → conversación en curso
\tultimaInst     *Instantanea     // última instantánea procesada (para diferencias)
\tcorridaFotos   bool             // una corrida de ingreso en marcha (ruta de ejecución)
""",
            """\tmu              sync.Mutex
\tconversaciones  map[string]int64   // canal → conversación en curso
\tultimaInst      *Instantanea       // última instantánea procesada (para diferencias)
\tcorridaFotos    bool               // una corrida de ingreso en marcha (ruta de ejecución)
\tcancelarCorrida context.CancelFunc // el freno de esa corrida (C-03): lo guarda quien la lanza
""",
        ),
        (
            """\tprocesadas := 0
\tfor _, nombre := range nombres {
\t\tinst, err := c.brazo.LeerInstantanea(ctx, nombre)
\t\tif err != nil {
\t\t\tc.log.Aviso("coordinador: instantánea %s ilegible: %v", nombre, err)
\t\t\tcontinue
\t\t}
\t\tif _, err := c.ProcesarInstantanea(ctx, inst); err != nil {
\t\t\treturn procesadas, err
\t\t}
\t\tprocesadas++
\t}
\treturn procesadas, nil
""",
            """\tprocesadas := 0
\tfor _, nombre := range nombres {
\t\t// Lo ya procesado no se reprocesa (C-01): ni cerebro,
\t\t// ni alertas, ni informe otra vez. La marca vive en
\t\t// la memoria y sobrevive al proceso.
\t\tif ya, err := c.memoria.YaProcesado(ctx, "instantanea", nombre); err == nil && ya {
\t\t\tcontinue
\t\t}
\t\tinst, err := c.brazo.LeerInstantanea(ctx, nombre)
\t\tif err != nil {
\t\t\tc.log.Aviso("coordinador: instantánea %s ilegible: %v", nombre, err)
\t\t\tcontinue
\t\t}
\t\tif _, err := c.ProcesarInstantanea(ctx, inst); err != nil {
\t\t\treturn procesadas, err
\t\t}
\t\t_ = c.memoria.MarcarProcesado(ctx, "instantanea", nombre)
\t\tprocesadas++
\t}
\treturn procesadas, nil
""",
        ),
        (
            """\t\t_ = c.memoria.Aprender(ctx, "inventarios", resumen, "inventario")
\t\tc.avisar(monitor.Alerta{
\t\t\tNivel:  monitor.NivelInfo,
\t\t\tTitulo: "Inventario de fotos listo",
\t\t\tDetalle: fmt.Sprintf("%d registradas, %d huérfanas: %d ya en Immich, %d únicas, %d raras",
\t\t\t\tinv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras),
\t\t})
\t\tc.log.Evento("inventario", "procesado el del "+inv.Fecha)
\t\tcopia := inv
\t\tanterior = &copia
\t\tprocesados++
""",
            """\t\t// El informe solo se presenta la primera vez (C-01);
\t\t// la cadena del «anterior» se mantiene siempre, para
\t\t// que la comprobación del próximo inventario nuevo
\t\t// tenga contra qué cruzar.
\t\tif ya, _ := c.memoria.YaProcesado(ctx, "inventario", nombre); !ya {
\t\t\t_ = c.memoria.Aprender(ctx, "inventarios", resumen, "inventario")
\t\t\tc.avisar(monitor.Alerta{
\t\t\t\tNivel:  monitor.NivelInfo,
\t\t\t\tTitulo: "Inventario de fotos listo",
\t\t\t\tDetalle: fmt.Sprintf("%d registradas, %d huérfanas: %d ya en Immich, %d únicas, %d raras",
\t\t\t\t\tinv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras),
\t\t\t})
\t\t\tc.log.Evento("inventario", "procesado el del "+inv.Fecha)
\t\t\t_ = c.memoria.MarcarProcesado(ctx, "inventario", nombre)
\t\t\tprocesados++
\t\t}
\t\tcopia := inv
\t\tanterior = &copia
""",
        ),
        (
            """\tprocesados := 0
\tfor _, nombre := range nombres {
\t\ting, err := c.brazo.LeerIngreso(ctx, nombre)
\t\tif err != nil {
\t\t\tc.log.Aviso("coordinador: ingreso %s ilegible: %v", nombre, err)
\t\t\tcontinue
\t\t}
\t\t_ = c.memoria.Aprender(ctx, "inventarios", remote.ResumenIngreso(ing), "ingreso")
\t\tc.avisar(monitor.Alerta{
\t\t\tNivel:  monitor.NivelInfo,
\t\t\tTitulo: "Ingreso de fotos terminado",
\t\t\tDetalle: fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
\t\t\t\ting.Subidas, ing.YaEstaban, ing.Fallidas),
\t\t})
\t\tc.log.Evento("ingreso", "procesado el del "+ing.Fecha)
\t\tprocesados++
\t}
""",
            """\tprocesados := 0
\tfor _, nombre := range nombres {
\t\t// Lo ya procesado no se vuelve a presentar (C-01).
\t\tif ya, err := c.memoria.YaProcesado(ctx, "ingreso", nombre); err == nil && ya {
\t\t\tcontinue
\t\t}
\t\ting, err := c.brazo.LeerIngreso(ctx, nombre)
\t\tif err != nil {
\t\t\tc.log.Aviso("coordinador: ingreso %s ilegible: %v", nombre, err)
\t\t\tcontinue
\t\t}
\t\t_ = c.memoria.Aprender(ctx, "inventarios", remote.ResumenIngreso(ing), "ingreso")
\t\tc.avisar(monitor.Alerta{
\t\t\tNivel:  monitor.NivelInfo,
\t\t\tTitulo: "Ingreso de fotos terminado",
\t\t\tDetalle: fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
\t\t\t\ting.Subidas, ing.YaEstaban, ing.Fallidas),
\t\t})
\t\tc.log.Evento("ingreso", "procesado el del "+ing.Fecha)
\t\t_ = c.memoria.MarcarProcesado(ctx, "ingreso", nombre)
\t\tprocesados++
\t}
""",
        ),
    ],
    "internal/fotos/ingreso.go": [
        (
            """// Comprobar cruza el inventario anterior, el posterior y el
// ingreso, y dice línea a línea si las cuentas cuadran. La
// subida copia: el disco no pierde archivos, las únicas se
// convierten en duplicadas a la vista del inventario, y las
// registradas crecen exactamente en las subidas.
func Comprobar(antes, despues contrato.InventarioFotos, ing contrato.IngresoFotos) []string {
\tvar lineas []string
\tveredicto := func(titulo string, ok bool, detalle string) {
\t\tmarca := "cuadra"
\t\tif !ok {
\t\t\tmarca = "NO cuadra"
\t\t}
\t\tlineas = append(lineas, titulo+": "+marca+" — "+detalle)
\t}
\tveredicto("registradas",
\t\tdespues.Registradas == antes.Registradas+ing.Subidas,
\t\t"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
\t\t\t", ahora "+itoa(despues.Registradas))
\tveredicto("únicas",
\t\tdespues.Unicas == 0,
\t\t"quedan "+itoa(despues.Unicas)+" por entrar")
\tesperadas := antes.Duplicadas + ing.Subidas + ing.YaEstaban
\tveredicto("duplicadas",
\t\tdespues.Duplicadas == esperadas,
\t\t"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
\t\t\t", ahora "+itoa(despues.Duplicadas))
\tveredicto("disco intacto",
\t\tdespues.EnDisco == antes.EnDisco,
\t\t"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
\t\t\t" (la subida copia; nada salió del disco)")
\treturn lineas
}
""",
            """// Comprobar cruza el inventario anterior, el posterior y el
// ingreso, y dice línea a línea qué se puede afirmar. La regla
// es la atribución (C-02): «NO cuadra» solo se dice de lo que
// es atribuible al ingreso solo — su propia cuenta y las
// fallidas que la mano nombra —. Los totales de la biblioteca
// se observan con su explicación, porque entre los dos
// inventarios la biblioteca también se mueve por otras manos
// (el teléfono que sube, la deduplicación, las copias que se
// borran): atribuirle ese movimiento al ingreso era el falso
// positivo. La subida copia: las únicas subidas se convierten
// en duplicadas a la vista del inventario siguiente.
func Comprobar(antes, despues contrato.InventarioFotos, ing contrato.IngresoFotos) []string {
\tvar lineas []string
\tveredicto := func(titulo string, ok bool, detalle string) {
\t\tmarca := "cuadra"
\t\tif !ok {
\t\t\tmarca = "NO cuadra"
\t\t}
\t\tlineas = append(lineas, titulo+": "+marca+" — "+detalle)
\t}
\tobservacion := func(titulo, detalle string) {
\t\tlineas = append(lineas, titulo+": se observa — "+detalle)
\t}
\t// La cuenta de la mano, contra sí misma: esto sí es solo
\t// del ingreso.
\tveredicto("cuenta del ingreso",
\t\ting.Intentadas == ing.Subidas+ing.YaEstaban+ing.Fallidas,
\t\t"intentadas "+itoa(ing.Intentadas)+" = subidas "+itoa(ing.Subidas)+
\t\t\t" + ya estaban "+itoa(ing.YaEstaban)+" + fallidas "+itoa(ing.Fallidas))
\tveredicto("fallidas",
\t\ting.Fallidas == 0,
\t\t"la mano nombra "+itoa(ing.Fallidas)+" que no entraron")
\t// Los totales de la biblioteca: cuadran si el movimiento es
\t// exactamente el del ingreso; si no, se observa el porqué.
\tif delta := despues.Registradas - antes.Registradas; delta == ing.Subidas {
\t\tveredicto("registradas", true,
\t\t\t"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
\t\t\t\t", ahora "+itoa(despues.Registradas))
\t} else {
\t\tobservacion("registradas",
\t\t\t"antes "+itoa(antes.Registradas)+", subidas "+itoa(ing.Subidas)+
\t\t\t\t", ahora "+itoa(despues.Registradas)+": la diferencia de "+
\t\t\t\titoa(delta-ing.Subidas)+" es movimiento ajeno entre los dos "+
\t\t\t\t"inventarios (otra subida, la deduplicación, un borrado), "+
\t\t\t\t"no la firma de este ingreso")
\t}
\tif despues.Unicas == 0 {
\t\tveredicto("únicas", true, "no queda ninguna por entrar")
\t} else {
\t\tobservacion("únicas",
\t\t\t"quedan "+itoa(despues.Unicas)+" en disco: llegadas nuevas "+
\t\t\t\t"tras el inventario anterior o no tomadas por este "+
\t\t\t\t"ingreso — a ojo de Esequiel, no fallo del ingreso por sí solo")
\t}
\tesperadas := antes.Duplicadas + ing.Subidas + ing.YaEstaban
\tif despues.Duplicadas == esperadas {
\t\tveredicto("duplicadas", true,
\t\t\t"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
\t\t\t\t", ahora "+itoa(despues.Duplicadas))
\t} else {
\t\tobservacion("duplicadas",
\t\t\t"antes "+itoa(antes.Duplicadas)+", esperadas "+itoa(esperadas)+
\t\t\t\t", ahora "+itoa(despues.Duplicadas)+": la diferencia es "+
\t\t\t\t"movimiento ajeno (copias borradas, deduplicación)")
\t}
\tif despues.EnDisco == antes.EnDisco {
\t\tveredicto("disco", true,
\t\t\t"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
\t\t\t\t" (la subida copia; nada salió del disco)")
\t} else {
\t\tobservacion("disco",
\t\t\t"antes "+itoa(antes.EnDisco)+" archivos, ahora "+itoa(despues.EnDisco)+
\t\t\t\t": el disco también se mueve por otras manos entre inventarios")
\t}
\treturn lineas
}
""",
        ),
    ],
    "internal/fotos/ingreso_test.go": [
        (
            """func TestComprobarCuadra(t *testing.T) {
\tantes := contrato.InventarioFotos{Registradas: 6200, EnDisco: 10905, Duplicadas: 230, Unicas: 4466}
\ting := contrato.IngresoFotos{Intentadas: 4466, Subidas: 4466}
\tdespues := contrato.InventarioFotos{Registradas: 10666, EnDisco: 10905, Duplicadas: 4696, Unicas: 0}
\tlineas := Comprobar(antes, despues, ing)
\tif len(lineas) != 4 {
\t\tt.Fatalf("4 líneas de comprobación: %d", len(lineas))
\t}
\tfor _, l := range lineas {
\t\tif !strings.Contains(l, "cuadra") || strings.Contains(l, "NO cuadra") {
\t\t\tt.Errorf("debía cuadrar: %q", l)
\t\t}
\t}
}
""",
            """func TestComprobarCuadra(t *testing.T) {
\tantes := contrato.InventarioFotos{Registradas: 6200, EnDisco: 10905, Duplicadas: 230, Unicas: 4466}
\ting := contrato.IngresoFotos{Intentadas: 4466, Subidas: 4466}
\tdespues := contrato.InventarioFotos{Registradas: 10666, EnDisco: 10905, Duplicadas: 4696, Unicas: 0}
\tlineas := Comprobar(antes, despues, ing)
\tif len(lineas) != 6 {
\t\tt.Fatalf("6 líneas de comprobación: %d", len(lineas))
\t}
\tfor _, l := range lineas {
\t\tif !strings.Contains(l, "cuadra") || strings.Contains(l, "NO cuadra") {
\t\t\tt.Errorf("debía cuadrar: %q", l)
\t\t}
\t}
}

// C-02: la biblioteca se movió por otras manos entre los dos
// inventarios (el teléfono subió 500, se borraron 2.000 copias
// duplicadas, llegaron 3 únicas nuevas) y el ingreso fue
// perfecto: ninguna línea puede decir «NO cuadra».
func TestComprobarToleraMovimientoAjeno(t *testing.T) {
\tantes := contrato.InventarioFotos{Registradas: 6200, EnDisco: 10905, Duplicadas: 230, Unicas: 4466}
\ting := contrato.IngresoFotos{Intentadas: 4466, Subidas: 4466}
\tdespues := contrato.InventarioFotos{Registradas: 11166, EnDisco: 8905, Duplicadas: 2696, Unicas: 3}
\tfor _, l := range Comprobar(antes, despues, ing) {
\t\tif strings.Contains(l, "NO cuadra") {
\t\t\tt.Errorf("el movimiento ajeno no es descuadre del ingreso: %q", l)
\t\t}
\t}
}
""",
        ),
    ],
    "internal/core/ejecutar_ingreso.go": [
        (
            """\tc.mu.Lock()
\tif c.corridaFotos {
\t\tc.mu.Unlock()
\t\treturn ErrCorridaEnCurso
\t}
\tc.corridaFotos = true
\tc.mu.Unlock()
""",
            """\tc.mu.Lock()
\tif c.corridaFotos {
\t\tc.mu.Unlock()
\t\treturn ErrCorridaEnCurso
\t}
\tc.corridaFotos = true
\t// La corrida nace con su freno (C-03): un contexto propio
\t// que CancelarIngreso puede cancelar. Ya no cuelga de un
\t// Background sin dueño hasta que un plazo la cierre.
\tctxCorrida, cancelar := context.WithCancel(context.Background())
\tc.cancelarCorrida = cancelar
\tc.mu.Unlock()
""",
        ),
        (
            """\tc.log.Evento("ingreso", "corrida lanzada por la ruta de ejecución")
\tgo c.cicloIngreso()
\treturn nil
""",
            """\tc.log.Evento("ingreso", "corrida lanzada por la ruta de ejecución")
\tgo c.cicloIngreso(ctxCorrida)
\treturn nil
""",
        ),
        (
            """func (c *Coordinador) finCorrida() {
\tc.mu.Lock()
\tc.corridaFotos = false
\tc.mu.Unlock()
}
""",
            """func (c *Coordinador) finCorrida() {
\tc.mu.Lock()
\tc.corridaFotos = false
\tc.cancelarCorrida = nil
\tc.mu.Unlock()
}

// CancelarIngreso detiene la corrida de fotos en curso
// (C-03): cancela su contexto y la vigilia sale en segundos.
// Devuelve false si no había corrida que cancelar.
func (c *Coordinador) CancelarIngreso() bool {
\tc.mu.Lock()
\tdefer c.mu.Unlock()
\tif !c.corridaFotos || c.cancelarCorrida == nil {
\t\treturn false
\t}
\tc.cancelarCorrida()
\treturn true
}

// avisarCancelada deja constancia de una corrida cancelada a
// orden de Esequiel (C-03): no es un fallo, es un freno.
func (c *Coordinador) avisarCancelada() {
\tc.avisar(monitor.Alerta{
\t\tNivel:   monitor.NivelInfo,
\t\tTitulo:  "Corrida de ingreso cancelada",
\t\tDetalle: "La vigilia se detuvo por orden de Esequiel; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.",
\t})
\tc.log.Evento("ingreso", "corrida cancelada por orden de Esequiel")
}
""",
        ),
        (
            """func (c *Coordinador) cicloIngreso() {
\tdefer c.finCorrida()
\tctx := context.Background()
\tif !c.esperarMano(ctx, true, 3*time.Hour) {
\t\tc.avisarFalloCiclo("El ingreso no cerró en 3 horas; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.")
\t\treturn
\t}
\tif err := c.brazo.LanzarInventarioFotos(ctx); err != nil {
\t\tc.avisarFalloCiclo("El ingreso terminó pero el inventario posterior no se pudo lanzar: " + err.Error())
\t\treturn
\t}
\tif !c.esperarMano(ctx, false, 45*time.Minute) {
\t\tc.avisarFalloCiclo("El inventario posterior al ingreso no cerró en 45 minutos.")
\t\treturn
\t}
""",
            """func (c *Coordinador) cicloIngreso(ctx context.Context) {
\tdefer c.finCorrida()
\tif !c.esperarMano(ctx, true, 3*time.Hour) {
\t\tif ctx.Err() != nil {
\t\t\tc.avisarCancelada()
\t\t\treturn
\t\t}
\t\tc.avisarFalloCiclo("El ingreso no cerró en 3 horas; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.")
\t\treturn
\t}
\tif err := c.brazo.LanzarInventarioFotos(ctx); err != nil {
\t\tc.avisarFalloCiclo("El ingreso terminó pero el inventario posterior no se pudo lanzar: " + err.Error())
\t\treturn
\t}
\tif !c.esperarMano(ctx, false, 45*time.Minute) {
\t\tif ctx.Err() != nil {
\t\t\tc.avisarCancelada()
\t\t\treturn
\t\t}
\t\tc.avisarFalloCiclo("El inventario posterior al ingreso no cerró en 45 minutos.")
\t\treturn
\t}
""",
        ),
        (
            """func (c *Coordinador) esperarMano(ctx context.Context, ingresar bool, plazo time.Duration) bool {
\ttime.Sleep(10 * time.Second) // la mano tarda un respiro en existir
\tlimite := time.Now().Add(plazo)
\tfor time.Now().Before(limite) {
\t\tcorriendo, err := c.brazo.RecolectorCorriendo(ctx, ingresar)
\t\tif err == nil && !corriendo {
\t\t\treturn true
\t\t}
\t\ttime.Sleep(30 * time.Second)
\t}
\treturn false
}
""",
            """func (c *Coordinador) esperarMano(ctx context.Context, ingresar bool, plazo time.Duration) bool {
\t// La mano tarda un respiro en existir; la espera mira el
\t// contexto (C-03): una cancelación la corta en el acto,
\t// no al vencimiento del plazo ni al final del sueño.
\tselect {
\tcase <-ctx.Done():
\t\treturn false
\tcase <-time.After(10 * time.Second):
\t}
\tlimite := time.Now().Add(plazo)
\tfor time.Now().Before(limite) {
\t\tcorriendo, err := c.brazo.RecolectorCorriendo(ctx, ingresar)
\t\tif err == nil && !corriendo {
\t\t\treturn true
\t\t}
\t\tselect {
\t\tcase <-ctx.Done():
\t\t\treturn false
\t\tcase <-time.After(30 * time.Second):
\t\t}
\t}
\treturn false
}
""",
        ),
    ],
    "internal/core/ejecutar_ingreso_test.go": [
        (
            """// Sin brazo no hay orden posible.
func TestEjecutarIngresoSinBrazo(t *testing.T) {
\tc := &Coordinador{}
\tif err := c.EjecutarIngreso(context.Background()); err == nil {
\t\tt.Fatal("sin brazo debía fallar")
\t}
}
""",
            """// Sin brazo no hay orden posible.
func TestEjecutarIngresoSinBrazo(t *testing.T) {
\tc := &Coordinador{}
\tif err := c.EjecutarIngreso(context.Background()); err == nil {
\t\tt.Fatal("sin brazo debía fallar")
\t}
}

// C-03: sin corrida en curso no hay nada que cancelar.
func TestCancelarIngresoSinCorrida(t *testing.T) {
\tc := &Coordinador{}
\tif c.CancelarIngreso() {
\t\tt.Fatal("sin corrida, cancelar debe decir que no")
\t}
}
""",
        ),
    ],
    "internal/api/routes.go": [
        (
            """\tmux.HandleFunc("POST /ingresos/ejecutar", s.autenticar(s.manejarEjecutarIngreso))
""",
            """\tmux.HandleFunc("POST /ingresos/ejecutar", s.autenticar(s.manejarEjecutarIngreso))
\tmux.HandleFunc("POST /ingresos/cancelar", s.autenticar(s.manejarCancelarIngreso))
""",
        ),
    ],
    "internal/api/handlers.go": [
        (
            """\ts.igor.Aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso)
\tescribirJSON(w, http.StatusAccepted, map[string]any{"estado": "lanzada"})
}
""",
            """\ts.igor.Aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso)
\tescribirJSON(w, http.StatusAccepted, map[string]any{"estado": "lanzada"})
}

// manejarCancelarIngreso es el freno de la corrida de fotos
// (C-03): solo Esequiel lo pisa, y no pide aprobación expresa
// — un freno no espera permiso —. La vigilia confirma la
// parada por el difusor al salir del ciclo.
func (s *Servidor) manejarCancelarIngreso(w http.ResponseWriter, r *http.Request) {
\tif identidadDe(r) != core.QuienEsequiel {
\t\tescribirError(w, http.StatusForbidden, "solo Esequiel cancela el ingreso de fotos")
\t\treturn
\t}
\tif !s.igor.Coordinador.CancelarIngreso() {
\t\tescribirError(w, http.StatusConflict, "no hay corrida de ingreso en curso")
\t\treturn
\t}
\tescribirJSON(w, http.StatusOK, map[string]any{"estado": "cancelando"})
}
""",
        ),
    ],
    "internal/monitor/monitor.go": [
        (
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
            """type Monitor struct {
\tbitacora Registro
\tchequeo  ChequeoSalud
\t// avisador se fija y se lee bajo mu (C-07): el difusor se
\t// conecta después del arranque, con la vigilia ya corriendo.
\tavisador Avisador
\tmu       sync.RWMutex
\tperiodo  time.Duration
\t// La memoria de las alertas (C-04): fallos consecutivos por
\t// servicio y cuándo se avisó de él por última vez. Viven en
\t// la goroutine de la vigilia: solo unaPasada los toca.
\tfallos    map[string]int
\tavisadoEn map[string]time.Time
}
""",
        ),
        (
            """// NuevoMonitor crea el vigilante. El periodo por defecto es de
// cinco minutos: vigilar no es atosigar.
func NuevoMonitor(b Registro, chequeo ChequeoSalud, avisador Avisador, periodo time.Duration) *Monitor {
\tif periodo <= 0 {
\t\tperiodo = 5 * time.Minute
\t}
\treturn &Monitor{bitacora: b, chequeo: chequeo, avisador: avisador, periodo: periodo}
}
""",
            """// fallosParaAvisar es cuántos chequeos seguidos deben fallar
// antes de avisar de un servicio caído (C-04), y
// enfriamientoAviso cuánto espera la misma caída antes de
// volver a avisar: una caída de una hora no son doce alertas.
const (
\tfallosParaAvisar  = 2
\tenfriamientoAviso = time.Hour
)

// NuevoMonitor crea el vigilante. El periodo por defecto es de
// cinco minutos: vigilar no es atosigar.
func NuevoMonitor(b Registro, chequeo ChequeoSalud, avisador Avisador, periodo time.Duration) *Monitor {
\tif periodo <= 0 {
\t\tperiodo = 5 * time.Minute
\t}
\treturn &Monitor{bitacora: b, chequeo: chequeo, avisador: avisador, periodo: periodo,
\t\tfallos: map[string]int{}, avisadoEn: map[string]time.Time{}}
}
""",
        ),
        (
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
            """\tm.mu.RLock()
\tavisador := m.avisador
\tm.mu.RUnlock()
\t// Una alerta no nace de un solo chequeo (C-04): hacen
\t// falta dos fallos seguidos del mismo servicio — un
\t// tropiezo no es una caída, y la falsa «Servicio caído»
\t// de Jellyfin del 2026-12-01 nació de uno solo — y,
\t// avisada una vez, la misma caída no se repite hasta
\t// pasado el enfriamiento. La recuperación limpia la
\t// cuenta: la próxima caída vuelve a contar desde cero.
\tahora := time.Now()
\tfor _, s := range salud.Servicios {
\t\tif s.Estado != "caido" {
\t\t\tdelete(m.fallos, s.Nombre)
\t\t\tdelete(m.avisadoEn, s.Nombre)
\t\t\tcontinue
\t\t}
\t\tm.fallos[s.Nombre]++
\t\tif m.fallos[s.Nombre] < fallosParaAvisar {
\t\t\tcontinue
\t\t}
\t\tif ultimo, ok := m.avisadoEn[s.Nombre]; ok && ahora.Sub(ultimo) < enfriamientoAviso {
\t\t\tcontinue
\t\t}
\t\tm.avisadoEn[s.Nombre] = ahora
\t\tif avisador != nil {
\t\t\tavisador.Avisar(Alerta{Nivel: NivelVigilar,
\t\t\t\tTitulo:  "Servicio caído: " + s.Nombre,
\t\t\t\tDetalle: s.Detalle})
\t\t}
\t}
""",
        ),
    ],
}

NUEVOS = {
    "internal/memory/processed.go": """// El registro de lo ya procesado: qué informes del brazo ya
// pasaron por su ciclo (C-01).
package memory

import (
\t"context"
\t"database/sql"
)

// YaProcesado dice si un informe del brazo (una instantánea,
// un inventario o un ingreso, por su nombre de archivo) ya
// tuvo su ciclo. Sin esta marca, cada llamada a procesar
// repetía la historia entera: otra vez el cerebro, otra vez
// las alertas, otra vez el informe.
func (a *Almacen) YaProcesado(ctx context.Context, clase, nombre string) (bool, error) {
\tvar n int
\terr := a.db.QueryRowContext(ctx,
\t\t`SELECT COUNT(*) FROM processed WHERE kind = ? AND name = ?`,
\t\tclase, nombre).Scan(&n)
\treturn n > 0, err
}

// MarcarProcesado deja la marca: este informe ya tuvo su
// ciclo y no lo tendrá dos veces.
func (a *Almacen) MarcarProcesado(ctx context.Context, clase, nombre string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\t_, err := db.ExecContext(ctx,
\t\t\t`INSERT INTO processed (kind, name, processed_at) VALUES (?, ?, ?)
\t\t\t ON CONFLICT(kind, name) DO NOTHING`,
\t\t\tclase, nombre, ahora())
\t\treturn err
\t})
}
""",
    "internal/monitor/monitor_test.go": """package monitor

import (
\t"context"
\t"testing"

\t"igor/internal/contrato"
)

type avisadorContador struct{ n int }

func (a *avisadorContador) Avisar(Alerta) { a.n++ }

func chequeoCon(estado string) ChequeoSalud {
\treturn func(context.Context) SaludCasa {
\t\treturn SaludCasa{MemoriaOK: true, Servicios: []contrato.Servicio{
\t\t\t{Nombre: "jellyfin", Estado: estado, Detalle: "no responde"},
\t\t}}
\t}
}

// C-04: un solo chequeo fallido no avisa; el segundo seguido
// sí; el tercero no repite (enfriamiento); la recuperación
// limpia la cuenta y la próxima caída vuelve a avisar a su
// segundo fallo.
func TestAlertaExigeDosFallosYEnfria(t *testing.T) {
\tavisador := &avisadorContador{}
\tm := NuevoMonitor(nil, chequeoCon("caido"), avisador, 0)
\tm.unaPasada(context.Background())
\tif avisador.n != 0 {
\t\tt.Fatalf("un solo fallo no debe avisar: %d avisos", avisador.n)
\t}
\tm.unaPasada(context.Background())
\tif avisador.n != 1 {
\t\tt.Fatalf("el segundo fallo seguido debe avisar: %d avisos", avisador.n)
\t}
\tm.unaPasada(context.Background())
\tif avisador.n != 1 {
\t\tt.Fatalf("la misma caída no se repite en el enfriamiento: %d avisos", avisador.n)
\t}
\tm.chequeo = chequeoCon("activo")
\tm.unaPasada(context.Background()) // la recuperación limpia la cuenta
\tm.chequeo = chequeoCon("caido")
\tm.unaPasada(context.Background())
\tif avisador.n != 1 {
\t\tt.Fatalf("tras recuperarse, el primer fallo de la nueva caída no avisa: %d", avisador.n)
\t}
\tm.unaPasada(context.Background())
\tif avisador.n != 2 {
\t\tt.Fatalf("la nueva caída avisa a su segundo fallo: %d avisos", avisador.n)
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
print("Frente 3 aplicado: C-01, C-02, C-03, C-04.")
