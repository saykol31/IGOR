# servicios.unidad

## Qué hace
Lee el estado de una unidad de systemd (argumento: unidad) en
esta máquina: activa, caída o enmascarada, según el propio
sistema.

## Qué la dispara
Un plan que la nombre con su unidad, o un objetivo abierto que
el planificador resuelva con ella.

## Qué lee y qué toca
Consulta a systemd. No arranca, para ni recarga nada. Permiso:
lectura.

## Qué devuelve
El estado de la unidad pedida.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.

## Límites y leyes que la gobiernan
Bajo la ley de etapa, Igor observa y aprende; tocar una unidad
es ejecución humana.
