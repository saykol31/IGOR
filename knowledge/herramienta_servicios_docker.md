# servicios.docker

## Qué hace
Lee los contenedores Docker de esta máquina (la MSI) y su
estado: quién corre y quién no, en la máquina donde Igor vive.

## Qué la dispara
Un plan que la nombre — la revisión de la casa la trae siempre —
o un objetivo abierto que el planificador resuelva con ella.

## Qué lee y qué toca
Lee el estado de los contenedores. No arranca ni para nada.
Permiso: lectura.

## Qué devuelve
La lista de contenedores con su estado.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.
Los contenedores de la Legion no viven aquí: esos se leen por el
brazo (remoto.servicios) y los vigila el monitor.

## Límites y leyes que la gobiernan
Bajo la ley de etapa, Igor observa y aprende; no actúa sobre los
contenedores por ella.

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
