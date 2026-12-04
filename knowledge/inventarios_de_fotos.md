# Inventarios de fotos

## Qué hace
Procesa los inventarios que la mano de fotos deja en la Legion y
presenta su informe: cuántas registradas, cuántas huérfanas,
cuántas ya en Immich, cuántas únicas y cuántas raras. Si entre el
inventario anterior y este hubo un ingreso, el informe trae la
comprobación: las cuentas cuadran o no cuadran.

## Qué la dispara
El ciclo de procesamiento (POST /inventarios/procesar). El
informe solo se presenta la primera vez (C-01); la cadena del
«anterior» se mantiene siempre, para que la comprobación del
próximo tenga contra qué cruzar.

## Qué lee y qué toca
Lee inventarios e ingresos por el brazo. Escribe el informe como
hecho en la memoria y un aviso de nivel info en el difusor. No
mueve una sola foto.

## Qué devuelve
El conteo de inventarios procesados; el informe vive en la
memoria y en el aviso.

## Cuándo calla y cuándo avisa
Avisa «Inventario de fotos listo» con las cinco cuentas. Un
inventario ya presentado no vuelve a avisar.

## Límites y leyes que la gobiernan
El inventario no mueve nada: el informe es lo que Esequiel falla
antes de que una sola foto cambie de sitio. Nada se borra ni se
sube desde esta pieza.
