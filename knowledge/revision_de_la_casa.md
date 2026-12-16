# Revisión de la casa

## Qué hace
Recorre la casa entera con los sentidos de solo lectura y rinde un
informe: es el plan cerrado de vigilar la casa, siempre el mismo.
Nace cumpliendo OBSERVAR (Q): todo él es lectura antes de
cualquier efecto — no tiene ninguno.

## Qué la dispara
Las frases «revisa», «revisión», «estado de la casa», «cómo está la
casa» en una petición — y las vigilias programadas: la corta cada
cinco días y la larga cada treinta, que encolan este mismo plan.

## Qué lee y qué toca
No toca nada: todo es lectura. Los pasos, en orden: discos.lista
(volúmenes y espacio), sistema.cpu, sistema.ram, sistema.uptime,
remoto.instantaneas (las que la Legion dejó por procesar),
remoto.servicios (con el veredicto cruzado de Jellyfin) y un
discos.smart por cada disco descubierto en esta máquina.

## Qué devuelve
El informe de la ejecución del plan, paso a paso.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde cuando se le pide o cuando la
vigilia lo encola. Las alarmas de lo que observa viven en las
instantáneas y en el monitor, no aquí.

## Límites y leyes que la gobiernan
Lo cerrado va a regla, no al modelo: este plan no pasa por el
cerebro ni en su composición ni en su ejecución. Sin cerebro,
sigue corriendo (es la degradación honesta).
El Docker de la máquina donde Igor corre no entra en la
revisión: los contenedores de la casa son los de la Legion, y
llegan dentro de remoto.servicios. Una línea sin casa nombrada
confunde el informe (L).

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

Medias repasada 2026-12-15: el censo de red cuenta solo vecinos confirmados (REACHABLE/PERMANENT) tras el barrido y la interfaz es la de la ruta por defecto; docker a medias se declara degradado, no activo.
