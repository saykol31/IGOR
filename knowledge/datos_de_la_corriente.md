# Los datos de la corriente: el contador se alimenta por el brazo

## Qué hace
La vigía del contador ya no juzga con lo que haya en
una ruta local olvidada: en **cada lectura**, antes de
correr el núcleo, el brazo trae de la Legion la copia
vigente del CSV de la corriente y la deja en la ruta
local que el contador come. El contador — el programa
cerrado de la casa — sigue decidiendo; Igor solo se
asegura de que decida con los datos de hoy.

## La cadena completa
- **La fuente:** la cadena de SMT alimenta
  `/Igor/contador/DailyData.csv` en la Legion, una vez
  al día, como root y con permisos 600. Es la carpeta
  de la cadena, no la del brazo: la cuenta `igor` no
  entra ahí, y no debe.
- **El puente:** el recolector, en su modo contador,
  copia el CSV a la carpeta de instantáneas
  (`datos-corriente.csv`), fiel byte a byte, con su
  temporizador diario a las 14:05 — tras la recogida —
  y una corrida al arrancar. Es el mismo puente que el
  pulso de servicios tras su sellado: la Legion expone
  el dato donde el brazo llega, sin abrir la puerta de
  la fuente.
- **La traída:** `LeerDatosCorriente` lee la copia por
  el brazo; `sincronizarDatosCorriente` la escribe en
  la ruta local de forma atómica (temporal y renombre:
  el contador nunca lee un archivo a medio escribir) y
  deja el evento en la bitácora — cuántos bytes
  llegaron de la Legion.

## Cuando la traída falla
La copia local anterior **se queda**, y el error se
dice en la bitácora, nunca se traga. Una traída vacía
o que no parece un CSV tampoco toca la copia: un dato
malo no pisa a uno bueno. El contador sigue juzgando
con lo último bueno que hubo, y sus propias guardas
(sin datos, guardia roja) dirán lo que haya que decir
si la fuente se seca de verdad.

## Límites y leyes que la gobiernan
Lo cerrado va a script y lo abierto va a Igor: el
contador sigue siendo el programa cerrado que calcula
y decide; esta pieza solo le garantiza la materia
prima fresca. La frescura real es la de la cadena —
un dato por día —: la traída no inventa datos entre
recogida y recogida, trae el último que la Legion
tiene, y la fecha de su última fila está a la vista
en el propio CSV.

> 2026-12-15 (rebanada 2 medias repasada): la revisión más nueva (REVISION_DATE) manda sobre el orden del archivo y un día sobre 500 kWh no entra: techo anti-basura en crudo, acumulado y resumen.

Nota 2026-12-15 (rebanada 9 de bajas, familia 7): la corriente local tiene techo de 16 MiB con error declarado al pasarlo, sin entregar parcial, y un FIFO en el lugar del CSV es error, no bloqueo.
