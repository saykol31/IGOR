# Estado de un servicio

## Qué hace
Responde por el estado de los servicios de la Legion que el
brazo vigila. Si la pregunta nombra **uno en concreto**, lo
expresa el cerebro con su voz, desde la línea de ese servicio
puesta como observación en su ventana. Si la pregunta es por
los servicios en general, devuelve el tablero entero. Su
plan es de pura lectura: OBSERVAR (Q) es su única fase.

## Qué la dispara
Nombrar un servicio de la casa: jellyfin, poste, samba,
docker, omv, immich, qbittorrent, llama (el cerebro), nwaku o
las actualizaciones. «Legion» y «servidor» son el lugar, no un
servicio.

## Qué lee y qué toca
La lectura es siempre la misma mano cerrada: el plan de un
paso con remoto.servicios, que entra por SSH a la Legion y
trae el tablero con el veredicto cruzado de Jellyfin. No toca
ningún servicio. Lo que cambia es la respuesta, no la lectura.

## Qué devuelve
- **Un servicio nombrado:** su línea del tablero entra en la
  ventana como observación y el cerebro la expresa — «Jellyfin
  está activo» dicho por Igor, no el informe pegado. El resto
  del tablero no entra en la ventana.
- **Sin cerebro:** la degradación honesta es la línea sola de
  ese servicio, sin el informe entero.
- **Pregunta general** (ningún servicio, o varios): el
  informe del tablero completo, como siempre.
- **Pregunta de dato** («¿cuál es la IP de…?», el hostname):
  no es esta ruta — se responde de la memoria, de los hechos
  de la casa.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde a la pregunta. Las alertas
de caídas verificadas son del monitor de servicios, no de
esta ruta.

## Límites y leyes que la gobiernan
El estado se lee de verdad o no se dice: la mano es cerrada y
determinista; la voz es del modelo, pero habla desde la
observación que la mano le puso delante — nunca desde su
entrenamiento. Dos servicios nombrados no son «uno en
concreto»: esa pregunta recibe el tablero.

## Nota de la rebanada 4 del primitivo (2026-12-09)
internal/core/coordinator.go, donde vive esta capacidad,
guarda ahora también el servicio del cerebro primitivo
que el coordinador atiende por la puerta de la formación
reticular (FijarPrimitivo, ClasificarEvento). La conducta
de esta página no cambia; el órgano nuevo tiene su propia
página (cerebro_primitivo.md).

## Nota del parte del correo (2026-12-10)
El correo tiene ahora su parte vigente, su ruta
medular y su ingreso, espejo del de fotos. La
conducta de esta página no cambia; el órgano
nuevo tiene su propia página (parte_de_correo.md).

## Nota de la salida de qBittorrent (2026-12-10)
La pregunta por la IP de salida de qBittorrent
tiene ahora su ruta medular, cirugía del reloj.
La conducta de esta página no cambia; la ruta
nueva tiene su propia página
(salida_de_qbittorrent.md).

## Nota del parte de actualizaciones (2026-12-11)
Las actualizaciones pendientes tienen ahora su
parte vigente, contado con los índices frescos:
apt update solo para contar, nunca upgrade. La
conducta de esta página no cambia; la pieza nueva
tiene su propia página
(parte_de_actualizaciones.md).

## Nota de la captura de hechos (2026-12-11)
El dictado del dueño sin «anota» tiene ahora su
ruta: la médula propone guardarlo y escribe solo
con su «bien». La conducta de esta página no
cambia; la pieza nueva tiene su propia página
(captura_de_hechos.md).

## Actualización 2026-12-15 (core en verde)
Con motor presente, la línea del servicio sube
como ficha-dato y el motor la dice; si inventa un
número, cae la línea medida. Sin motor, reflejo
declarado y línea sola.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 medias repasada): la IP del túnel se parsea de verdad y el detalle ya no afirma el proveedor sin medirlo.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

Medias repasada 2026-12-15: estado nuevo «degradado» para docker con parte de los contenedores en pie (1 de 10 no es activo); 0 de 0 es desconocido y el monitor alerta también en degradado.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
