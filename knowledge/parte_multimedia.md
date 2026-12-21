# El parte vigente del multimedia de Jellyfin

## Qué hace
Mantiene **un solo estado** del catálogo de Jellyfin de
la casa: el parte vigente del multimedia. Cada
inventario nuevo lo pisa; la pregunta por el contenido
— películas, series, episodios, bibliotecas — se
responde de él, por la médula, como el conteo de fotos
tras su cirugía. Es el territorio donde la mano
ejecutora va a trabajar: ahí un dato fijado no se
expresa ni se niega — se dice.

## El ciclo, como el de las fotos de Immich
- **Tomarlo:** el recolector, en su modo multimedia,
  consulta la API de Jellyfin con la llave de la casa
  (`/Igor/jellyfin.key` en la Legion, nunca en el
  código): las bibliotecas con el conteo de sus
  elementos y los totales por clase — películas,
  series, episodios, canciones, otros vídeos — y deja
  el inventario junto a las instantáneas.
- **Procesarlo:** Igor recoge los inventarios por el
  brazo (`POST /multimedia/procesar`), guarda el
  informe como hecho y **refresca el parte en cada
  pasada** — la lección de la cirugía de fotos: fijarlo
  solo al presentar convertía un fallo transitorio en
  daño permanente, y su error se dice en la bitácora.
- **Responderlo:** la pregunta de contenido trae el
  parte tal cual. Sin parte, la verdad de script: aún
  no lo hay y cómo nace.

## El servicio, también por la médula
La línea de Jellyfin en el tablero de servicios se
dice tal cual desde esta cirugía, sin la expresión del
cerebro que rige para los demás servicios desde el
fallo del 2026-12-04. Su estado es un dato, no una
expresión — y fue un informe de Jellyfin inventado por
el cerebro, en diciembre, el que enseñó a la casa lo
que cuesta dejar un dato en manos de la prosa.

## La autenticación en Jellyfin 12
La llave se crea en el panel (Avanzado → Claves API) y
vive en `/Igor/jellyfin.key`. Ojo con la trampa de la
versión 12: retiró los esquemas viejos (`X-Emby-Token`
y `?api_key=`) y responde 401 a todo con ellos —
**indistinguible de una llave mala**, aunque la llave
esté registrada y sea exacta. La forma que acepta es
la cabecera `Authorization` con el esquema MediaBrowser
completo (`Client`, `Device`, `DeviceId`, `Version`,
`Token`). Cazado en el campo el 2026-12-05: dos llaves
buenas «fallaron» antes de dar con el esquema.

## Límites y leyes que la gobiernan
El parte es el conteo del último inventario procesado,
con su fecha a la vista: entre inventario e inventario
el catálogo puede moverse y el parte no lo sigue — no
es una lectura en vivo, es el estado fijado. La llave
de la API vive fuera del repositorio y del chat, en el
archivo de la Legion con permisos de dueño, como la de
Immich.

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
Con motor presente, parte y línea de Jellyfin
suben como ficha-dato; el motor los dice con
números exactos o cae la ficha medida.

Actualización 2026-12-15: el núcleo conoce el brazo por la interfaz BrazoCasa (internal/core/brazo.go), nacida del censo de llamadas reales; el brazo real la cumple sin cambiar conducta y los tests inyectan un brazo de mentira.

Actualización 2026-12-15 (rebanada 1 helpers): nombre, lista blanca, listado y lectura de los partes viven en internal/tools/remote/partes.go (helper genérico); multimedia.go queda como envoltorios, conducta igual.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15 (medias, identidad): la nota dictada se atribuye a quien la dicta —Esequiel o Muse— y sin identidad demostrada no se guarda; la señal RAA juzga el asiento anterior de Esequiel en su canal, no el anterior global.

> 2026-12-15 (medias, cero inventado): el hueco se dice, no se rellena — apt fallido no es cero, el ingreso no lanza a ciegas ni calla al presentar, el túnel caído no se afirma, snapshot con fecha ilegible o futura no se da por fresco y parte ilegible no cae al cerebro.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15: Rebanada 1 de la repasada (puerta e identidad, 2026-12-15): código tocado por esa rebanada; huella recalculada.

> 2026-12-15 (rebanada 2 medias repasada): multimedia en orden: el parte vigente es el más nuevo; marca solo si fijó y aprendió.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): el extractor de personalidad reconoce las secciones numeradas del perfil real y el alimentador del contador rechaza filas futuras igual que el parte; memoria y observación entran al sistema marcadas como dato.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el id de biblioteca viaja escapado en la consulta a Jellyfin, la base se une sin concatenar, la llave se valida para cabecera y el inventario sale en directorio privado (750) con archivo 640.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 8, techos): la lectura de Jellyfin pasa por techo de 16 MiB; una respuesta desbocada es error declarado, no memoria sin cota.

> 2026-12-15 (bajas familia 3, reloj/zona/contratos/parseo): los sellos llevan desplazamiento de zona, «hoy» del correo se parsea y se convierte a la zona local, el atraso de la instantánea no se redondea, los recortes son por runas sin partir UTF-8, los contratos llevan versión y validan fecha real, rango y cotas, la basura JSON tras el cierre rechaza, el campo nuevo del recolector ya no rompe la lectura del parte, el nombre de parte exige calendario real y el contador solo acepta campos exactos y kWh decimal llano.

> 2026-12-15 (campo, despliegue del recolector): el parte del recolector nace 640 con el grupo del directorio de salida (igor en la Legion), no con grupo root — el recolector corre como root y el 640 de familia 1 dejaba al brazo igor@omv fuera, con /salud todo desconocido. Y la sonda etiqueta las unidades UNIDAD|docker|/UNIDAD|smbd|: un recolector viejo que manda «active» pelado deja docker y samba desconocidos en el Igor nuevo.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
