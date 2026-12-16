# Vigilias de revisión

## Qué hace

Es el reloj de las revisiones periódicas de la casa: cada
vigilia (la revisión corta, cada cinco días, y la larga,
cada treinta) encola su trabajo cuando su periodo vence.
No ejecuta nada: encarga el plan cerrado de la revisión a
la cola, y la cola trabaja. Su entrega es durable: cada
corrida vencida se anota primero como deuda en el estado,
se encola después, y solo entonces avanza el calendario.

## Qué la dispara

El tic de cada minuto del planificador de vigilias,
contra el calendario persistido: si la hora guardada de
una vigilia ya pasó, la vigilia se dispara. Al arrancar,
el calendario se levanta del estado y las deudas sin
confirmar se reconcilian: su vigilia corre al primer tic.

## Qué lee y qué toca

Lee y escribe su estado en `vigilias.json` (las próximas
corridas y las deudas vivas), con escritura atómica —
temporal y renombre — para que un corte a mitad de
escritura no corrompa el estado anterior. Toca la cola de
trabajos al encolar el plan de cada vigilia, y la consulta
para reconocer una deuda cuya tarea ya nació. Un
calendario del formato anterior se levanta como próximas,
sin deudas.

## Qué devuelve

Un trabajo encolado por vigilia vencida, con la petición
del sistema. Nada más: el informe de la revisión lo rinde
el trabajo, no el reloj.

## Cuándo calla y cuándo avisa

Calla cuando todo va en hora. Avisa por la bitácora
cuando no puede anotar una deuda (entonces no encola: sin
deuda durable no hay entrega, y la vigilia sigue vencida
hasta el próximo tic), cuando el encolado falla (la deuda
queda viva y la entrega se reintenta), y cuando el plan de
una vigilia no está en el catálogo cerrado (esa deuda se
da por resuelta con el aviso como rastro: insistir no lo
mete en el catálogo).

## Límites y leyes

- La deuda se anota antes del acto y se borra solo con la
  entrega confirmada, en la misma escritura que avanza el
  calendario: un corte entre la anotación y el encolado no
  pierde la corrida, y sin deuda durable no hay encolado
  que luego se duplique al reiniciar.
- Una deuda heredada se cruza contra la cola antes de
  encolar: si la tarea de esa vigilia ya nació después de
  la hora debida — el corte fue entre el encolado y su
  confirmación — la deuda se da por entregada y no nace
  una copia.
- Sin ruta de estado, el calendario vive solo en la
  memoria del proceso: la primera vez de la casa cada
  vigilia espera su periodo completo.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

Nota 2026-12-15 (altas 20–21): la deuda de vigilia se reconoce buscando desde su hora sin techo de tareas viejas, y una deuda que no se pudo persistir no encola al segundo tic.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

Medias repasada 2026-12-15: estado de vigilias corrupto se aparta intacto (.corrupto), se avisa por bitácora y el calendario nace vacío declarado; fechas ilegibles se avisan.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el estado del scheduler se escribe 640, no legible por todos.

> 2026-12-15 (bajas familia 5, API/silencios): la huérfana solo se anuncia esperando autorización si llegó a en_espera; si el cambio de estado falla, Reclamar devuelve error nombrando la tarea.

> 2026-12-15 (bajas familia 8, concurrencia menor): AvisarPregunta lee el avisador bajo la misma llave con la que se fija.

> 2026-12-15 (rebanada 10 de bajas, familia 9): vigilia sin nombre, con periodo ≤0 o nombre duplicado no corre y se avisa; el estado corrupto apartado nunca pisa el apartado anterior; la próxima imposiblemente futura se acota a un periodo con aviso; la corrida de vigilia se reconoce por marca grabada, no por el texto del objetivo.
