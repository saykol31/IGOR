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
