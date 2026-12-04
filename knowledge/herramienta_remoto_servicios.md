# remoto.servicios

## Qué hace
Lee el estado de los servicios de la Legion por el brazo (SSH):
docker, samba, poste y jellyfin — y el de jellyfin llega con su
veredicto cruzado, sonda HTTP × contenedor.

## Qué la dispara
La ruta cerrada de estado de un servicio (nombrar jellyfin,
poste, samba, docker, omv, immich, qbittorrent, llama, nwaku…),
la revisión de la casa, y el pulso del monitor.

## Qué lee y qué toca
Entra por SSH a la Legion con la identidad verificada por huella
(la de HOUSE.md): sin huella no hay SSH (R-3). Lee estados; no
toca ningún servicio. Permiso: lectura.

## Qué devuelve
El tablero: cada servicio con su estado y su detalle, y
Jellyfin con el veredicto de las dos vías.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde a quien la llamó. Las alertas
de caídas verificadas son del monitor (dos fallos seguidos).

## Límites y leyes que la gobiernan
Los servicios no viven en esta máquina: su estado se lee en la
Legion o no se sabe. Bajo la ley de etapa, Igor observa y
aprende; no actúa sobre los servicios por ella.
