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

## Nota de la mano del correo (2026-12-10)
internal/tools/remote/remote.go registra ahora también
la herramienta remoto.correo, que cuenta los buzones de
poste en la Legion. La conducta de esta página no
cambia; la mano nueva tiene su propia página
(herramienta_remoto_correo.md).

## Actualización 2026-12-15 (core en verde)
El brazo registra además las manos de correo
(listar, leer, marcar, archivar con puerta); la
conducta de servicios no cambia.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

Nota 2026-12-15 (alta 29): el brazo ganó una costura examinadora solo para tests; en producción sigue saliendo por SSH o local como siempre.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
