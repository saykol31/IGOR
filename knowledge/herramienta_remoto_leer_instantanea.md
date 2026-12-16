# remoto.leer_instantanea

## Qué hace
Lee una instantánea por su nombre de archivo (argumento:
nombre) desde la Legion: abre el parte que el recolector dejó y
lo trae a casa.

## Qué la dispara
El ciclo de procesamiento de instantáneas, por cada nombre que
remoto.instantaneas lista y que aún no está procesado.

## Qué lee y qué toca
Lee el archivo por el brazo (SSH). No toca nada. Permiso:
lectura.

## Qué devuelve
La instantánea entera: volúmenes, SMART, servicios y el resto
del parte de esa corrida.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: entrega el parte al ciclo, que es quien
lo juzga y avisa.

## Límites y leyes que la gobiernan
Una instantánea ilegible se anota en la bitácora y se sigue con
la siguiente: un parte roto no detiene la casa. Bajo la ley de
etapa, Igor observa y aprende.

## Nota de la mano del correo (2026-12-10)
internal/tools/remote/remote.go registra ahora también
la herramienta remoto.correo, que cuenta los buzones de
poste en la Legion. La conducta de esta página no
cambia; la mano nueva tiene su propia página
(herramienta_remoto_correo.md).

## Actualización 2026-12-15 (core en verde)
El brazo registra además las manos de correo
(listar, leer, marcar, archivar con puerta); la
lectura de instantánea no cambia.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

Nota 2026-12-15 (alta 29): el brazo ganó una costura examinadora solo para tests; en producción sigue saliendo por SSH o local como siempre.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
