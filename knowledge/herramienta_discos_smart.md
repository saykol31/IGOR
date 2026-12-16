# discos.smart

## Qué hace
Lee la salud SMART de un disco (argumentos: disco, p. ej.
/dev/sda; sat: true si va tras puente USB/SATA): lo que el
propio disco dice de sí mismo.

## Qué la dispara
La revisión de la casa la llama una vez por cada disco
descubierto en esta máquina; también un plan abierto que la
nombre.

## Qué lee y qué toca
Interroga al disco por SMART. No toca nada. Permiso: lectura.

## Qué devuelve
El veredicto SMART: salud, sectores pendientes y reasignados,
temperatura — los datos que los umbrales de las instantáneas
juzgan después.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: devuelve los datos. Las alertas (SMART
FAILED, sectores que suben, disco caliente) nacen en la
evaluación de instantáneas contra sus umbrales.

## Límites y leyes que la gobiernan
Bajo la ley de etapa, Igor observa y aprende; reemplazar un
disco enfermo es decisión y ejecución de Esequiel.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): el desgaste NVMe (percentage_used) se guarda y se reporta solo si se midió; sin veredicto SMART la salud es desconocida, no FAILED inventado.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
