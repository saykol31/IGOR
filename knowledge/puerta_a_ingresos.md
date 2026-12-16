# Puerta A — ingresos de fotos

## Qué hace
Es la puerta de entrada de fotos a Immich: la mano pasa las
únicas por la puerta, y al cerrar el ciclo Igor deja la cuenta en
la memoria y en el difusor — subidas, ya estaban, fallidas.

## Qué la dispara
Un ingreso con nombre exacto: `ingreso-AAAAMMDD-HHMMSS.json`.
Los nombres que no son exactamente ese no entran. El ciclo se
procesa con POST /ingresos/procesar; la ejecución y la
cancelación de un ingreso van por /ingresos/ejecutar y
/ingresos/cancelar.

## Qué lee y qué toca
Lee los ingresos por el brazo, en la Legion. La mano sube a
Immich solo las únicas; lo ya presente no se duplica — la puerta
rechaza por duplicado lo que Immich ya tiene.

## Qué devuelve
El aviso «Ingreso de fotos terminado» con las tres cuentas, y el
resumen aprendido como hecho.

## Cuándo calla y cuándo avisa
Avisa al cerrar cada ingreso, una vez (C-01): lo ya procesado no
se vuelve a presentar.

## Límites y leyes que la gobiernan
Immich es subida en un sentido, no espejo: la puerta suma, no
sincroniza ni borra. La comprobación contra el inventario
siguiente dice si las cuentas cuadran.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

Nota 2026-12-15 (alta 24): las rutas del detalle se validan dentro de la biblioteca y el detalle escapa los nombres con salto de línea; una ruta que sale no se hashea ni se sube.

Nota 2026-12-15 (rebanada 9 de bajas, familia 7): una ruta con forma de cabecera (`[unicas x].jpg`) ya no se pierde ni abre la sección antes de tiempo, la de forma exacta viaja entrecomillada ida y vuelta, y las únicas duplicadas en el detalle se intentan una sola vez.
