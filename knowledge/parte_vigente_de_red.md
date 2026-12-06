# El parte vigente del censo de red

## Qué hace
Mantiene **un solo estado** de la presencia en la red
de la casa: el parte vigente del censo — el resumen
del barrido más nuevo, tal cual. La pregunta de
presencia — quién respondió, qué equipos están
conectados, cuántos dispositivos hay — se responde de
él, por la médula, como el conteo de fotos y el
catálogo de Jellyfin tras sus cirugías. Es la tercera
cirugía del reloj, del 2026-12-05.

## Por qué nació
Hasta esta cirugía, la presencia en la red solo vivía
como resúmenes sueltos en el índice, y el cerebro
respondía rumiando el que el índice le devolviera:
llegó a hablar del barrido del mediodía a las nueve
de la noche, y a concluir «no hay dispositivos
inactivos» de un censo que solo lista a los que
respondieron. Un censo no puede probar una ausencia:
el equipo apagado o dormido no aparece en la tabla, y
por la ley del vigía la ausencia no es inactividad.

## El ciclo, como el de las fotos y el multimedia
- **Tomarlo:** el recolector barre la red cada cinco
  minutos en la Legion y deja el censo junto a las
  instantáneas.
- **Procesarlo:** `POST /censo/procesar` fija el parte
  con el censo más nuevo. Y la lectura lo refresca:
  **cada pregunta de presencia corre el ciclo antes de
  responder** — el parte nunca se sirve rancio. Si el
  refresco falla, el error queda en la bitácora y se
  sirve el parte guardado.
- **Responderlo:** la ruta medular dice el parte tal
  cual — el barrido, su hora, la red y la lista de los
  que respondieron, con su IP, su MAC y su estado. Sin
  parte, la verdad de script: aún no lo hay y cómo
  nace.

## Lo que el parte no dice
El parte lista a los que **respondieron** en el último
barrido. No nombra a los ausentes ni concluye sobre
ellos: quién no está en la lista puede estar apagado,
dormido o fuera de casa, y el parte no lo distingue.
El vigía sigue siendo otra pieza: él juzga cada censo
contra la libreta con su regla de los tres pisos y
alerta de los desconocidos; su estado de trabajo es
suyo y no es este parte.

## Límites y leyes que la gobiernan
El parte es el último barrido procesado, con su hora
a la vista: entre barrido y barrido la red puede
moverse y el parte no lo sigue en vivo — es el estado
fijado, refrescado en cada lectura. La frescura la da
el ciclo, no la prosa: un dato fijado no se expresa,
se dice.
