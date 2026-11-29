# Igor — el mayordomo de la casa

**I.G.O.R. — Inteligencia Generativa de Organización Redistributiva.** Igor no
es el modelo: es el sistema que organiza la inteligencia del modelo y la
convierte en trabajo coordinado.

Igor vigila el servidor de la casa (discos, servicios, Jellyfin) y responde a
Esequiel por el teléfono a través del túnel WireGuard. Se construye en la MSI
y se sirve en la Legion, con su identidad en su propio disco (`/Igor`).

## Las leyes de la casa

- **Modo aprendido, ley en la puerta.** El comportamiento se enseña con ejemplos
  (`training/`); las prohibiciones duras no se aprenden: la puerta de herramientas
  (`internal/security`, `internal/tools/permissions.go`) se niega a ejecutar lo
  destructivo sin autorización registrada.
- **Las manos en paralelo, el cerebro en serie.** Los trabajos y las vigilias
  corren en goroutines (`internal/jobs`, `internal/monitor`); la inferencia del
  modelo es un solo cauce (`internal/brain`).
- **Una sola escritora.** La memoria SQLite la escribe una única goroutine
  (`internal/memory`); las demás piden por canal.
- **La identidad vive en el disco.** Modelo base reemplazable; el adaptador, la
  memoria y el libro de la casa (`knowledge/`) son de Igor y viajan con su disco.
- **Nada hardcodeado: las máquinas son configuración, no código.** Rutas,
  discos, direcciones y roles viven en la configuración y se descubren
  (el disco por su UUID, el servicio por su nombre), nunca escritos en el
  código. El día que la Legion se retire y entre su sucesora, Igor la
  reconoce cambiando la configuración: su identidad y su código no se tocan.
  Lección de los repos de Esequiel: lo hardcodeado se paga dos veces.
- **La red por identidad, no por dirección.** Igor reconoce cada nodo por
  lo que prueba, no por dónde aparece: su nombre en la tailnet y la huella
  de su llave SSH. La IP es un dato de última vez vista, nunca la identidad.
  Si mañana cambia el router y cambian todas las direcciones, Igor sabe
  igualmente quién es quién y a qué nodo pertenece cada máquina. El registro
  de nodos vive en `HOUSE.md`: identidad y huella, no direcciones.
- **La ventana es una arena.** El contexto del cerebro (4.096 tokens) se
  reparte como sus arenas de K++: cada inquilino con dueño y techo —
  identidad, tarea, memoria recuperada, observación, conversación — y la
  reserva de respuesta apartada primero e intocable. Lo que no cabe en su
  región se resume; nunca desborda a la del vecino. El presupuesto vive en
  `config.json`; el ensamblador del prompt (`internal/brain/prompt.go`) es
  su administrador. El archivo (`.md` + SQLite + FTS5) es el disco; la
  ventana es la RAM; este sistema es el paginador entre los dos.
- **Crecimiento por necesidades.** Nada entra sin una necesidad nacida: las capas
  de audio e imagen no tienen carpeta porque todavía no han nacido.

## Estructura

- `cmd/igor/` — la entrada única de Igor (MSI). `cmd/recolector/` — las manos sin IA que viven en la Legion y dejan instantáneas con fecha.
- `internal/core/` — el ciclo del agente, el coordinador y la conmutación entre cerebros (`lease.go`: arrendamiento, época y cercado).
- `internal/brain/` — Qwen sobre llama.cpp: prompt, inferencia, adaptador.
- `internal/memory/` — SQLite + FTS5: conversaciones, hechos, tareas, operaciones.
- `internal/planner/` — de la intención al plan de pasos verificados.
- `internal/tools/` — el registro de herramientas y sus permisos; `tools/remote/` es el brazo: instantáneas de la Legion y ejecución por SSH solo con aprobación registrada.
- `internal/api/` — la puerta: rutas, autenticación, websocket.
- `internal/security/` — la política y las autorizaciones.
- `internal/monitor/`, `internal/scheduler/` — vigilias y alertas (el flujo 2:
  cuando Igor llama, ver `flujo_igor.md`).
- `memory/` — las plantillas de la memoria Markdown (IDENTITY, HOUSE, MEMORY, EXPERIENCES, TASKS, DECISIONS, DAILY) que se instalan en `/Igor/memory/`.
- `deploy/` — la unidad de systemd y la instalación en la Legion.
- `scripts/` — arranque en desarrollo y respaldo de la identidad.

## Construir

En la MSI: `go build -o bin/igor ./cmd/igor` — un solo binario, sin instalador.

## Espejos de estudio y créditos

Igor se construye en casa. En el camino se estudian obras ajenas por sus
ideas y su forma de resolver, nunca copiando su código:

- **Harness** (sausheong/harness, licencia MIT) — espejo de estudio del
  sustrato de un agente en Go: bucle, compactación de contexto,
  presupuestos de tokens, sesiones con arrendamiento de escritor. Las
  ideas que de aquí se adopten se implementan a la manera de esta casa;
  se le acredita por cortesía y por justicia, aunque las ideas no lo
  exijan.
- **OpenClaw** (Peter Steinberger) — el patrón de los brazos: servicio
  local, observaciones en texto, control por terminal. Espejo y
  referencia; no es cimiento de Igor.

## Licencia

GPLv3, la misma de KPP: software libre con copyleft — Igor y toda obra
derivada que se distribuya quedan abiertos para siempre, con el código
y las mismas libertades. Nunca cerrada.
- **OpenHarness** (OpenHarness-research, Apache 2.0) — referencia de
  patrones de continuidad: reanudar sin repetir a ciegas un paso que
  pudo haber actuado, llaves de idempotencia, presupuestos por agente.
  Descartado como plataforma (fallo 2026-11-27): lo que Igor necesite
  de esa familia se implementa en casa, sin su código ni su forma.
