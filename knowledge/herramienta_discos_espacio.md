# discos.espacio

## Qué hace
Dice el espacio total, libre y usado de una ruta montada
(argumento: ruta) en esta máquina.

## Qué la dispara
Un plan que la nombre con su ruta, o un objetivo abierto que el
planificador resuelva con ella.

## Qué lee y qué toca
Lee el volumen donde vive la ruta. No toca nada. Permiso:
lectura.

## Qué devuelve
Total, usado y libre del volumen de esa ruta.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.

## Límites y leyes que la gobiernan
Bajo la ley de etapa, Igor observa y aprende; no actúa sobre los
discos por ella.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): el desgaste NVMe (percentage_used) se guarda y se reporta solo si se midió; sin veredicto SMART la salud es desconocida, no FAILED inventado.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
