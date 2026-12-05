# La ejecución del ingreso

## Qué hace

Es el brazo que trabaja: Igor ordena por su API, el brazo
lanza la mano (el recolector) en la Legion, vigila la
corrida completa — ingreso, inventario posterior,
procesado de ambos — y presenta la cuenta con su
comprobación. La orden es la ruta con llave, no una frase
al pasar.

## Qué la dispara

La ruta de ejecución del ingreso, con la llave de
Esequiel y su aprobación vigente: la aprobación se
consume solo si la corrida arranca de verdad.

## Qué lee y qué toca

Lee la foto previa de ingresos, el estado de la mano por
el vigilante y los informes que la corrida deja escritos.
Toca la Legion por SSH: lanza la mano en segundo plano
con su registro, y no toca la biblioteca por otro camino.

## Qué devuelve

La cuenta del ciclo con su veredicto de tres desenlaces:
cuadra, no cuadra o no verificable. La ausencia de
evidencia es su propio desenlace — nunca un «cuadra»
prestado.

## Cuándo calla y cuándo avisa

Avisa si la mano no llega a arrancar, si no se la ve
trabajar tras el lanzamiento, si el ciclo no cierra en su
plazo o si el inventario posterior no se pudo lanzar.
Calla mientras la mano trabaja.

## Límites y leyes

- El arranque se prueba, no se declara: el lanzamiento
  devuelve el PID y la prueba de que el proceso sigue
  vivo dos segundos después. Sin esa prueba no hay
  corrida y la aprobación no se consume.
- La ausencia del proceso solo significa «terminó» si
  antes se la vio trabajar: nunca vista es otro
  desenlace, y el ciclo se detiene ahí.
- De Immich solo sube lo que el chequeo acepta con la
  palabra «accept»: lo desconocido es un fallo con
  nombre, nunca una subida por descarte.
- La subida va en streaming: ningún archivo vive entero
  en la memoria del recolector antes de enviarse.
