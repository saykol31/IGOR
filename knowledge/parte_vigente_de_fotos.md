# El parte vigente de fotos

## Qué hace
Mantiene **un solo estado** del conteo de fotos de la casa:
el parte vigente. Cada inventario nuevo lo pisa; la pregunta
por el conteo se responde de él, no de la pila de informes
que la memoria guarda como historia.

## Qué la dispara
- **Escribirlo:** el ciclo de inventarios, al leer cada
  inventario de la pasada — el refresco es idempotente y
  el último manda. (Hasta la cirugía del 2026-12-05 se
  fijaba solo al presentar un inventario nuevo; ver
  «El fallo del parte que nunca aterrizó».)
- **Leerlo:** una pregunta de conteo — «¿cuántas fotos hay?»,
  el total, las registradas, las huérfanas, las únicas, las
  raras. Preguntar por fotos concretas («las de la playa»)
  no es un conteo y no pasa por aquí.

## Qué lee y qué toca
El ciclo compone el parte desde el inventario que acaba de
procesar — registradas, huérfanas con su desglose (ya en
Immich, únicas, raras), archivos en disco y **la fecha del
inventario** — y lo fija en la tabla de estados de la
memoria, clave «fotos», reemplazando el anterior. Los
informes de cada inventario e ingreso siguen guardándose
como hechos: son la historia, no el estado.

## Qué devuelve
Desde la cirugía del reloj (2026-12-05), el parte se
dice **tal cual, por la médula**, como la hora: la ruta
ya no pasa por el cerebro. Cuando el cerebro lo
«expresaba», llegó a negar dos veces que el parte
existiera, con una doctrina inventada sobre
inventarios — un dato fijado no se expresa, se dice.
Si no hay parte fijado, la ruta contesta la verdad de
script: que aún no lo hay y que se fija al procesar un
inventario. Igor no se inventa un
estado que no tiene.

## Cuándo calla y cuándo avisa
El parte no avisa: el aviso de cada inventario («Inventario
de fotos listo») sigue saliendo del ciclo como siempre. El
parte solo responde cuando se le pregunta.

## Límites y leyes que la gobiernan
Un estado, un sitio, un dueño: lo fija el ciclo al procesar
y lo pisa el siguiente inventario. Entre inventario e
inventario, un ingreso mueve fotos que el parte aún no
cuenta — por eso el parte lleva su fecha y se presenta como
lo que es: el conteo del último inventario, no una lectura
en vivo. Los hechos son la historia; el estado es lo que
vale ahora — y mezclarlos fue lo que cosió dos totales
distintos en dos respuestas a la misma pregunta
(2026-12-04).

## El fallo del parte que nunca aterrizó (2026-12-05)
El parte del inventario del 2026-12-04 se anunció —
«Inventario de fotos listo» — y nunca llegó a la tabla
de estados: la pregunta por el conteo caía al cerebro,
que negaba el dato con su doctrina. La causa
estructural: el parte se fijaba una sola vez, dentro
del «primera vez» del inventario, con el error tragado
en silencio — un fallo transitorio de aquella pasada
(el contexto de la petición, cancelado a mitad) quedaba
convertido en daño permanente, porque el inventario ya
constaba procesado y nadie volvía a fijarlo. Las dos
mitades de la cirugía: el refresco en cada pasada, que
repara solo cualquier ausencia, y el error dicho en la
bitácora, nunca tragado. La lección general de la casa:
anunciar no es guardar — un aviso dice que algo pasó;
el estado guardado es lo que lo prueba.

## Nota de la rebanada 4 del primitivo (2026-12-09)
internal/core/coordinator.go, donde vive esta capacidad,
guarda ahora también el servicio del cerebro primitivo
que el coordinador atiende por la puerta de la formación
reticular (FijarPrimitivo, ClasificarEvento). La conducta
de esta página no cambia; el órgano nuevo tiene su propia
página (cerebro_primitivo.md).

## Nota del vigía de partes (2026-12-10)
internal/memory/estados.go expone ahora también las
fechas de actualización de los estados
(EdadesDeEstados), que el vigía de partes lee para
medir la vejez de cada parte y proponer su ingreso.
La conducta de esta página no cambia; el órgano nuevo
tiene su propia página (vigia_de_partes.md).

## Nota del parte del correo (2026-12-10)
El correo tiene ahora su parte vigente, su ruta
medular y su ingreso, espejo del de fotos. La
conducta de esta página no cambia; el órgano
nuevo tiene su propia página (parte_de_correo.md).

## Nota de la salida de qBittorrent (2026-12-10)
La pregunta por la IP de salida de qBittorrent
tiene ahora su ruta medular, cirugía del reloj.
La conducta de esta página no cambia; la ruta
nueva tiene su propia página
(salida_de_qbittorrent.md).

## Nota del parte de actualizaciones (2026-12-11)
Las actualizaciones pendientes tienen ahora su
parte vigente, contado con los índices frescos:
apt update solo para contar, nunca upgrade. La
conducta de esta página no cambia; la pieza nueva
tiene su propia página
(parte_de_actualizaciones.md).

## Nota de la captura de hechos (2026-12-11)
El dictado del dueño sin «anota» tiene ahora su
ruta: la médula propone guardarlo y escribe solo
con su «bien». La conducta de esta página no
cambia; la pieza nueva tiene su propia página
(captura_de_hechos.md).

## Actualización 2026-12-15 (core en verde)
Con motor presente, el parte sube como ficha-dato
y el motor lo dice con el número exacto; número
inventado, ficha cruda. Sin motor, parte tal cual.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

> 2026-12-15: edad del dato — refijar el mismo parte no rejuvenece su fecha; el vigía juzga cuándo cambió el dato.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (medias repasada 1, identidad/señal RAA): la ficha se presenta con la fecha del parte, no con la de presentarse; sin fecha se declara. EstadoConFecha en estados.go.

> 2026-12-15 (rebanada 2 medias repasada): inventarios en orden: el parte vigente es el más nuevo; marca solo si el parte fijó y el informe aprendió.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
