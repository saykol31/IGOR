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
