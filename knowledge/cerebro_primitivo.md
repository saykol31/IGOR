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

Nota 2026-12-15: la cáscara común de los tres peldaños (umbral, vocabulario y clases, aprender, perdida y veredicto) vive en primitivo_cascara.go; la matemática de cada motor no se movió.

Nota 2026-12-15 (medias NaN): umbral no finito o fuera de (0,1] cae a 0,5; confianza/pérdida NaN sube a anomalía; Epocas<=0 no marca entrenado; PRIM rechaza umbral/pesos no finitos al guardar y cargar.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

Nota 2026-12-15 (medias 8, conducta brain): Aprender suma al corpus y el vacío no borra; empate exacto gana la primera clase alfabética; pérdida con clase desconocida penaliza al máximo; truncación conserva el sobre y la cola; modeloCoincide coteja por tokens enteros y config vacía no acepta cualquier modelo.

Nota 2026-12-15 (rebanada 4 medias repasada, brain/security): las tablas de ruta son privadas y se rinden por copia; la forma de los clasificadores nace en el constructor y no se muta desde fuera, y el umbral se normaliza al usarlo; un pánico del clasificador rinde «no respondió» sin tumbar el proceso; la configuración de Qwen se valida, el adaptador no escapa de la casa y la respuesta truncada es error; el mini recarga cuando su modelo nace o cambia; el resumidor cerca el texto como dato y la identidad no la resume el modelo; la ventana del contador no se inventa tras su fin y las filas descartadas se cuentan.

Nota 2026-12-15 (bajas familia 4, brain): el tokenizador conserva signo y decimal y normaliza acentos; Serializar entrecomilla cada valor y un marcador plantado no colisiona; la historia system/tool no entra como segundo system, la arena aparta encabezados y recortar respeta su techo con la marca incluida; el cercado del resumidor neutraliza variantes; Qwen coteja identidad sin sostener el cerrojo en la red ni envenenar por cancelación ajena, el adaptador ambiguo o ilegible es error y la URL acepta IPv6 sin userinfo/query; Detener antes de Iniciar no mata la puerta; forma imposible o desbocada cae a la mínima; pérdida con corpus vacío es +Inf, no NaN; Pendientes sale en orden de concesión y lo no serializable no comparte hash.
