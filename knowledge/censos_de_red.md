# Censos de red

## Qué hace
Procesa los censos que la mano de red levanta en la LAN y deja su
informe en la memoria y en el difusor: cuántos dispositivos
respondieron y en qué red.

## Qué la dispara
El ciclo de procesamiento (POST /red/procesar). La mano corre en
la Legion en modo -red y deja el censo; Igor lo recoge por el
brazo.

## Qué lee y qué toca
Lee el censo por el brazo (SSH). Aprende el resumen como hecho
(clase «red», fuente «censo») y avisa por el difusor. No toca la
red: la mira.

## Qué devuelve
El aviso «Censo de red listo» con el total de dispositivos y la
red censada.

## Cuándo calla y cuándo avisa
Avisa cada censo procesado, nivel info.

## Límites y leyes que la gobiernan
La respuesta sobre los dispositivos de la casa sale del censo,
no del modelo: hasta que esta pieza existió, Igor no veía la red
interna y el modelo rellenaba con lo que tuviera a mano. Los
nombres de los dispositivos salen del DNS inverso del censo.
