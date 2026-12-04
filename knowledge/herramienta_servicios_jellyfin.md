# servicios.jellyfin

## Qué hace
Lee el estado de Jellyfin en la dirección configurada: la sonda
HTTP que pregunta si el servidor de medios responde.

## Qué la dispara
Un plan que la nombre, y el chequeo de salud de la casa, que la
usa como una de las dos vías del veredicto de Jellyfin.

## Qué lee y qué toca
Pregunta por HTTP al Jellyfin de la Legion. No toca nada.
Permiso: lectura.

## Qué devuelve
El estado según la sonda: responde o no responde.

## Cuándo calla y cuándo avisa
Por sí sola no avisa de nada: su lectura es materia prima. El
veredicto sale de cruzarla con el contenedor (monitor de
servicios): sonda caída con contenedor corriendo no es un
servicio caído, es una sonda que no llegó — y se dice así.

## Límites y leyes que la gobiernan
Una sola vía no declara una caída (la falsa alarma del
2026-12-03 nació de avisar la sonda sin cruzarla). Bajo la ley
de etapa, Igor observa y aprende.
