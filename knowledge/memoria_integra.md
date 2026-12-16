# Memoria íntegra y con versiones

## La integridad manda al arrancar
Al abrir la memoria, antes de atender a nadie, Igor
pasa el `integrity_check` entero de SQLite (Y). Si
alguna línea no dice «ok», la apertura falla con el
daño nombrado: Igor no se levanta sobre una memoria
rota fingiendo que recuerda. Una base corrupta es un
alto, no una improvisación.

## Los hechos tienen versiones
Cada hecho lleva su número de versión desde que nace
(la 1). Corregirlo — `CorregirHecho` — no pisa su
historia: el texto saliente se archiva en
`fact_versions` con su número, su fuente y su fecha;
el hecho queda con el texto nuevo y la versión
siguiente, y su entrada en el buscador se repone, de
modo que el índice encuentra lo nuevo y deja de
encontrar lo corregido. `HistorialDeHecho` devuelve
las versiones salientes en orden: lo que Igor creía
antes, y cuándo lo dejó de creer.

## Por qué importa
La casa ya pagó una vez el precio de un hecho falso
con buena redacción: la frase inventada que se repetía
como cierta. Con versiones, una corrección es un acto
con historia — se puede ver qué cambió, qué decía
antes y de qué fuente vino cada texto — en vez de una
reescritura silenciosa que nadie puede auditar.

## Límites y leyes que la gobiernan
La integridad se comprueba al abrir, no en continuo:
un daño a mitad de corrida lo cazan las escrituras o
la próxima apertura. Las versiones guardan los textos
salientes de los hechos; las conversaciones y los
demás registros tienen sus propias leyes.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la búsqueda de memoria tiene techo de 100 hallazgos aunque el llamador pida más.

> 2026-12-15 (bajas familia 8, concurrencia menor): la carpeta del diario Markdown se fija y se lee bajo llave.
