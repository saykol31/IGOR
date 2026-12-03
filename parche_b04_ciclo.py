#!/usr/bin/env python3
# Parche B-04: el ciclo abierto — plan, ejecuta, informe,
# replanifica.
#
# Hasta hoy un plan abierto corría de un tiro: el
# planificador proponía, el ejecutor ejecutaba, y el
# resultado jamás volvía al planificador. Ahora el informe
# de la ejecución regresa y el ciclo sigue hasta que el
# planificador declare el objetivo cumplido o se alcance
# el tope de vueltas. Fallo de Esequiel (2026-12-02): la
# puerta queda intacta — cada vuelta pasa por el ejecutor
# y su puerta, como la primera.
#
# - planner/task.go: TareaPlan gana Final, la declaración
#   de cumplimiento («final» en el JSON del plan).
# - planner/planner.go: el catálogo y el camino de pensar
#   se extraen (catalogo, pedirPlan) y nace Replanificar:
#   objetivo + informe de la ejecución anterior + el
#   veredicto que se pide (cumplido con «final», o SOLO los
#   pasos siguientes).
# - jobs: Trabajo y su forma persistida llevan Ciclo y
#   Vuelta; el trabajador, tras ejecutar, corre seguirCiclo:
#   pregunta al planificador con el informe y encola la
#   vuelta siguiente, o cierra el trabajo con la declaración.
#   En el tope (3 vueltas) el ciclo se detiene y lo dice.
# - api: los trabajos de plan abierto nacen en el ciclo
#   (vuelta 1); los planes cerrados corren de un tiro.
# - lifecycle: el trabajador recibe el planificador.
#
# Uso: python3 parche_b04_ciclo.py [raiz]
# Base: 3d4226b (D-06 completo).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

PARES = {
    "internal/planner/task.go": [
        (
            """type TareaPlan struct {
	ID       int64  `json:"id,omitempty"` // id en la memoria, si ya está registrada
	Titulo   string `json:"titulo"`
	Objetivo string `json:"objetivo"`
	Pasos    []Paso `json:"pasos"`
}""",
            """type TareaPlan struct {
	ID       int64  `json:"id,omitempty"` // id en la memoria, si ya está registrada
	Titulo   string `json:"titulo"`
	Objetivo string `json:"objetivo"`
	Pasos    []Paso `json:"pasos"`
	// Final es la declaración de cumplimiento del ciclo
	// abierto (B-04): cuando el planificador la trae, el
	// objetivo se cierra con ese resumen y sin más pasos.
	Final string `json:"final,omitempty"`
}""",
        ),
    ],
    "internal/planner/planner.go": [
        (
            """	var catalogo strings.Builder
	for _, h := range p.registro.Lista() {
		fmt.Fprintf(&catalogo, "- %s (%s): %s\\n", h.Nombre(), h.Permiso(), h.Descripcion())
	}
	tarea := "Objetivo: " + objetivo + "\\n\\nHerramientas disponibles:\\n" + catalogo.String() +""",
            """	tarea := "Objetivo: " + objetivo + "\\n\\nHerramientas disponibles:\\n" + p.catalogo() +""",
        ),
        (
            """	sistema, mensajes := p.arena.Ensamblar(brain.Partes{Identidad: p.identidad, Tarea: tarea})
	resp, err := p.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: p.arena.Reserva})
	if err != nil {
		return TareaPlan{}, err
	}
	return p.interpretarPlan(resp.Texto, objetivo)
}""",
            """	return p.pedirPlan(ctx, tarea, objetivo)
}

// catalogo rinde las herramientas del registro como la
// lista que el cerebro ve al planificar.
func (p *Planificador) catalogo() string {
	var sb strings.Builder
	for _, h := range p.registro.Lista() {
		fmt.Fprintf(&sb, "- %s (%s): %s\\n", h.Nombre(), h.Permiso(), h.Descripcion())
	}
	return sb.String()
}

// pedirPlan ensambla la tarea en la arena, la piensa y
// valida el plan devuelto: el camino común de planificar y
// replanificar.
func (p *Planificador) pedirPlan(ctx context.Context, tarea, objetivo string) (TareaPlan, error) {
	sistema, mensajes := p.arena.Ensamblar(brain.Partes{Identidad: p.identidad, Tarea: tarea})
	resp, err := p.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: p.arena.Reserva})
	if err != nil {
		return TareaPlan{}, err
	}
	return p.interpretarPlan(resp.Texto, objetivo)
}

// Replanificar devuelve el informe de una ejecución al
// cerebro y le pide el veredicto del ciclo (B-04): o el
// objetivo ya quedó cumplido — un plan sin pasos y el
// campo «final» con el resumen para Esequiel — o falta
// algo, y propone SOLO los pasos siguientes. El informe
// sale de las manos (lo rindió el ejecutor), no del
// modelo: el cerebro decide sobre hechos.
func (p *Planificador) Replanificar(ctx context.Context, objetivo, informe string) (TareaPlan, error) {
	if p.cerebro == nil {
		return TareaPlan{}, fmt.Errorf("sin cerebro: no se puede replanificar")
	}
	tarea := "Objetivo: " + objetivo + "\\n\\nInforme de la ejecución anterior:\\n" + informe +
		"\\n\\nHerramientas disponibles:\\n" + p.catalogo() +
		"\\nSi el objetivo YA está cumplido con lo ejecutado, devuelve un plan sin pasos y el campo \\"final\\" con el resumen para Esequiel." +
		"\\nSi falta algo, propón SOLO los pasos siguientes: no repitas los ya ejecutados." +
		"\\nDevuelve SOLO un JSON con esta forma, sin texto alrededor:\\n" +
		`{"titulo": "...", "final": "...", "pasos": [{"herramienta": "nombre", "argumentos": {}, "descripcion": "...", "clave_accion": "...", "verificar_con": "herramienta de lectura", "verificar_args": {}, "verificar_espera": "texto que la salida de la verificación debe contener"}]}` +
		"\\nUsa únicamente herramientas de la lista. Todo paso que escriba o destruya debe declarar verificar_con y verificar_espera: sin efecto comprobado, el plan se detiene. En remoto.comando, clave_accion es el comando exacto."
	return p.pedirPlan(ctx, tarea, objetivo)
}""",
        ),
    ],
    "internal/jobs/jobs.go": [
        (
            """	// PasosHechos es el diario al reclamar (R-5): los pasos que
	// ya terminaron en una vida anterior de la tarea.
	PasosHechos int
}""",
            """	// PasosHechos es el diario al reclamar (R-5): los pasos que
	// ya terminaron en una vida anterior de la tarea.
	PasosHechos int
	// El ciclo abierto (B-04): Ciclo dice si el trabajo nació
	// de un plan abierto y su informe vuelve al planificador;
	// Vuelta es la vuelta que este trabajo corre (la primera
	// es la 1).
	Ciclo  bool
	Vuelta int
}""",
        ),
        (
            """type sobreTrabajo struct {
	Plan     planner.TareaPlan `json:"plan"`
	Peticion contrato.Peticion `json:"peticion"`
}""",
            """type sobreTrabajo struct {
	Plan     planner.TareaPlan `json:"plan"`
	Peticion contrato.Peticion `json:"peticion"`
	Ciclo    bool              `json:"ciclo"`
	Vuelta   int               `json:"vuelta"`
}""",
        ),
    ],
    "internal/jobs/queue.go": [
        (
            """	sobre, err := json.Marshal(sobreTrabajo{Plan: t.Plan, Peticion: t.Peticion})""",
            """	sobre, err := json.Marshal(sobreTrabajo{Plan: t.Plan, Peticion: t.Peticion, Ciclo: t.Ciclo, Vuelta: t.Vuelta})""",
        ),
        (
            """			t = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion}""",
            """			t = Trabajo{Plan: sobre.Plan, Peticion: sobre.Peticion, Ciclo: sobre.Ciclo, Vuelta: sobre.Vuelta}""",
        ),
    ],
    "internal/jobs/worker.go": [
        (
            """type Trabajador struct {
	cola     *Cola
	ejecutor *planner.Ejecutor
	bitacora Registro
}""",
            """type Trabajador struct {
	cola     *Cola
	ejecutor *planner.Ejecutor
	bitacora Registro
	// El ciclo abierto (B-04): el planificador al que el
	// informe vuelve. Sin él, los trabajos corren de un
	// tiro, como siempre.
	planificador *planner.Planificador
}""",
        ),
        (
            """// NuevoTrabajador crea el trabajador con sus piezas.
func NuevoTrabajador(c *Cola, e *planner.Ejecutor, b Registro) *Trabajador {
	return &Trabajador{cola: c, ejecutor: e, bitacora: b}
}""",
            """// NuevoTrabajador crea el trabajador con sus piezas.
func NuevoTrabajador(c *Cola, e *planner.Ejecutor, b Registro) *Trabajador {
	return &Trabajador{cola: c, ejecutor: e, bitacora: b}
}

// FijarCiclo conecta el planificador del ciclo abierto
// (B-04): los trabajos nacidos de un plan abierto vuelven
// a él con su informe, hasta que declare el objetivo
// cumplido o se alcance el tope de vueltas.
func (t *Trabajador) FijarCiclo(p *planner.Planificador) { t.planificador = p }""",
        ),
        (
            """	inf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan,
		diarioDeTarea{cola: t.cola, id: id})
	if inf.Completo {
		// El cierre es UNA escritura (C-08): reclamada →
		// verificada, sin estado intermedio que un corte
		// pudiera dejar huérfano.
		_, _ = t.cola.MarcarCompleta(ctx, id, "plan completo y verificado paso a paso")
		if t.bitacora != nil {
			t.bitacora.Evento("trabajo", "verificado «"+trabajo.Plan.Titulo+"»")
		}
	} else {
		_, _ = t.cola.MarcarFallida(ctx, id, inf.Texto())
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo detenido «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	}
	return true, nil
}""",
            """	inf := t.ejecutor.EjecutarConDiario(ctx, trabajo.Peticion, trabajo.Plan,
		diarioDeTarea{cola: t.cola, id: id})
	// El resultado con el que este trabajo se cierra: el de
	// siempre, o el del ciclo abierto si el trabajo nació
	// en él (B-04) — seguirCiclo puede encolar la vuelta
	// que sigue antes de devolverlo.
	resultado := t.seguirCiclo(ctx, trabajo, inf)
	if inf.Completo {
		// El cierre es UNA escritura (C-08): reclamada →
		// verificada, sin estado intermedio que un corte
		// pudiera dejar huérfano.
		_, _ = t.cola.MarcarCompleta(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Evento("trabajo", "verificado «"+trabajo.Plan.Titulo+"»")
		}
	} else {
		_, _ = t.cola.MarcarFallida(ctx, id, resultado)
		if t.bitacora != nil {
			t.bitacora.Aviso("trabajo detenido «%s»: %s", trabajo.Plan.Titulo, inf.Motivo)
		}
	}
	return true, nil
}

// topeVueltas es el techo del ciclo abierto (B-04): ningún
// objetivo da más vueltas que estas sin que Esequiel lo
// vuelva a pedir. En el tope el ciclo se detiene y lo dice
// en el resultado del trabajo.
const topeVueltas = 3

// seguirCiclo corre la vuelta de replán del ciclo abierto
// (B-04) y devuelve el resultado con el que ESTE trabajo se
// cierra. La puerta no se toca: la vuelta que sigue pasará
// por el ejecutor y su puerta, como esta. Sin ciclo, sin
// planificador conectado o en el tope, devuelve el
// resultado de siempre (con la nota del tope si el ciclo
// se detuvo en él).
func (t *Trabajador) seguirCiclo(ctx context.Context, trabajo Trabajo, inf planner.Informe) string {
	resultado := "plan completo y verificado paso a paso"
	if !inf.Completo {
		resultado = inf.Texto()
	}
	if !trabajo.Ciclo || t.planificador == nil {
		return resultado
	}
	if trabajo.Vuelta >= topeVueltas {
		return resultado + fmt.Sprintf(" (ciclo detenido en el tope de %d vueltas)", topeVueltas)
	}
	nuevo, err := t.planificador.Replanificar(ctx, trabajo.Plan.Objetivo, inf.Texto())
	if err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: la vuelta %d no se pudo replanificar: %v", trabajo.Vuelta, err)
		}
		return resultado
	}
	if len(nuevo.Pasos) == 0 {
		if nuevo.Final != "" {
			return resultado + " — el planificador declara el objetivo cumplido: " + nuevo.Final
		}
		return resultado + " — el planificador no propone más pasos: objetivo cerrado"
	}
	nuevo.ID = 0
	if _, err := t.cola.EncolarTrabajo(ctx, Trabajo{
		Plan: nuevo, Peticion: trabajo.Peticion,
		Ciclo: true, Vuelta: trabajo.Vuelta + 1,
	}); err != nil {
		if t.bitacora != nil {
			t.bitacora.Aviso("ciclo: encolar la vuelta %d: %v", trabajo.Vuelta+1, err)
		}
		return resultado
	}
	if t.bitacora != nil {
		t.bitacora.Evento("trabajo", fmt.Sprintf("ciclo «%s»: vuelta %d encolada", trabajo.Plan.Objetivo, trabajo.Vuelta+1))
	}
	return resultado + fmt.Sprintf(" — el ciclo sigue en la vuelta %d («%s»)", trabajo.Vuelta+1, nuevo.Titulo)
}""",
        ),
    ],
    "internal/api/handlers.go": [
        (
            """	id, err := s.igor.Cola.EncolarTrabajo(ctx, jobs.Trabajo{
		Plan: plan,
		Peticion: core.Peticion{""",
            """	// Los trabajos de plan abierto nacen dentro del ciclo
	// (B-04): su informe volverá al planificador hasta que
	// declare el objetivo cumplido o se alcance el tope de
	// vueltas. Los planes cerrados corren de un tiro.
	id, err := s.igor.Cola.EncolarTrabajo(ctx, jobs.Trabajo{
		Plan: plan, Ciclo: !cerrado, Vuelta: 1,
		Peticion: core.Peticion{""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """	trabajador := jobs.NuevoTrabajador(cola, ig.Ejecutor, log)""",
            """	trabajador := jobs.NuevoTrabajador(cola, ig.Ejecutor, log)
	trabajador.FijarCiclo(planificador)""",
        ),
    ],
}

NUEVOS = {
    "internal/planner/replanificar_test.go": '''package planner

import (
	"context"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/tools"
)

// cerebroGuion es un cerebro de mentira con las respuestas
// escritas: anota lo que se le pidió pensar.
type cerebroGuion struct {
	respuestas []string
	llamadas   int
	pedidos    []string
}

func (c *cerebroGuion) Pensar(_ context.Context, p brain.Peticion) (brain.Respuesta, error) {
	var sb strings.Builder
	sb.WriteString(p.Sistema)
	for _, m := range p.Mensajes {
		sb.WriteString("\\n")
		sb.WriteString(m.Contenido)
	}
	c.pedidos = append(c.pedidos, sb.String())
	r := c.respuestas[c.llamadas]
	c.llamadas++
	return brain.Respuesta{Texto: r}, nil
}

func (c *cerebroGuion) Salud(context.Context) (string, bool) { return "", false }

func planificadorDePrueba(c brain.Cerebro) *Planificador {
	r := tools.NuevoRegistro()
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	arena := brain.Presupuesto{
		VentanaTotal: 1000000, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad: 10000, brain.RegionTarea: 900000,
			brain.RegionMemoria: 10000, brain.RegionObservacion: 10000,
			brain.RegionConversacion: 10000, brain.RegionContingencia: 192,
			brain.RegionReserva: 256,
		},
	}
	return NuevoPlanificador(c, r, arena, "identidad de prueba")
}

// B-04: el informe de la ejecución vuelve en la tarea del
// replán, y la declaración de cumplimiento llega en el
// campo «final», sin pasos.
func TestReplanificarConFinal(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "cierre", "final": "La casa está en orden", "pasos": []}`,
	}}
	p := planificadorDePrueba(c)
	plan, err := p.Replanificar(context.Background(), "mirar la casa",
		"INFORME-MARCA: todo leído, sin novedad")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Final != "La casa está en orden" || len(plan.Pasos) != 0 {
		t.Fatalf("el veredicto no llegó: %+v", plan)
	}
	if !strings.Contains(c.pedidos[0], "INFORME-MARCA") {
		t.Fatalf("el informe no viajó en la tarea:\\n%s", c.pedidos[0])
	}
	if plan.Objetivo != "mirar la casa" {
		t.Fatalf("el objetivo del ciclo se conserva: %q", plan.Objetivo)
	}
}

// B-04: si falta algo, el replán trae los pasos siguientes
// y ningún «final».
func TestReplanificarConPasos(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "siguiente", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer otra vez"}]}`,
	}}
	p := planificadorDePrueba(c)
	plan, err := p.Replanificar(context.Background(), "mirar la casa", "informe parcial")
	if err != nil {
		t.Fatal(err)
	}
	if plan.Final != "" || len(plan.Pasos) != 1 || plan.Pasos[0].Herramienta != "prueba.leer" {
		t.Fatalf("el plan siguiente no llegó: %+v", plan)
	}
}
''',
    "internal/jobs/ciclo_test.go": '''package jobs

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
)

// cerebroGuion responde los replantes con un guion: anota
// cuántas veces se le preguntó.
type cerebroGuion struct {
	respuestas []string
	llamadas   int
}

func (c *cerebroGuion) Pensar(context.Context, brain.Peticion) (brain.Respuesta, error) {
	if c.llamadas >= len(c.respuestas) {
		return brain.Respuesta{}, fmt.Errorf("guion agotado")
	}
	r := c.respuestas[c.llamadas]
	c.llamadas++
	return brain.Respuesta{Texto: r}, nil
}

func (c *cerebroGuion) Salud(context.Context) (string, bool) { return "", false }

type bitacoraNula struct{}

func (bitacoraNula) Evento(string, string) {}

func mundoDelCiclo(t *testing.T, c brain.Cerebro) (*Cola, *memory.Almacen, *Trabajador) {
	t.Helper()
	cola, almacen := colaDePrueba(t)
	registro := tools.NuevoRegistro()
	registro.DebeRegistrar(tools.HerramientaFunc{
		NombreH:  "prueba.leer",
		PermisoH: tools.PermisoLectura,
		Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
			return tools.Resultado{Texto: "leído"}, nil
		},
	})
	puerta := security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones())
	ejecutor := planner.NuevoEjecutor(registro, puerta, almacen, bitacoraNula{})
	arena := brain.Presupuesto{
		VentanaTotal: 1000000, Reserva: 256,
		Regiones: map[string]int{
			brain.RegionIdentidad: 10000, brain.RegionTarea: 900000,
			brain.RegionMemoria: 10000, brain.RegionObservacion: 10000,
			brain.RegionConversacion: 10000, brain.RegionContingencia: 192,
			brain.RegionReserva: 256,
		},
	}
	trabajador := NuevoTrabajador(cola, ejecutor, nil)
	trabajador.FijarCiclo(planner.NuevoPlanificador(c, registro, arena, "identidad de prueba"))
	return cola, almacen, trabajador
}

func encolarVueltaUno(t *testing.T, cola *Cola) {
	t.Helper()
	plan := planner.TareaPlan{
		Titulo: "primera mirada", Objetivo: "mirar la casa",
		Pasos: []planner.Paso{{Herramienta: "prueba.leer", Descripcion: "leer"}},
	}
	_, err := cola.EncolarTrabajo(context.Background(), Trabajo{
		Plan: plan, Ciclo: true, Vuelta: 1,
		Peticion: contrato.Peticion{Quien: contrato.QuienEsequiel, Canal: "prueba", ConAprobacion: true},
	})
	if err != nil {
		t.Fatal(err)
	}
}

func drenar(t *testing.T, trabajador *Trabajador) {
	t.Helper()
	ctx := context.Background()
	for {
		hubo, err := trabajador.atenderUno(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if !hubo {
			return
		}
	}
}

func detallesVerificadas(t *testing.T, a *memory.Almacen) []string {
	t.Helper()
	verificadas, err := a.TareasPorEstado(context.Background(), memory.TareaVerificada, 20)
	if err != nil {
		t.Fatal(err)
	}
	var detalles []string
	for _, tarea := range verificadas {
		detalles = append(detalles, tarea.Detalle)
	}
	return detalles
}

// B-04: el informe vuelve, el planificador pide una vuelta
// más y a la segunda declara el objetivo cumplido: dos
// trabajos verificados, ninguno más, y las dos notas en
// los resultados.
func TestCicloDosVueltasYCierre(t *testing.T) {
	c := &cerebroGuion{respuestas: []string{
		`{"titulo": "segunda mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer otra vez"}]}`,
		`{"titulo": "cierre", "final": "La casa está en orden", "pasos": []}`,
	}}
	cola, almacen, trabajador := mundoDelCiclo(t, c)
	encolarVueltaUno(t, cola)
	drenar(t, trabajador)

	detalles := detallesVerificadas(t, almacen)
	if len(detalles) != 2 {
		t.Fatalf("el ciclo debió cerrar con 2 trabajos verificados: %v", detalles)
	}
	unidos := strings.Join(detalles, "\\n")
	if !strings.Contains(unidos, "el ciclo sigue en la vuelta 2") {
		t.Fatalf("la primera vuelta no anunció la segunda:\\n%s", unidos)
	}
	if !strings.Contains(unidos, "declara el objetivo cumplido: La casa está en orden") {
		t.Fatalf("el cierre no trae la declaración:\\n%s", unidos)
	}
	pendientes, _ := almacen.TareasPorEstado(context.Background(), memory.TareaPendiente, 20)
	if len(pendientes) != 0 {
		t.Fatalf("no debió quedar trabajo pendiente: %v", pendientes)
	}
	if c.llamadas != 2 {
		t.Fatalf("el planificador debió ser consultado 2 veces: %d", c.llamadas)
	}
}

// B-04: un planificador que nunca declara el cumplimiento
// se detiene en el tope de vueltas, y el trabajo del tope
// lo dice.
func TestCicloSeDetieneEnElTope(t *testing.T) {
	guion := `{"titulo": "otra mirada", "pasos": [{"herramienta": "prueba.leer", "descripcion": "leer"}]}`
	c := &cerebroGuion{respuestas: []string{guion, guion, guion, guion}}
	cola, almacen, trabajador := mundoDelCiclo(t, c)
	encolarVueltaUno(t, cola)
	drenar(t, trabajador)

	detalles := detallesVerificadas(t, almacen)
	if len(detalles) != 3 {
		t.Fatalf("el tope son 3 vueltas: %v", detalles)
	}
	if !strings.Contains(strings.Join(detalles, "\\n"), "ciclo detenido en el tope de 3 vueltas") {
		t.Fatalf("el trabajo del tope no lo dice:\\n%v", detalles)
	}
	if c.llamadas != 2 {
		t.Fatalf("en el tope ya no se pregunta: llamadas %d", c.llamadas)
	}
}
''',
}

fallos = 0
for rel, pares in PARES.items():
    p = RAIZ / rel
    datos = p.read_bytes()
    crlf = b"\r\\n" in datos
    texto = datos.decode("utf-8").replace("\r\\n", "\\n")
    for viejo, nuevo in pares:
        n = texto.count(viejo)
        if n != 1:
            print(f"FALLO {rel}: ancla encontrada {n} veces:\\n---\\n{viejo[:160]}...\\n---")
            fallos += 1
            continue
        texto = texto.replace(viejo, nuevo, 1)
    if crlf:
        texto = texto.replace("\\n", "\r\\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK {rel}: {len(pares)} pares")

for rel, contenido in NUEVOS.items():
    p = RAIZ / rel
    if p.exists():
        if p.read_text(encoding="utf-8") == contenido:
            print(f"OK {rel}: ya existía idéntico")
            continue
        print(f"FALLO {rel}: ya existe con otro contenido; no lo piso")
        fallos += 1
        continue
    p.write_text(contenido, encoding="utf-8")
    print(f"OK {rel}: archivo nuevo")

if fallos:
    print(f"\\n{fallos} anclas fallaron: revisa antes de darlo por bueno.")
    sys.exit(1)
print("\nParche aplicado. Compila y pasa las pruebas antes de commitear.")
