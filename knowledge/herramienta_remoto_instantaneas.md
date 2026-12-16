# remoto.instantaneas

## Qué hace
Lista las instantáneas que el recolector ha dejado en la Legion,
incluidas las atrasadas: el parte de sentidos de la casa lejana,
esperando ser procesado.

## Qué la dispara
La revisión de la casa la trae siempre; también el ciclo de
procesamiento de instantáneas, para saber qué falta.

## Qué lee y qué toca
Lista por el brazo (SSH) la carpeta de instantáneas en la
Legion. No toca nada. Permiso: lectura.

## Qué devuelve
Los nombres de las instantáneas presentes.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan o del ciclo
que la llamó. Lo ya procesado no se reprocesa (C-01).

## Límites y leyes que la gobiernan
Listar no es procesar: el juicio de cada instantánea (umbrales,
alertas, interpretación) vive en su página del libro. Bajo la
ley de etapa, Igor observa y aprende.

## Nota de la mano del correo (2026-12-10)
internal/tools/remote/remote.go registra ahora también
la herramienta remoto.correo, que cuenta los buzones de
poste en la Legion. La conducta de esta página no
cambia; la mano nueva tiene su propia página
(herramienta_remoto_correo.md).

## Actualización 2026-12-15 (core en verde)
El brazo registra además las manos de correo
(listar, leer, marcar, archivar con puerta); la
conducta de instantáneas no cambia.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

Nota 2026-12-15 (alta 29): el brazo ganó una costura examinadora solo para tests; en producción sigue saliendo por SSH o local como siempre.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
