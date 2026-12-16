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

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
