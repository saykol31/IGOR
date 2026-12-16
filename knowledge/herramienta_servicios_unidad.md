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

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
