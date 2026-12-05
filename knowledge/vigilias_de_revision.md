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
