# El índice sobrio: los hechos pesan más que las palabras

## El fallo que lo parió (2026-12-05)
La IP de la Surface estaba en la memoria — un hecho de
la libreta: «La Surface de Esequiel está en <ip-lan>,
por wifi». Y sin embargo Igor respondía, una y otra vez,
«No se conoce la IP de la Surface», cada vez más largo
y más seguro. La búsqueda lo explicó: el hecho volvía
**último**, enterrado bajo las negativas que el propio
Igor había dado esa noche. Sus respuestas se indexan
como mensajes; un mensaje largo y repetido rankea en
FTS sobre una línea seca — y el cerebro, al abrir la
memoria, se leía a sí mismo y seguía a su propia
mayoría. El índice se bebía sus errores.

## La regla
`Buscar` ordena primero por **autoridad de la clase** y
luego por el rango de texto de siempre:

1. **hecho** — lo aprendido y lo importado de los
   archivos de la casa: el conocimiento.
2. **nota** — lo dictado por el señor de la casa.
3. **documento** — el libro y los documentos de
   contexto.
4. **mensaje** — la conversación, incluidas las
   respuestas del propio Igor: lo que se dijo, no lo
   que es verdad.

Es la ley de la capa de memoria y aprendizaje
operativo: **nunca convertir automáticamente una
respuesta en conocimiento permanente**. La conversación
sigue siendo encontrable — Igor puede recordar lo que
se habló — pero ya no manda sobre los hechos.

## Límites
El orden por clases no borra los mensajes malos del
índice ni corrige el hecho mal redactado: un hecho que
no lleva las palabras de su pregunta sigue costando
encontrarlo (la viñeta de la Surface no decía «IP»).
Y cuando la pregunta es sobre la conversación misma
(«¿qué te dije ayer?»), los mensajes llegan tras los
hechos que coincidan — el precio aceptado de que el
dato mande.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la búsqueda tiene techo de 100 hallazgos aunque el llamador pida más.

> 2026-12-15 (bajas familia 8, concurrencia menor): la carpeta del diario Markdown se fija y se lee bajo llave.
