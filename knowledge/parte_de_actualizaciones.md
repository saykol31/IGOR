# El parte de actualizaciones

## Qué hace
Cuenta los paquetes pendientes de la Legion con los
índices frescos: la mano corre apt update — solo
contar, nunca upgrade — y el ingreso fija el parte
vigente con cuántos esperan y cuáles, con su fecha.

## Qué la dispara
El ingreso por su ruta, que el vigía de partes propone
cuando el parte pasa de siete días. La pregunta «¿cuántas
actualizaciones hay pendientes?» se responde del parte,
por la médula. Una orden de aplicar no es pregunta: la
cerca manda y aplicarlas es orden de Esequiel.

## Qué lee y qué toca
Los índices de apt de la Legion, refrescados al contar.
No instala ni actualiza nada.

## Qué devuelve
El parte con el conteo y los nombres. Sin brazo o sin
sonda, error con nombre: el hueco se dice, no se rellena.

## Límites y leyes que la gobiernan
Nació del fallo del 2026-12-11: sin refresco, el conteo
de la sonda de servicios decía 5 cuando eran 22. Contar
con índices viejos es contar a ciegas.

## Nota de la captura de hechos (2026-12-11)
El dictado del dueño sin «anota» tiene ahora su
ruta: la médula propone guardarlo y escribe solo
con su «bien». La conducta de esta página no
cambia; la pieza nueva tiene su propia página
(captura_de_hechos.md).

## Actualización 2026-12-15 (core en verde)
Con motor presente, el parte sube como ficha-dato
y el motor lo dice con la cuenta exacta; sin
motor, parte tal cual.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

Nota 2026-12-15: el estado del vigía se carga y guarda
con el helper genérico de `vigia_estado.go`; clave, JSON
y conducta ante estado ausente o ilegible, iguales.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 medias repasada): huella por coordinator.go: orden y marcas de procesado de la rebanada de vigías/correo.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): apt se cuenta por estructura, no por texto localizado: en español ya no cuenta cero; las unidades systemd se parsean por etiqueta, no por posición.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 3, reloj/zona/contratos/parseo): los sellos llevan desplazamiento de zona, «hoy» del correo se parsea y se convierte a la zona local, el atraso de la instantánea no se redondea, los recortes son por runas sin partir UTF-8, los contratos llevan versión y validan fecha real, rango y cotas, la basura JSON tras el cierre rechaza, el campo nuevo del recolector ya no rompe la lectura del parte, el nombre de parte exige calendario real y el contador solo acepta campos exactos y kWh decimal llano.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
