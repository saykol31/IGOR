# La ley del libro

## Qué hace
Declara la ley de sincronización y las cinco pruebas que la
hacen cumplir solas, sin depender de que nadie se acuerde.

## Qué la dispara
Cada corrida de la suite de pruebas del repo: el libro se
examina a sí mismo contra el código, en el mismo commit.

## Qué lee y qué toca
- **El manifiesto** (`knowledge/manifiesto.json`): la lista de
  capacidades del sistema — herramientas, rutas cerradas,
  ciclos y vigías — con su página, sus archivos de código, sus
  símbolos y la huella (sha256) de su código.
- **Las pruebas** (`internal/core/libro_test.go`): manifiesto
  íntegro, página faltante, capacidad huérfana, código
  cambiado sin página, y carga del libro en el arranque.

## Qué devuelve
Verde cuando código y libro dicen lo mismo. Rojo, con el
nombre de la capacidad y la huella nueva, cuando divergen.

## Cuándo calla y cuándo avisa
Calle en verde. En rojo, la prueba nombra la capacidad: o
falta su página, o sobra una página, o el código cambió sin
que la página y su huella se actualizaran en el mismo commit.

## Límites y leyes que la gobiernan
La ley: **ningún script sin su página; todo cambio de código
lleva su cambio de página en el mismo commit**. Cambiar el
código sin tocar la página rompe la huella a propósito: la
fricción es la ley cumpliéndose. Actualizar la huella sin
revisar la página es hacer trampa contra uno mismo — el
manifiesto guarda la huella, pero la página la escribe quien
entiende el cambio.
