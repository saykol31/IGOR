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

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

Nota 2026-12-15 (alta 24): el ingreso trabaja por el asa de la biblioteca (os.Root), valida cada ruta del detalle, rechaza enlaces que escapan y el nombre de detalle no puede salir de la carpeta de salida.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

Medias repasada 2026-12-15: la subida cierra y une la goroutine del tubo siempre; «created» sin enviar el archivo no es éxito; con fallidas la corrida devuelve error tras escribir el informe.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): la salida del ingreso es directorio privado (750) con informes 640; la base de Immich se une sin concatenar (sin usuario/clave ni consulta escondida) y la llave se valida antes de viajar en cabecera.

> 2026-12-15 (bajas familia 8, concurrencia menor): el buffer con tope que comparten Stdout y Stderr escribe bajo llave; ninguna línea se pierde ni corre contra la otra.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.

Nota 2026-12-15 (rebanada 9 de bajas, familia 7): `-limite` negativo es error declarado, no «todas» en silencio; 0 sigue siendo todas y positivo recorta.

> 2026-12-15 (campo, despliegue del recolector): el parte del recolector nace 640 con el grupo del directorio de salida (igor en la Legion), no con grupo root — el recolector corre como root y el 640 de familia 1 dejaba al brazo igor@omv fuera, con /salud todo desconocido. Y la sonda etiqueta las unidades UNIDAD|docker|/UNIDAD|smbd|: un recolector viejo que manda «active» pelado deja docker y samba desconocidos en el Igor nuevo.
