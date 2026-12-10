# El cerebro primitivo

## Qué hace
Clasifica los acontecimientos de la casa en una clase de la
tabla de Esequiel y devuelve dos bits: si se avisa y si se
despierta al motor. No conversa, no redacta informes, no
decide nada destructivo: clasifica, y la casa actúa con su
veredicto.

## Su puerta: la formación reticular
Nadie habla con el primitivo directamente. La formación
reticular es su única puerta: el servicio del primitivo
recibe el acontecimiento por un canal de Go y espera el
veredicto en el canal de respuesta del propio mensaje, con
un plazo de dos segundos. Si el primitivo no responde
dentro del plazo, la reticular aplica el respaldo de la
médula y sigue: el tronco nunca se bloquea esperándolo.

## El respaldo de la médula
Cuando el primitivo no responde — ausente, sin iniciar,
detenido o fuera de plazo — el veredicto es el respaldo de
la médula (respaldo-medula): se avisa y no se despierta a
Qwen. Nada se pierde en silencio, y el motor no se molesta
con un «quizá».

## Presencia declarada
Al arrancar, el tronco sabe si el primitivo cargó y lo
dice dos veces: en la bitácora y en el pulso de salud, que
lo declara junto al cerebro mayor (presente o ausente).
Un primitivo ausente es un estado con nombre, no un error
silencioso: la casa sigue por médula.

## Qué lee y qué toca
Lee una sola cosa: el archivo de pesos en formato PRIM
que el entorno nombra (IGOR_PRIMITIVO_PESOS). La suma
SHA-256 del archivo se verifica antes de construir pieza
alguna; si no cuadra, el primitivo se declara ausente. No
escribe memoria, no toca servicios, no llama a Qwen.

## De dónde salen los pesos
Entrenar es trabajo del banco, nunca de la casa: la
herramienta de entrenar el primitivo lo cría con el corpus
de la casa, lo examina contra la tabla de seis filas de
Esequiel y escribe los pesos con su tarjeta. El Igor
desplegado solo infiere.

## Límites y leyes que la gobiernan
La tabla es de Esequiel y vive en el código: el modelo
dice la clase y los dos bits salen de la tabla, nunca del
modelo. La duda sube: lo que el primitivo no sabe
clasificar con confianza se declara anomalía y lo mira el
motor. En la rebanada 4 la puerta quedó conectada y
declarada; ningún flujo de la casa consume aún los
veredictos — eso llega con el examen de campo.
