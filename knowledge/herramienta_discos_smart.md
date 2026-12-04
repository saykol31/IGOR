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
