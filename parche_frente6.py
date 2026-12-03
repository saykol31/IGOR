#!/usr/bin/env python3
# Parche Frente 6 — Cerebro y ventana de contexto (B-01, B-02, B-03)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en aed5a81 (Frentes 0 a 5 ya aplicados).
#
#   B-01  brain/prompt.go + brain/resumidor.go + cableado: la
#         ventana RESUME lo que no cabe, como manda su ley y
#         como el propio archivo prometía. Presupuesto gana un
#         Resumidor (ResumidorConCerebro: una petición más al
#         cerebro, con el techo de la región como tope); sin
#         cerebro (modo script) se recorta con marca — el
#         corte se declara, nunca se disfraza de resumen. Si
#         el resumen tampoco cabe, se recorta el resumen.
#   B-02  brain/prompt.go + brain/qwen.go + brain/brain.go:
#         el estimador se calibra con la realidad. llama.cpp
#         devuelve prompt_tokens en cada respuesta; el cliente
#         los cruza con los caracteres enviados y corrige el
#         factor (media móvil acotada 2,0–6,0; nace en 3,5).
#         Respuesta gana TokensEntrada: el dato ya tiene
#         lector — el propio estimador.
#   B-03  brain/prompt.go: el mensaje actual ya no entra dos
#         veces. La conversación cargada lo trae (se anotó
#         antes de pensar) y la tarea lo lleva como su propio
#         mensaje: si el último de la historia ES la tarea, se
#         retira de la historia.
#
#   B-04 NO va en este parche: el «ciclo general de
#   herramientas» es una decisión de arquitectura de Esequiel
#   (ver la entrega). El plan cerrado + la puerta es el diseño
#   sellado; un ciclo nativo de tool_calls lo rehace, y un
#   ciclo plan→ejecuta→informe→replanifica lo conserva. Sin
#   su fallo, no se corta.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente6.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "brain" / "prompt.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/brain/prompt.go": [
        (
            """// la reserva de respuesta. Lo que no cabe en su región se resume.
""",
            """// la reserva de respuesta. Lo que no cabe en su región se resume
// (B-01): con el resumidor del cerebro cuando lo hay; sin cerebro,
// se recorta con marca — el corte se declara, nunca se disfraza.
""",
        ),
        (
            """import "strings"
""",
            """import (
\t"math"
\t"strings"
\t"sync/atomic"
)
""",
        ),
        (
            """type Presupuesto struct {
\tVentanaTotal int
\tReserva      int // la reserva de respuesta: se aparta primero, es intocable
\tRegiones     map[string]int
}
""",
            """type Presupuesto struct {
\tVentanaTotal int
\tReserva      int // la reserva de respuesta: se aparta primero, es intocable
\tRegiones     map[string]int
\t// Resumidor resume lo que no cabe en su región (B-01): lo
\t// pone quien tiene cerebro (ResumidorConCerebro). Sin él,
\t// la arena recorta con marca: el corte se declara.
\tResumidor func(texto string, techoTokens int) string
}
""",
        ),
        (
            """// EstimarTokens estima los tokens de un texto. Es un estimador
// declarado, no el tokenizador: para español, ~3,5 caracteres por
// token. El número que manda es el que llama.cpp reporte en el
// campo; este sirve para repartir la arena antes de preguntar.
// Como es una estimación, los techos se aplican con margen de
// seguridad (margenSeguridadPct): no se promete exactitud, se
// promete no pasarse (R-7).
""",
            """// EstimarTokens estima los tokens de un texto. Es un estimador
// declarado, no el tokenizador: nace en ~3,5 caracteres por
// token para español y se calibra con los conteos reales que
// llama.cpp devuelve en cada respuesta (B-02). El número que
// manda es el del campo; este sirve para repartir la arena
// antes de preguntar. Como es una estimación, los techos se
// aplican con margen de seguridad (margenSeguridadPct): no se
// promete exactitud, se promete no pasarse (R-7).
""",
        ),
        (
            """func EstimarTokens(texto string) int {
\tn := len([]rune(texto))
\tif n == 0 {
\t\treturn 0
\t}
\treturn (n*10 + 34) / 35
}
""",
            """
// factorCalibrado es el factor caracteres-por-token vigente,
// en bits de float64 (0 = aún sin calibrar). Es estado del
// paquete porque la ventana y el cliente son el mismo cerebro
// lógico: quien estima y quien pregunta comparten el factor,
// y cada respuesta real lo corrige (B-02).
var factorCalibrado atomic.Uint64

// factorInicial es el factor declarado antes de toda muestra:
// ~3,5 caracteres por token para el español.
const factorInicial = 3.5

func factorActual() float64 {
\tbits := factorCalibrado.Load()
\tif bits == 0 {
\t\treturn factorInicial
\t}
\treturn math.Float64frombits(bits)
}

// CalibrarTokens corrige el factor con una muestra real: los
// caracteres enviados contra los tokens que llama.cpp contó
// en su respuesta. La muestra se acota a una banda sana y se
// mezcla con el factor vigente (media móvil): una sola
// respuesta no reescribe el estimador, lo va enseñando.
func CalibrarTokens(caracteres, tokens int) {
\tif caracteres <= 0 || tokens <= 0 {
\t\treturn
\t}
\tmuestra := float64(caracteres) / float64(tokens)
\tif muestra < 2.0 {
\t\tmuestra = 2.0
\t}
\tif muestra > 6.0 {
\t\tmuestra = 6.0
\t}
\tfor {
\t\tactual := factorCalibrado.Load()
\t\tvar nuevo float64
\t\tif actual == 0 {
\t\t\tnuevo = muestra
\t\t} else {
\t\t\tnuevo = math.Float64frombits(actual)*0.75 + muestra*0.25
\t\t}
\t\tif factorCalibrado.CompareAndSwap(actual, math.Float64bits(nuevo)) {
\t\t\treturn
\t\t}
\t}
}

func EstimarTokens(texto string) int {
\tn := len([]rune(texto))
\tif n == 0 {
\t\treturn 0
\t}
\treturn int(math.Ceil(float64(n) / factorActual()))
}
""",
        ),
        (
            """// recortar deja el texto dentro de su techo. Corta en el último
// salto de línea o punto que quepa y lo marca: un resumen forzado
// se declara, nunca se disfraza.
func recortar(texto string, techoTokens int) string {
\tif techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
\t\treturn texto
\t}
\t// Presupuesto de caracteres aproximado para el techo dado.
\tmaxRunas := techoTokens * 35 / 10
""",
            """// recortar deja el texto dentro de su techo cortándolo. Es
// el último recurso de ajustar(): corta en el último salto de
// línea o punto que quepa y lo marca — un corte se declara,
// nunca se disfraza de resumen.
func recortar(texto string, techoTokens int) string {
\tif techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
\t\treturn texto
\t}
\t// Presupuesto de caracteres aproximado para el techo dado.
\tmaxRunas := int(float64(techoTokens) * factorActual())
""",
        ),
        (
            """\treturn string(runas[:corte]) + "\\n[recortado: no cabía en su región de la ventana]"
}
""",
            """\treturn string(runas[:corte]) + "\\n[recortado: no cabía en su región de la ventana]"
}

// ajustar deja el texto dentro de su techo como manda la ley
// de la ventana (B-01): si cabe, tal cual; si no cabe y hay
// resumidor, se resume — y si ni el resumen cabe, se recorta
// el resumen, con su marca —; si no hay resumidor (modo
// script, sin cerebro), se recorta con marca. Resumir cuando
// se puede; cortar solo cuando no queda otra, y declarándolo.
func ajustar(texto string, techoTokens int, resumidor func(string, int) string) string {
\tif techoTokens <= 0 || EstimarTokens(texto) <= techoTokens {
\t\treturn texto
\t}
\tif resumidor != nil {
\t\tif resumen := resumidor(texto, techoTokens); resumen != "" {
\t\t\tif EstimarTokens(resumen) <= techoTokens {
\t\t\t\treturn resumen
\t\t\t}
\t\t\treturn recortar(resumen, techoTokens)
\t\t}
\t}
\treturn recortar(texto, techoTokens)
}
""",
        ),
        (
            """\tidentidad := recortar(partes.Identidad, techos[RegionIdentidad])
\ttarea := recortar(partes.Tarea, techos[RegionTarea])
\tmemoria := recortar(partes.Memoria, techos[RegionMemoria])
\tobservacion := recortar(partes.Observacion, techos[RegionObservacion])
""",
            """\tidentidad := ajustar(partes.Identidad, techos[RegionIdentidad], p.Resumidor)
\ttarea := ajustar(partes.Tarea, techos[RegionTarea], p.Resumidor)
\tmemoria := ajustar(partes.Memoria, techos[RegionMemoria], p.Resumidor)
\tobservacion := ajustar(partes.Observacion, techos[RegionObservacion], p.Resumidor)
""",
        ),
        (
            """\t// La conversación reciente entra del mensaje más nuevo al más
\t// viejo hasta agotar su región; el orden final es cronológico.
\t// Un mensaje único mayor que la región se recorta con marca:
\t// no desborda en silencio (R-7).
\ttechoConv := techos[RegionConversacion]
\tvar recientes []Mensaje
\tusados := 0
\tfor i := len(partes.Conversacion) - 1; i >= 0; i-- {
\t\tif techoConv <= 0 {
\t\t\tbreak
\t\t}
\t\tcontenido := partes.Conversacion[i].Contenido
\t\tt := EstimarTokens(contenido)
\t\tif t > techoConv {
\t\t\tif len(recientes) > 0 {
\t\t\t\tbreak
\t\t\t}
\t\t\tcontenido = recortar(contenido, techoConv)
\t\t\tt = EstimarTokens(contenido)
\t\t}
\t\tif usados+t > techoConv && len(recientes) > 0 {
\t\t\tbreak
\t\t}
\t\tusados += t
\t\trecientes = append(recientes, Mensaje{Papel: partes.Conversacion[i].Papel, Contenido: contenido})
\t}
""",
            """\t// El mensaje actual no entra dos veces (B-03): la
\t// conversación cargada ya lo trae — se anotó antes de
\t// pensar la respuesta — y la tarea lo lleva como su propio
\t// mensaje al final. Si el último de la historia ES la
\t// tarea, se retira de la historia: su sitio es la tarea.
\tconv := partes.Conversacion
\tif n := len(conv); n > 0 && partes.Tarea != "" &&
\t\tconv[n-1].Papel == "user" &&
\t\tstrings.TrimSpace(conv[n-1].Contenido) == strings.TrimSpace(partes.Tarea) {
\t\tconv = conv[:n-1]
\t}

\t// La conversación reciente entra del mensaje más nuevo al más
\t// viejo hasta agotar su región; el orden final es cronológico.
\t// Un mensaje único mayor que la región se resume o se recorta
\t// con marca: no desborda en silencio (R-7).
\ttechoConv := techos[RegionConversacion]
\tvar recientes []Mensaje
\tusados := 0
\tfor i := len(conv) - 1; i >= 0; i-- {
\t\tif techoConv <= 0 {
\t\t\tbreak
\t\t}
\t\tcontenido := conv[i].Contenido
\t\tt := EstimarTokens(contenido)
\t\tif t > techoConv {
\t\t\tif len(recientes) > 0 {
\t\t\t\tbreak
\t\t\t}
\t\t\tcontenido = ajustar(contenido, techoConv, p.Resumidor)
\t\t\tt = EstimarTokens(contenido)
\t\t}
\t\tif usados+t > techoConv && len(recientes) > 0 {
\t\t\tbreak
\t\t}
\t\tusados += t
\t\trecientes = append(recientes, Mensaje{Papel: conv[i].Papel, Contenido: contenido})
\t}
""",
        ),
    ],
    "internal/brain/brain.go": [
        (
            """type Respuesta struct {
\tTexto        string
\tExtremo      string // el nombre del cerebro que respondió (Legion | MSI)
\tTokensSalida int
}
""",
            """type Respuesta struct {
\tTexto   string
\tExtremo string // el nombre del cerebro que respondió (Legion | MSI)
\t// TokensEntrada y TokensSalida son los conteos reales que
\t// llama.cpp reporta (B-02): la entrada calibra el
\t// estimador de la ventana. Ya no son un dato sin lectores.
\tTokensEntrada int
\tTokensSalida  int
}
""",
        ),
    ],
    "internal/brain/qwen.go": [
        (
            """\tUsage struct {
\t\tCompletionTokens int `json:"completion_tokens"`
\t} `json:"usage"`
""",
            """\tUsage struct {
\t\tPromptTokens     int `json:"prompt_tokens"`
\t\tCompletionTokens int `json:"completion_tokens"`
\t} `json:"usage"`
""",
        ),
        (
            """\treturn Respuesta{
\t\tTexto:        salida.Choices[0].Message.Contenido,
\t\tExtremo:      ext.Maquina,
\t\tTokensSalida: salida.Usage.CompletionTokens,
\t}, nil
""",
            """\t// La muestra real calibra el estimador de la ventana
\t// (B-02): los caracteres enviados contra los tokens que
\t// el servidor contó de verdad en esta misma petición.
\tif salida.Usage.PromptTokens > 0 {
\t\tcaracteres := 0
\t\tfor _, m := range mensajes {
\t\t\tcaracteres += len([]rune(m.Contenido))
\t\t}
\t\tCalibrarTokens(caracteres, salida.Usage.PromptTokens)
\t}
\treturn Respuesta{
\t\tTexto:         salida.Choices[0].Message.Contenido,
\t\tExtremo:       ext.Maquina,
\t\tTokensEntrada: salida.Usage.PromptTokens,
\t\tTokensSalida:  salida.Usage.CompletionTokens,
\t}, nil
""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\tarena := brain.Presupuesto{
\t\tVentanaTotal: cfg.Presupuesto.VentanaTotal,
\t\tReserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
\t\tRegiones:     cfg.Presupuesto.Regiones,
\t}
""",
            """\tarena := brain.Presupuesto{
\t\tVentanaTotal: cfg.Presupuesto.VentanaTotal,
\t\tReserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
\t\tRegiones:     cfg.Presupuesto.Regiones,
\t}
\t// La ventana resume lo que no cabe (B-01): con el cerebro
\t// como resumidor; sin cerebro, recorta con marca.
\tarena.Resumidor = brain.ResumidorConCerebro(cerebro)
""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\tarena := brain.Presupuesto{
\t\tVentanaTotal: cfg.Presupuesto.VentanaTotal,
\t\tReserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
\t\tRegiones:     cfg.Presupuesto.Regiones,
\t}
""",
            """\tarena := brain.Presupuesto{
\t\tVentanaTotal: cfg.Presupuesto.VentanaTotal,
\t\tReserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
\t\tRegiones:     cfg.Presupuesto.Regiones,
\t}
\tarena.Resumidor = brain.ResumidorConCerebro(cerebro)
""",
        ),
    ],
    "internal/brain/prompt_test.go": [
        (
            """func TestEstimarTokens(t *testing.T) {
\tif EstimarTokens("") != 0 {
\t\tt.Fatal("el texto vacío debe estimar 0")
\t}
\tif got := EstimarTokens(strings.Repeat("a", 35)); got != 10 {
\t\tt.Fatalf("35 caracteres ≈ 10 tokens, salió %d", got)
\t}
}
""",
            """func TestEstimarTokens(t *testing.T) {
\tif EstimarTokens("") != 0 {
\t\tt.Fatal("el texto vacío debe estimar 0")
\t}
\tif got := EstimarTokens(strings.Repeat("a", 35)); got != 10 {
\t\tt.Fatalf("35 caracteres ≈ 10 tokens, salió %d", got)
\t}
}

// B-02: el estimador se calibra con las muestras reales: nace
// en 3,5 y la primera muestra manda; las vacías no lo mueven.
func TestEstimarTokensSeCalibra(t *testing.T) {
\tfactorCalibrado.Store(0)
\tdefer factorCalibrado.Store(0)
\tif got := EstimarTokens(strings.Repeat("a", 350)); got != 100 {
\t\tt.Fatalf("sin calibrar, el factor es 3,5: %d", got)
\t}
\tCalibrarTokens(4000, 1000) // muestra real: 4 caracteres por token
\tif got := EstimarTokens(strings.Repeat("a", 400)); got != 100 {
\t\tt.Fatalf("con el factor en 4, 400 caracteres son 100 tokens: %d", got)
\t}
\tCalibrarTokens(0, 100)
\tCalibrarTokens(100, 0)
\tif got := EstimarTokens(strings.Repeat("a", 400)); got != 100 {
\t\tt.Fatalf("las muestras vacías no deben mover el factor: %d", got)
\t}
}

// B-01: con resumidor, lo que no cabe entra RESUMIDO, sin la
// marca de recorte; el resumen es lo que la región guarda.
func TestEnsamblarResumeEnVezDeRecortar(t *testing.T) {
\tarena := arenaDePrueba()
\tarena.Resumidor = func(texto string, techo int) string {
\t\treturn "resumen fiel de la observación"
\t}
\tgrande := strings.Repeat("palabra ", 2000) // no cabe en su región (768)
\tsistema, _ := arena.Ensamblar(Partes{
\t\tIdentidad:   "Igor",
\t\tTarea:       "¿cómo está la casa?",
\t\tObservacion: grande,
\t})
\tif !strings.Contains(sistema, "resumen fiel de la observación") {
\t\tt.Fatal("la observación debía entrar resumida")
\t}
\tif strings.Contains(sistema, "[recortado") {
\t\tt.Fatal("con resumidor no debe aparecer la marca de recorte")
\t}
}

// B-03: el mensaje actual entra UNA vez: la historia lo trae
// (se anotó antes de pensar) y la tarea lo repite; la arena
// lo deja solo en la tarea.
func TestEnsamblarNoDuplicaElMensajeActual(t *testing.T) {
\tarena := arenaDePrueba()
\t_, mensajes := arena.Ensamblar(Partes{
\t\tIdentidad: "Igor",
\t\tTarea:     "¿y las fotos?",
\t\tConversacion: []Mensaje{
\t\t\t{Papel: "user", Contenido: "hola"},
\t\t\t{Papel: "assistant", Contenido: "hola, ¿qué tal?"},
\t\t\t{Papel: "user", Contenido: "¿y las fotos?"},
\t\t},
\t})
\tconteo := 0
\tfor _, m := range mensajes {
\t\tif m.Contenido == "¿y las fotos?" {
\t\t\tconteo++
\t\t}
\t}
\tif conteo != 1 {
\t\tt.Fatalf("el mensaje actual debía entrar una sola vez: %d", conteo)
\t}
}
""",
        ),
    ],
}

NUEVOS = {
    "internal/brain/resumidor.go": """// El resumidor de la ventana (B-01): lo que no cabe en su
// región se resume, no se corta — la ley de la ventana.
package brain

import (
\t"context"
\t"strings"
\t"time"
)

// ResumidorConCerebro crea el resumidor de la arena a partir
// de un cerebro: le pide el resumen como una petición más,
// con el techo de la región como tope de salida y dos minutos
// de plazo. Sin cerebro (modo script) devuelve nil: la arena
// recorta con marca, y el corte se declara — nunca se
// disfraza de resumen.
func ResumidorConCerebro(cerebro Cerebro) func(texto string, techoTokens int) string {
\tif cerebro == nil {
\t\treturn nil
\t}
\treturn func(texto string, techoTokens int) string {
\t\tctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
\t\tdefer cancelar()
\t\tresp, err := cerebro.Pensar(ctx, Peticion{
\t\t\tSistema:   "Resume el texto que sigue, en español y en menos espacio. Conserva todos los datos concretos: números, nombres, fechas y decisiones. Pierde solo lo accesorio. Devuelve solo el resumen, sin preámbulo.",
\t\t\tMensajes:  []Mensaje{{Papel: "user", Contenido: texto}},
\t\t\tMaxTokens: techoTokens,
\t\t})
\t\tif err != nil {
\t\t\treturn ""
\t\t}
\t\treturn strings.TrimSpace(resp.Texto)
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
print("Frente 6 aplicado: B-01, B-02, B-03. (B-04 queda a fallo de Esequiel.)")
