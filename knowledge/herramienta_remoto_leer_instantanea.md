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
