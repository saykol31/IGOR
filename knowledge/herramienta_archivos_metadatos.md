# archivos.metadatos

## Qué hace
Lee los metadatos de un archivo o directorio (argumento: ruta):
qué es, cuánto pesa, cuándo nació y cuándo se tocó.

## Qué la dispara
Un plan que la nombre con su ruta, o un objetivo abierto que el
planificador resuelva con ella.

## Qué lee y qué toca
Lee solo dentro de las raíces permitidas de la casa (la jaula:
el disco de Igor y su propio directorio, o las que el entorno
nombre). No toca nada. Permiso: lectura.

## Qué devuelve
Los metadatos de la ruta pedida.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.

## Límites y leyes que la gobiernan
Fuera de las raíces permitidas no mira: la jaula manda. Bajo la
ley de etapa, Igor observa y aprende; no actúa sobre los
archivos por ella.

Desde la rebanada U el paseo va por el asa: la raíz se
abre como `os.Root` y el sistema resuelve cada paso sin
salir de ella — la jaula se decide sobre lo abierto, no
sobre una ruta comprobada antes de abrir, y la ventana
TOCTOU en la que un enlace podía cambiar entre el
chequeo y la apertura ya no existe.
