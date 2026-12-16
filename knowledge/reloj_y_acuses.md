# El reloj y los acuses

## Qué hace
Dos piezas del sistema, no del modelo: el sello de la hora en
cada ventana, y la voz que cuenta la vida de cada trabajo.

## Qué la dispara
El sello se estampa en cada ensamblado de la arena —
conversación, interpretación de instantáneas y planificador —.
Los acuses nacen con cada cambio de estado de un trabajo en la
Cola.

## Qué lee y qué toca
El sello lee el reloj del sistema donde corre Igor y escribe
una línea en el prompt: «## Ahora / Es viernes, 4 de diciembre
de 2026 — 15:17, hora de la casa.» Los acuses leen el banco
`memory/acuses_igor.txt` y publican eventos que la outbox
persiste antes de difundir: evento guardado no se pierde aunque
el puente esté caído, y al reconectar se repone en orden sin
repetir lo ya confirmado.

## Qué devuelve
Al modelo, la fecha y la hora de la casa en cada petición. A
Esequiel, los acuses por estado: Recibido, Aceptado, En cola,
Ejecutando, Esperando autorización, Verificando, Cumplido,
Fallido, No verificable — cada uno con el título de la tarea.

## Cuándo calla y cuándo avisa
El sello no calla nunca: va en todas las ventanas. Los saludos
del banco solo salen en su banda (días 5–12, tardes 12–20,
noches 20–5); fuera de hora, esa frase no existe para el sorteo.

## Límites y leyes que la gobiernan
La hora es un hecho del sistema y viaja en la ventana para
cualquier motor que se monte: el modelo no tiene reloj, Igor
sí. La identidad manda usar el sello — nunca decir que no se
tiene acceso a la hora. Y la memoria recuperada no trae
mensajes: un error viejo no se vuelve precedente (rebanada 0).

## Actualización 2026-12-15 (core en verde)
Los acuses se acuerdan a la intención clasificada
por el primitivo; la hora sigue siendo sello del
sistema, nunca del modelo.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.
