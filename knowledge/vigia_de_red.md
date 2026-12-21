# El vigía de la red

## Qué hace
Es el vigía de la red: cada cinco minutos juzga el censo
más nuevo contra la libreta de la casa y avisa si **alguien
desconocido se conectó**. La libreta no es un inventario:
es el contraste.

## Qué la dispara
Su propio reloj: una ronda cada cinco minutos. La ronda
solo trabaja si el brazo trajo un censo que el vigía aún
no ha juzgado; sin censo nuevo, calla. Los censos los toma
el recolector de la Legion en modo red, con su propio
temporizador.

## Qué lee y qué toca
Lee el censo nuevo por el brazo y la libreta **en crudo
desde HOUSE.md** — el archivo manda, no la memoria
acumulada: lo que se borra de HOUSE deja de ser conocido
en el censo siguiente. Su memoria entre rondas vive en la
tabla de estados, clave «red»: el último censo juzgado,
las MAC aprendidas, los sospechosos en primera vista y
los ya alertados. El resumen del censo entra en la memoria
como hecho, como siempre.

## Qué devuelve
Silencio, salvo un caso: la **alerta** «Alguien nuevo en
la red», con la IP, la MAC y el nombre anunciado del
aparato, y la fecha de su primera vista.

## Cuándo calla y cuándo avisa
El cruce tiene tres pisos:
1. **MAC conocida** en la libreta → de la casa.
2. **MAC nueva pero nombre anunciado conocido** → el
   mismo aparato con la MAC rotada: de la casa, y la MAC
   nueva se aprende para no volver a dudar de ella.
3. **MAC nueva y nombre desconocido** → sospechoso: a la
   primera vista se anota **sin avisar**; si sigue en el
   censo siguiente, la alerta salta — una sola vez
   mientras siga; si se va y vuelve, la cuenta empieza
   de nuevo.

Las ausencias no avisan: que un aparato conocido esté
apagado o no responda no es asunto de este vigía.

## Límites y leyes que la gobiernan
Su vista es la red de la casa (<red-lan>): la red
Invitado está aislada y no se ve desde aquí — el Fire TV
viejo vive allí y este vigía jamás lo verá, ni a quien se
conecte por ese lado. Un aparato nuevo *de la casa*
dispara la alerta una vez: es el sistema trabajando, y
darlo de alta es escribir su viñeta en la libreta. Quien
suplante nombre y MAC de un aparato conocido lo engaña:
este vigía dice quién entró con la contraseña de la casa;
cerrar la puerta es otro oficio.

## Nota de la rebanada 4 del primitivo (2026-12-09)
internal/core/lifecycle.go, donde nace esta capacidad,
construye ahora también el servicio del cerebro primitivo
desde el entorno (IGOR_PRIMITIVO_PESOS), lo levanta al
arrancar y lo detiene en el apagado ordenado. La conducta
de esta página no cambia; el órgano nuevo tiene su propia
página (cerebro_primitivo.md).

## Nota del vigía de partes (2026-12-10)
internal/core/lifecycle.go, donde nace esta capacidad,
levanta ahora también el vigía de partes (capa
reverberante). La conducta de esta página no cambia; el
órgano nuevo tiene su propia página (vigia_de_partes.md).

## Nota del vigía del correo (2026-12-10)
internal/core/lifecycle.go levanta ahora también
el vigía del correo, piso 2 del circuito del
correo. La conducta de esta página no cambia; el
órgano nuevo tiene su propia página
(vigia_de_correo.md).

Nota 2026-12-15: el estado del vigía se carga y guarda
con el helper genérico de `vigia_estado.go`; clave, JSON
y conducta ante estado ausente o ilegible, iguales.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

> 2026-12-15: Hostname genérico no es identidad: nombre distintivo completo, aprendizaje revocable al salir de HOUSE.md y caducidad de 30 días sin verse.

> 2026-12-15 (rebanada 2 medias repasada): libreta HOUSE.md ilegible ya no es «todos desconocidos»: sin libreta no se juzga ni se marca el censo; duplicado en el mismo censo no cuenta como segunda vista.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el directorio de datos de Igor nace privado (750) y el preexistente flojo se aprieta al arrancar.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
