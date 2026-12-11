# Estado de un servicio

## Qué hace
Responde por el estado de los servicios de la Legion que el
brazo vigila. Si la pregunta nombra **uno en concreto**, lo
expresa el cerebro con su voz, desde la línea de ese servicio
puesta como observación en su ventana. Si la pregunta es por
los servicios en general, devuelve el tablero entero. Su
plan es de pura lectura: OBSERVAR (Q) es su única fase.

## Qué la dispara
Nombrar un servicio de la casa: jellyfin, poste, samba,
docker, omv, immich, qbittorrent, llama (el cerebro), nwaku o
las actualizaciones. «Legion» y «servidor» son el lugar, no un
servicio.

## Qué lee y qué toca
La lectura es siempre la misma mano cerrada: el plan de un
paso con remoto.servicios, que entra por SSH a la Legion y
trae el tablero con el veredicto cruzado de Jellyfin. No toca
ningún servicio. Lo que cambia es la respuesta, no la lectura.

## Qué devuelve
- **Un servicio nombrado:** su línea del tablero entra en la
  ventana como observación y el cerebro la expresa — «Jellyfin
  está activo» dicho por Igor, no el informe pegado. El resto
  del tablero no entra en la ventana.
- **Sin cerebro:** la degradación honesta es la línea sola de
  ese servicio, sin el informe entero.
- **Pregunta general** (ningún servicio, o varios): el
  informe del tablero completo, como siempre.
- **Pregunta de dato** («¿cuál es la IP de…?», el hostname):
  no es esta ruta — se responde de la memoria, de los hechos
  de la casa.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde a la pregunta. Las alertas
de caídas verificadas son del monitor de servicios, no de
esta ruta.

## Límites y leyes que la gobiernan
El estado se lee de verdad o no se dice: la mano es cerrada y
determinista; la voz es del modelo, pero habla desde la
observación que la mano le puso delante — nunca desde su
entrenamiento. Dos servicios nombrados no son «uno en
concreto»: esa pregunta recibe el tablero.

## Nota de la rebanada 4 del primitivo (2026-12-09)
internal/core/coordinator.go, donde vive esta capacidad,
guarda ahora también el servicio del cerebro primitivo
que el coordinador atiende por la puerta de la formación
reticular (FijarPrimitivo, ClasificarEvento). La conducta
de esta página no cambia; el órgano nuevo tiene su propia
página (cerebro_primitivo.md).

## Nota del parte del correo (2026-12-10)
El correo tiene ahora su parte vigente, su ruta
medular y su ingreso, espejo del de fotos. La
conducta de esta página no cambia; el órgano
nuevo tiene su propia página (parte_de_correo.md).

## Nota de la salida de qBittorrent (2026-12-10)
La pregunta por la IP de salida de qBittorrent
tiene ahora su ruta medular, cirugía del reloj.
La conducta de esta página no cambia; la ruta
nueva tiene su propia página
(salida_de_qbittorrent.md).

## Nota del parte de actualizaciones (2026-12-11)
Las actualizaciones pendientes tienen ahora su
parte vigente, contado con los índices frescos:
apt update solo para contar, nunca upgrade. La
conducta de esta página no cambia; la pieza nueva
tiene su propia página
(parte_de_actualizaciones.md).

## Nota de la captura de hechos (2026-12-11)
El dictado del dueño sin «anota» tiene ahora su
ruta: la médula propone guardarlo y escribe solo
con su «bien». La conducta de esta página no
cambia; la pieza nueva tiene su propia página
(captura_de_hechos.md).
