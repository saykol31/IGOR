# El vigía del correo

## Qué hace
Es el vigía del correo, el piso 2 del circuito
reverberante del correo (fallo del 2026-12-10): cuando
un remitente desconocido escribe **5 correos en 7 días
o menos**, Igor propone clasificarlo y espera el fallo
de Esequiel. La clasificación que se hizo a mano el
2026-12-10, convertida en circuito.

## Qué la dispara
Su propio reloj: una ronda al arrancar y después cada
seis horas, que la frecuencia del correo se mide en
días.

## Qué lee y qué toca
La mano de los remitentes cuenta por el brazo los
correos de los últimos siete días por dominio, leyendo
la cabecera From de cada correo en los buzones de
poste. El cruce es contra la libreta REMITENTES.md de
la memoria: todo dominio escrito ahí es conocido, diga
la clase que diga al lado — el archivo manda, como la
libreta de la red. Su memoria entre rondas vive en la
tabla de estados, clave «vigia-correo».

## Qué devuelve
Silencio, salvo un caso: la **alerta** «Remitente nuevo
frecuente», con el dominio y su cuenta de la semana. La
propuesta queda como nota: el fallo de Esequiel sobre
ese remitente es material de ficha y de corpus.

## Cuándo calla y cuándo avisa
1. **Clasificado en la libreta** → silencio, escriba lo
   que escriba.
2. **Desconocido bajo el umbral** → silencio.
3. **Desconocido con 5 o más en la semana** → propone
   una vez; recordatorio como máximo cada tres días.
4. **Clasificado o callado** → la propuesta muere sola.

## Límites y leyes que la gobiernan
Propone, no ejecuta: cerrar una puerta sigue siendo
orden con aprobación. El umbral — 5 en 7 días — es de
Esequiel. La cuenta es por dominio y de toda la casa:
un remitente que escribe a varios buzones suma en uno.

Nota 2026-12-15: el estado del vigía se carga y guarda
con el helper genérico de `vigia_estado.go`; clave, JSON
y conducta ante estado ausente o ilegible, iguales.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.

> 2026-12-15 (rebanada 2 medias repasada): libreta REMITENTES.md ilegible ya no propone a todos: sin libreta no se juzga.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el directorio de datos de Igor nace privado (750) y el preexistente flojo se aprieta al arrancar.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
