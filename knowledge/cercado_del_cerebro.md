# El cercado del cerebro

## Qué hace

Reparte el papel de cerebro activo entre los extremos de
Qwen con un arrendamiento: un solo titular piensa y
escribe, cada ascenso de titular sube la época, y la
memoria solo acepta escrituras de la época vigente. Es el
cercado que impide que un cerebro ya relevado siga
dejando sus palabras en la casa.

## Qué la dispara

Cada pensamiento que un extremo responde: el coordinador
asegura el cerebro que respondió — latido si ya era el
titular, reclamo si el arrendamiento estaba libre o
caducado — y la respuesta solo se usa si ese extremo es
el titular con autoridad.

## Qué lee y qué toca

Lee el arrendamiento (titular, época, caducidad) y la
época atómica del coordinador. Toca la época al ascender
un titular y levanta el cercado de la memoria
(`FijarEpocaMinima`) en el mismo acto. Las anotaciones de
la conversación escriben con la época leída una sola vez.

## Qué devuelve

La palabra del cerebro con autoridad, o ninguna: si un
suplente responde sin poder reclamar el arrendamiento, su
respuesta se descarta entera — no se entrega, no se anota
— y en las instantáneas el informe sigue por el camino
seco, sin su interpretación.

## Cuándo calla y cuándo avisa

Avisa cuando una respuesta no se anota porque su época ya
no está vigente, y cuando un extremo responde sin poder
reclamar el arrendamiento, nombrando al titular. Calla en
cada latido que renueva sin novedad.

## Límites y leyes

- La época del coordinador es atómica y cada cierre la lee
  una sola vez: ningún camino decide con un número y
  escribe con otro.
- La comprobación de época va dentro del encargo de
  escritura, en el instante de escribir: comprobar fuera
  dejaba una ventana en la que el cercado subía y el
  mensaje aterrizaba igual.
- El arrendamiento vive en la memoria de este proceso:
  este cercado garantiza la exclusión entre los caminos de
  un solo Igor. Entre procesos o máquinas no hay cercado —
  esa mitad quedó fallada como no-hacer mientras Igor sea
  un solo proceso.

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
El cercado sigue mandando sobre qué palabras se
anotan; las rutas nuevas (ficha-dato, descerebrado)
no escriben con época ajena.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (rebanada 3 de la repasada, altas 16–18 brain y concurrencia): Pensar contra Cerrar ya no envía sobre la cola cerrada y Arrancar registra su goroutine bajo llave; la arena nace con los techos de la casa si la configuración calla, techo cero es región cerrada y la reserva no se viola en silencio; el veredicto de identidad del modelo caduca también cuando es afirmativo, así un modelo cambiado bajo la misma URL se re-coteja.

> 2026-12-15 (rebanada 2 medias repasada): lease caducado no revive por latido ni con la misma época: reclamar tras caducar sube la época y cerca al zombi.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la búsqueda de memoria tiene techo de 100 hallazgos aunque la API pida más.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 8, concurrencia menor): con la cola del cauce llena, Cerrar despierta con error al Pensar que espera hueco en vez de colgar tras él; y el mini de intención no cachea el «sin modelo» de una lectura a mitad de escritura: al completarse el archivo, la próxima mirada lo carga.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.

> 2026-12-16 (historia con hora): cada mensaje de la conversación reciente entra a la ventana estampado con su hora real de registro en America/Chicago —[2026-12-16 08:44 America/Chicago]— desde el created_at guardado; sin hora legible se declara «hora no registrada». Sin estampa el motor reciclaba la última hora leída como hora de recepción.

> 2026-12-20 (estampa interna): la estampa de hora de la
> historia orienta al motor dentro de la ventana, pero no
> se muestra en el chat. La ventana lo dice («nunca las
> reproduzcas») y la salida del motor se limpia de forma
> determinista (limpiarEstampaHistoriaRespuesta) antes de
> responder o anotar: si el 4B imita el encabezado
> «[AAAA-MM-DD HH:MM America/Chicago]», sale sin él. Una
> fecha citada dentro de la frase es contenido y se queda.
