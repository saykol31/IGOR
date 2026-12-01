#!/usr/bin/env python3
# Parche R-7 — Inteligencia: la arena terminada
# (plan_rebanadas_revision.md). Se aplica DESPUÉS de parche_r6.py.
#
# 1) brain/prompt.go — la arena se cumple, no solo se declara:
#    - La reserva de respuesta y la contingencia se apartan
#      ANTES de repartir: lo disponible es ventana − reserva −
#      contingencia.
#    - Cada techo de región se aplica con el margen de seguridad
#      del estimador (10%): estimador declarado, sin tokenizador
#      real no se promete exactitud, se promete no pasarse.
#    - Si los techos suman más que lo disponible (arena mal
#      configurada), se reparten a proporción: la ventana manda.
#    - Un mensaje único mayor que su región se recorta con
#      marca; ya no entra entero en silencio.
#    - La ventana VALIDA el conjunto ensamblado: si el total
#      estimado pasa de lo disponible, se sueltan los mensajes
#      más viejos de la conversación. La tarea nunca se suelta.
# 2) Los números fallados el 2026-11-30: reserva de respuesta
#    896 → 256 e memoria recuperada 1280 → 1920 («Igor debe
#    tener más capacidad para recordar, no más capacidad para
#    hablar») en config.json, el defecto del coordinador, el
#    defecto de qwen.go y la arena de prueba.
# 3) models/model-config.json: el cerebro principal por su
#    nombre de la tailnet y su puerto real (8081), no por IP.
#
# Uso: python3 parche_r7.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/brain/prompt.go": [
        (
            """\tRegionConversacion = "conversacion_reciente"
\tRegionContingencia = "contingencia"
)""",
            """\tRegionConversacion = "conversacion_reciente"
\tRegionContingencia = "contingencia"
\tRegionReserva      = "respuesta_reserva_intocable"
)""",
        ),
        (
            """// EstimarTokens estima los tokens de un texto. Es un estimador, no
// el tokenizador: para español, ~3,5 caracteres por token. El número
// que manda es el que llama.cpp reporte en el campo; este sirve
// para repartir la arena antes de preguntar.""",
            """// EstimarTokens estima los tokens de un texto. Es un estimador
// declarado, no el tokenizador: para español, ~3,5 caracteres por
// token. El número que manda es el que llama.cpp reporte en el
// campo; este sirve para repartir la arena antes de preguntar.
// Como es una estimación, los techos se aplican con margen de
// seguridad (margenSeguridadPct): no se promete exactitud, se
// promete no pasarse (R-7).

// margenSeguridadPct es el margen del estimador: cada techo de
// región se aplica reducido en este porcentaje, y la
// contingencia se aparta entera antes de repartir.
const margenSeguridadPct = 10

// techoEfectivo reduce un techo por el margen de seguridad del
// estimador.
func techoEfectivo(techo int) int {
\tif techo <= 0 {
\t\treturn 0
\t}
\treturn techo * (100 - margenSeguridadPct) / 100
}""",
        ),
        (
            """// Ensamblar reparte las partes en la arena y devuelve el mensaje de
// sistema y los mensajes de la petición, cada inquilino dentro de
// su techo y la reserva de respuesta intacta.
func (p Presupuesto) Ensamblar(partes Partes) (sistema string, mensajes []Mensaje) {
\tidentidad := recortar(partes.Identidad, p.Regiones[RegionIdentidad])
\ttarea := recortar(partes.Tarea, p.Regiones[RegionTarea])
\tmemoria := recortar(partes.Memoria, p.Regiones[RegionMemoria])
\tobservacion := recortar(partes.Observacion, p.Regiones[RegionObservacion])

\tvar sb strings.Builder
\tsb.WriteString(identidad)
\tif memoria != "" {
\t\tsb.WriteString("\\n\\n## Memoria recuperada\\n")
\t\tsb.WriteString(memoria)
\t}
\tif observacion != "" {
\t\tsb.WriteString("\\n\\n## Observación\\n")
\t\tsb.WriteString(observacion)
\t}
\tsistema = sb.String()

\t// La conversación reciente entra del mensaje más nuevo al más
\t// viejo hasta agotar su región; el orden final es cronológico.
\ttechoConv := p.Regiones[RegionConversacion]
\tvar recientes []Mensaje
\tusados := 0
\tfor i := len(partes.Conversacion) - 1; i >= 0; i-- {
\t\tt := EstimarTokens(partes.Conversacion[i].Contenido)
\t\tif usados+t > techoConv && len(recientes) > 0 {
\t\t\tbreak
\t\t}
\t\tusados += t
\t\trecientes = append(recientes, partes.Conversacion[i])
\t}
\tfor i, j := 0, len(recientes)-1; i < j; i, j = i+1, j-1 {
\t\trecientes[i], recientes[j] = recientes[j], recientes[i]
\t}
\tmensajes = append(mensajes, recientes...)
\tif tarea != "" {
\t\tmensajes = append(mensajes, Mensaje{Papel: "user", Contenido: tarea})
\t}
\treturn sistema, mensajes
}""",
            """// Ensamblar reparte las partes en la arena y devuelve el mensaje de
// sistema y los mensajes de la petición, cada inquilino dentro de
// su techo y la reserva de respuesta intacta. La arena se cumple
// entera (R-7): la reserva y la contingencia se apartan antes de
// repartir, los techos llevan el margen del estimador, y la
// ventana valida el conjunto al final.
func (p Presupuesto) Ensamblar(partes Partes) (sistema string, mensajes []Mensaje) {
\t// Lo disponible: la ventana menos la reserva de respuesta y
\t// menos la contingencia, apartadas antes de meter nada.
\tcontingencia := p.Regiones[RegionContingencia]
\tdisponible := p.VentanaTotal - p.Reserva - contingencia

\t// Techos por región con el margen del estimador. La reserva
\t// y la contingencia no son inquilinos: ya están apartadas.
\ttechos := map[string]int{}
\tsuma := 0
\tfor nombre, techo := range p.Regiones {
\t\tif nombre == RegionContingencia || nombre == RegionReserva {
\t\t\tcontinue
\t\t}
\t\tt := techoEfectivo(techo)
\t\ttechos[nombre] = t
\t\tsuma += t
\t}
\t// Si los techos suman más que lo disponible (una arena mal
\t// configurada), se reparten a proporción: la ventana manda.
\tif disponible > 0 && suma > disponible {
\t\tfor nombre, t := range techos {
\t\t\ttechos[nombre] = t * disponible / suma
\t\t}
\t\tsuma = disponible
\t}

\tidentidad := recortar(partes.Identidad, techos[RegionIdentidad])
\ttarea := recortar(partes.Tarea, techos[RegionTarea])
\tmemoria := recortar(partes.Memoria, techos[RegionMemoria])
\tobservacion := recortar(partes.Observacion, techos[RegionObservacion])

\tvar sb strings.Builder
\tsb.WriteString(identidad)
\tif memoria != "" {
\t\tsb.WriteString("\\n\\n## Memoria recuperada\\n")
\t\tsb.WriteString(memoria)
\t}
\tif observacion != "" {
\t\tsb.WriteString("\\n\\n## Observación\\n")
\t\tsb.WriteString(observacion)
\t}
\tsistema = sb.String()

\t// La conversación reciente entra del mensaje más nuevo al más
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
\tfor i, j := 0, len(recientes)-1; i < j; i, j = i+1, j-1 {
\t\trecientes[i], recientes[j] = recientes[j], recientes[i]
\t}
\tmensajes = append(mensajes, recientes...)
\tif tarea != "" {
\t\tmensajes = append(mensajes, Mensaje{Papel: "user", Contenido: tarea})
\t}

\t// La ventana valida el conjunto ensamblado (R-7): si el
\t// total estimado pasa de lo disponible — los encabezados de
\t// sección y las marcas de recorte también ocupan — se
\t// sueltan los mensajes más viejos de la conversación hasta
\t// caber. La tarea nunca se suelta: es la pregunta de hoy.
\tif disponible > 0 {
\t\ttotal := EstimarTokens(sistema)
\t\tfor _, m := range mensajes {
\t\t\ttotal += EstimarTokens(m.Contenido)
\t\t}
\t\tfor total > disponible && len(mensajes) > 1 {
\t\t\ttotal -= EstimarTokens(mensajes[0].Contenido)
\t\t\tmensajes = mensajes[1:]
\t\t}
\t}
\treturn sistema, mensajes
}""",
        ),
    ],
    "internal/brain/prompt_test.go": [
        (
            """\t\tVentanaTotal: 4096,
\t\tReserva:      896,""",
            """\t\tVentanaTotal: 4096,
\t\tReserva:      256,""",
        ),
        (
            """\t\t\tRegionMemoria:      1280,""",
            """\t\t\tRegionMemoria:      1920,""",
        ),
        (
            """\tlimite := 4096 - 896    // ventana menos la reserva intocable
\tif total > limite+400 { // margen por los encabezados de sección
\t\tt.Fatalf("la arena desbordó: %d tokens contra un límite de %d", total, limite)
\t}""",
            """\tlimite := 4096 - 256 - 192 // ventana menos reserva y contingencia
\tif total > limite {
\t\tt.Fatalf("la arena desbordó: %d tokens contra un límite de %d", total, limite)
\t}""",
        ),
        (
            """func TestEnsamblarConservaLaTarea(t *testing.T) {
\t_, mensajes := arenaDePrueba().Ensamblar(Partes{
\t\tIdentidad: "Eres Igor.",
\t\tTarea:     "Revisa el disco.",
\t})
\tif len(mensajes) != 1 || mensajes[0].Contenido != "Revisa el disco." {
\t\tt.Fatalf("la tarea debe llegar como último mensaje: %+v", mensajes)
\t}
}""",
            """func TestEnsamblarConservaLaTarea(t *testing.T) {
\t_, mensajes := arenaDePrueba().Ensamblar(Partes{
\t\tIdentidad: "Eres Igor.",
\t\tTarea:     "Revisa el disco.",
\t})
\tif len(mensajes) != 1 || mensajes[0].Contenido != "Revisa el disco." {
\t\tt.Fatalf("la tarea debe llegar como último mensaje: %+v", mensajes)
\t}
}

// R-7: un mensaje único mayor que su región se recorta con
// marca; no entra entero en silencio.
func TestMensajeUnicoMayorQueSuRegion(t *testing.T) {
\tenorme := strings.Repeat("palabra de la casa. ", 400)
\t_, mensajes := arenaDePrueba().Ensamblar(Partes{
\t\tIdentidad:    "Eres Igor.",
\t\tConversacion: []Mensaje{{Papel: "user", Contenido: enorme}},
\t})
\tif len(mensajes) != 1 {
\t\tt.Fatalf("el mensaje recortado entra, no desaparece: %+v", mensajes)
\t}
\tif !strings.Contains(mensajes[0].Contenido, "[recortado") {
\t\tt.Fatal("el recorte de un mensaje único debe declararse")
\t}
\tif got := EstimarTokens(mensajes[0].Contenido); got > 384+20 {
\t\tt.Fatalf("el mensaje debe quedar acotado a su región: %d tokens", got)
\t}
}

// R-7: una arena mal configurada (techos que suman más que la
// ventana) se reparte a proporción y la ventana valida el
// conjunto: el total cabe en lo disponible y la tarea se queda.
func TestArenaMalConfiguradaSeReparte(t *testing.T) {
\tarena := Presupuesto{
\t\tVentanaTotal: 1000,
\t\tReserva:      100,
\t\tRegiones: map[string]int{
\t\t\tRegionIdentidad:    900,
\t\t\tRegionTarea:        900,
\t\t\tRegionMemoria:      900,
\t\t\tRegionObservacion:  900,
\t\t\tRegionConversacion: 900,
\t\t\tRegionContingencia: 100,
\t\t},
\t}
\tenorme := strings.Repeat("palabra de la casa. ", 400)
\tsistema, mensajes := arena.Ensamblar(Partes{
\t\tIdentidad:    enorme,
\t\tMemoria:      enorme,
\t\tObservacion:  enorme,
\t\tTarea:        enorme,
\t\tConversacion: []Mensaje{{Papel: "user", Contenido: enorme}},
\t})
\ttotal := EstimarTokens(sistema)
\tfor _, m := range mensajes {
\t\ttotal += EstimarTokens(m.Contenido)
\t}
\tif total > 800 {
\t\tt.Fatalf("la ventana manda: %d tokens contra 800 disponibles", total)
\t}
\tif len(mensajes) == 0 || !strings.Contains(mensajes[len(mensajes)-1].Contenido, "palabra") {
\t\tt.Fatalf("la tarea nunca se suelta: %+v", mensajes)
\t}
}""",
        ),
    ],
    "internal/brain/qwen.go": [
        (
            """\t\tmaxTokens = 896 // la reserva de respuesta de la arena""",
            """\t\tmaxTokens = 256 // la reserva de respuesta de la arena (R-7)""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\tif arena.Reserva <= 0 {
\t\tarena.Reserva = 896
\t}""",
            """\tif arena.Reserva <= 0 {
\t\tarena.Reserva = 256
\t}""",
        ),
    ],
    "config.json": [
        (
            """      "memoria_recuperada": 1280,""",
            """      "memoria_recuperada": 1920,""",
        ),
        (
            """      "respuesta_reserva_intocable": 896,""",
            """      "respuesta_reserva_intocable": 256,""",
        ),
    ],
    "models/model-config.json": [
        (
            """      "extremo": "http://192.168.1.72:8080",""",
            """      "extremo": "http://omv.tail7e6858.ts.net:8081",""",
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
    print("\nR-7 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
