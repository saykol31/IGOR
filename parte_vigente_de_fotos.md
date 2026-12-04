# El parte vigente de fotos

## Qué hace
Mantiene **un solo estado** del conteo de fotos de la casa:
el parte vigente. Cada inventario nuevo lo pisa; la pregunta
por el conteo se responde de él, no de la pila de informes
que la memoria guarda como historia.

## Qué la dispara
- **Escribirlo:** el ciclo de inventarios, al presentar un
  inventario nuevo (una sola vez por inventario, C-01).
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
El parte entra en la ventana como **observación** y el
cerebro lo expresa con su voz. Sin cerebro, el parte tal
cual. Si nunca se ha procesado un inventario, no hay parte
y la pregunta sigue su camino normal: Igor no se inventa un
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
