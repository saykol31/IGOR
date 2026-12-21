# El cuaderno del aprendiz — la memoria Markdown

## Qué hace
Declara el papel de cada archivo de memory/ tras el fallo de
sincronización del 2026-12-04: qué entra en Igor al arrancar,
por qué canal, y qué no entra nunca.

## Qué la dispara
El arranque de Igor, que sincroniza la memoria antes de
atender a nadie.

## Qué lee y qué toca
- **MEMORY.md, HOUSE.md y DECISIONS.md** entran como **hechos**
  (sus líneas con «- »), cada hecho con su procedencia: el
  nombre del archivo del que vino. Lo que Esequiel escribe a
  mano, Igor lo sabe.
- **EXPERIENCES.md** entra como **documento contextual**:
  indexado entero, recuperable cuando una conversación lo
  pida; nunca deshecho en hechos sueltos.
- **TASKS.md no entra por ningún canal.** Es histórico
  humano-solo: las tareas las escribe y las ejecuta Esequiel.
- **DAILY/** es el diario que el propio Igor escribe al
  aprender: la materia prima de la que se destila MEMORY.md.

## Qué devuelve
Al arrancar, el registro dice cuántas líneas leyó de cada
archivo de hechos y que EXPERIENCES.md quedó indexado como
documento contextual.

## Cuándo calla y cuándo avisa
Un archivo ausente no es un error: se sigue sin él. Un archivo
que no se puede leer deja un aviso en la bitácora.

## Límites y leyes que la gobiernan
Las tareas son de **ejecución humana** (fallo del 2026-12-04):
Igor mira lo que Esequiel hace — también lo que TASKS.md
cuenta — y lo guarda como aprendizaje, hasta el día en que
pueda hacerlo por sí solo. La autoridad de las tareas vivas
de Igor es la base **SQLite**, nunca un archivo Markdown:
ningún .md le da órdenes a Igor.

## Nota de la rebanada 4 del primitivo (2026-12-09)
internal/core/lifecycle.go, donde nace esta capacidad,
construye ahora también el servicio del cerebro primitivo
desde el entorno (IGOR_PRIMITIVO_PESOS), lo levanta al
arrancar y lo detiene en el apagado ordenado. La conducta
de esta página no cambia; el órgano nuevo tiene su propia
página (cerebro_primitivo.md).

## Nota del vigía de partes (2026-12-10)
internal/core/lifecycle.go levanta ahora también el
vigía de partes (capa reverberante). La conducta de
esta página no cambia; el órgano nuevo tiene su propia
página (vigia_de_partes.md).

## Nota del vigía del correo (2026-12-10)
internal/core/lifecycle.go levanta ahora también
el vigía del correo, piso 2 del circuito del
correo. La conducta de esta página no cambia; el
órgano nuevo tiene su propia página
(vigia_de_correo.md).


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el directorio de datos nace privado (750) y el diario DAILY también: cada hecho es una sola viñeta saneada (un salto no inyecta viñetas que al reimportar serían hechos forjados) y su archivo queda 640.

> 2026-12-15 (bajas familia 8, concurrencia menor): FijarDiario y la anotación en el diario van bajo la misma llave; AgregarDurable serializa escritores (cerrojo en el proceso y flock entre procesos), escribe separador+línea+salto de una vez y sincroniza el directorio antes de aplicar la línea, así un fsync fallido no deja efecto que el reintento duplique.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
