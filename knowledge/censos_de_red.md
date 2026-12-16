# Censos de red

## Qué hace
Procesa los censos que la mano de red levanta en la LAN y deja su
informe en la memoria y en el difusor: cuántos dispositivos
respondieron y en qué red.

## Qué la dispara
El ciclo de procesamiento (POST /red/procesar). La mano corre en
la Legion en modo -red y deja el censo; Igor lo recoge por el
brazo.

## Qué lee y qué toca
Lee el censo por el brazo (SSH). Aprende el resumen como hecho
(clase «red», fuente «censo») y avisa por el difusor. No toca la
red: la mira.

## Qué devuelve
El aviso «Censo de red listo» con el total de dispositivos y la
red censada.

## Cuándo calla y cuándo avisa
Avisa cada censo procesado, nivel info.

## Límites y leyes que la gobiernan
La respuesta sobre los dispositivos de la casa sale del censo,
no del modelo: hasta que esta pieza existió, Igor no veía la red
interna y el modelo rellenaba con lo que tuviera a mano. Los
nombres de los dispositivos salen del DNS inverso del censo.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

> 2026-12-15 (rebanada 2 medias repasada): el parte vigente es el censo más nuevo por orden, no el último de la lista; marca de procesado solo tras aprender, y si no se sabe si ya se procesó no se reavisa a ciegas.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.
