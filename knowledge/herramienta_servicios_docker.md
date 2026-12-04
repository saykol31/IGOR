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
