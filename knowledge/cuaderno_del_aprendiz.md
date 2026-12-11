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
