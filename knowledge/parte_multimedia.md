# El parte vigente del multimedia de Jellyfin

## Qué hace
Mantiene **un solo estado** del catálogo de Jellyfin de
la casa: el parte vigente del multimedia. Cada
inventario nuevo lo pisa; la pregunta por el contenido
— películas, series, episodios, bibliotecas — se
responde de él, por la médula, como el conteo de fotos
tras su cirugía. Es el territorio donde la mano
ejecutora va a trabajar: ahí un dato fijado no se
expresa ni se niega — se dice.

## El ciclo, como el de las fotos de Immich
- **Tomarlo:** el recolector, en su modo multimedia,
  consulta la API de Jellyfin con la llave de la casa
  (`/Igor/jellyfin.key` en la Legion, nunca en el
  código): las bibliotecas con el conteo de sus
  elementos y los totales por clase — películas,
  series, episodios, canciones, otros vídeos — y deja
  el inventario junto a las instantáneas.
- **Procesarlo:** Igor recoge los inventarios por el
  brazo (`POST /multimedia/procesar`), guarda el
  informe como hecho y **refresca el parte en cada
  pasada** — la lección de la cirugía de fotos: fijarlo
  solo al presentar convertía un fallo transitorio en
  daño permanente, y su error se dice en la bitácora.
- **Responderlo:** la pregunta de contenido trae el
  parte tal cual. Sin parte, la verdad de script: aún
  no lo hay y cómo nace.

## El servicio, también por la médula
La línea de Jellyfin en el tablero de servicios se
dice tal cual desde esta cirugía, sin la expresión del
cerebro que rige para los demás servicios desde el
fallo del 2026-12-04. Su estado es un dato, no una
expresión — y fue un informe de Jellyfin inventado por
el cerebro, en diciembre, el que enseñó a la casa lo
que cuesta dejar un dato en manos de la prosa.

## La autenticación en Jellyfin 12
La llave se crea en el panel (Avanzado → Claves API) y
vive en `/Igor/jellyfin.key`. Ojo con la trampa de la
versión 12: retiró los esquemas viejos (`X-Emby-Token`
y `?api_key=`) y responde 401 a todo con ellos —
**indistinguible de una llave mala**, aunque la llave
esté registrada y sea exacta. La forma que acepta es
la cabecera `Authorization` con el esquema MediaBrowser
completo (`Client`, `Device`, `DeviceId`, `Version`,
`Token`). Cazado en el campo el 2026-12-05: dos llaves
buenas «fallaron» antes de dar con el esquema.

## Límites y leyes que la gobiernan
El parte es el conteo del último inventario procesado,
con su fecha a la vista: entre inventario e inventario
el catálogo puede moverse y el parte no lo sigue — no
es una lectura en vivo, es el estado fijado. La llave
de la API vive fuera del repositorio y del chat, en el
archivo de la Legion con permisos de dueño, como la de
Immich.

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
