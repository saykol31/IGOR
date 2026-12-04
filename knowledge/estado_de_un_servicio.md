# Estado de un servicio

## Qué hace
Consulta el estado real de un servicio de la Legion en el momento
de la pregunta: no opina ni recuerda, lee.

## Qué la dispara
Nombrar un servicio de la casa en una petición: jellyfin, poste,
samba, docker, omv, legion, servidor, immich, qbittorrent, llama,
qwen, cerebro, nwaku, waku, actualizaciones.

## Qué lee y qué toca
Un solo paso: remoto.servicios — el brazo lee los servicios en la
Legion por SSH y Jellyfin llega con su veredicto cruzado (sonda
HTTP × contenedor). Solo lectura.

## Qué devuelve
El estado leído, con el detalle de cada servicio.

## Cuándo calla y cuándo avisa
Responde a la pregunta; no vigila. La vigilancia continua es del
monitor de servicios, no de esta ruta.

## Límites y leyes que la gobiernan
El estado de un servicio se consulta, no se delibera: esta ruta
nació porque la pregunta caía al cerebro, que respondía de la
conversación sin ejecutar herramientas — así nació el informe
inventado de Jellyfin del 2026-12-03.
