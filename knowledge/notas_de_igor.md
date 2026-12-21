# Las notas de Igor

## Qué hace

Igor se escribe notas a sí mismo en su cuaderno de notas: textos cortos que el sistema guarda en el índice de texto completo con clase propia, «nota», para encontrarlos después por sus palabras. La nota es materia pensada — no la materia prima de mensajes e informes —: cada una lleva dentro su fecha y su fuente, y dice una sola cosa que vale la pena recordar.

## Qué la dispara

Dos puertas, y ninguna es el modelo. La primera es el dictado: un texto que abre con «anota:», «anota esto:» o «anota que» es una nota, no una orden — la ruta es cerrada y va antes que las demás, así que «anota: revisa la casa» anota esa frase y no revisa nada. La segunda es el sistema tras un ciclo: cuando el vigía de red confirma a alguien nuevo y lanza su alerta, deja también la nota del hecho, para que la alerta pase y el hecho quede.

## Qué lee y qué toca

Escribe en el índice (search_index) con clase «nota» y una referencia única por nota; no toca hechos, mensajes ni documentos. La escritura la hace el coordinador con AnotarNota: compone el texto con su sello — día, fecha y hora de la casa — y la fuente entre paréntesis: «de Esequiel» si fue dictada, «del vigía de red» si nació de su alerta.

## Qué devuelve

Al dictado, la confirmación trae la nota entera tal como quedó escrita: «Anotado. Nota del viernes, 4 de diciembre de 2026 — 19:46 (de Esequiel): …». Después, la nota vive en el índice: la búsqueda la encuentra por sus palabras, y la memoria recuperada que entra en la ventana la trae con su clase — «(nota)» — junto a hechos y documentos.

## Cuándo calla y cuándo avisa

La nota no avisa: no es una alerta ni un acuse, es memoria. Escribirla no interrumpe a nadie. Un dictado sin cuerpo no guarda nada y lo dice: «Sin texto no hay nota».

## Límites y leyes

La nota nace de una observación o de la palabra de Esequiel, nunca de una invención del modelo: el modelo no tiene manos, y esta es una mano más, con su puerta — el modelo puede expresar una nota que el sistema escribió, no escribirla él. La clase «nota» está separada de «mensaje» a propósito: ninguna nota vuelve a la ventana como precedente disfrazado, la cámara de eco que se cerró con la hora. Una nota no se renueva como un documento: cada una es suya, con su sello; si una nota resulta mala, se extirpa por su frase con la cirugía del reloj, como cualquier invención que echa raíz.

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
La nota dictada sigue entrando antes que las
demás rutas y se confirma entera; el coordinador
suma ficha-dato, descerebrado y libro RAA sin
cambiar la escritura de notas.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

Nota 2026-12-15: el estado del vigía se carga y guarda
con el helper genérico de `vigia_estado.go`; clave, JSON
y conducta ante estado ausente o ilegible, iguales.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (rebanada 2 medias repasada): la propuesta de captura lleva canal y fecha y caduca a la media hora.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la búsqueda de memoria tiene techo de 100 hallazgos aunque el llamador pida más.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 8, concurrencia menor): la carpeta del diario Markdown se fija y se lee bajo llave.

> 2026-12-15 (bajas familia 3, reloj/zona/contratos/parseo): los sellos llevan desplazamiento de zona, «hoy» del correo se parsea y se convierte a la zona local, el atraso de la instantánea no se redondea, los recortes son por runas sin partir UTF-8, los contratos llevan versión y validan fecha real, rango y cotas, la basura JSON tras el cierre rechaza, el campo nuevo del recolector ya no rompe la lectura del parte, el nombre de parte exige calendario real y el contador solo acepta campos exactos y kWh decimal llano.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
