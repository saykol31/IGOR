# Ejecución de planes: la puerta, el camino y la verificación

## Qué hace

Corre los planes de Igor paso a paso y decide, en cada paso, si la
herramienta puede moverse y si su efecto quedó comprobado. Tres
piezas con un solo oficio: la **puerta** autoriza, el **registro**
valida y despacha, y el **ejecutor** corre el plan anotando cada
paso en el diario de su tarea.

El ciclo abierto — el informe que vuelve al planificador y
pide otra vuelta — se rige por la misma mano dura: solo
continúa desde una vuelta completa y verificada, y lleva su
propio libro mayor.

Antes del primer paso corre el **supervisor** (O): la fase
EVALUAR del ciclo de operación verificada, como pasada
completa sobre el plan. De cada paso comprueba la
herramienta, la clave real, los argumentos contra su
esquema, la puerta en seco (Consultar: la misma ley, sin
gastar la aprobación) y — si el paso escribe o destruye —
su verificación completa y exigible, y que el plan no
repita el mismo efecto dos veces. Un plan denegado en su
tercer paso ya no ejecuta los dos primeros. Los pasos que
el diario trae juzgados no se reevalúan: el hecho no se
repite ni se vuelve a autorizar.

**La pregunta ante la duda** (Z): cuando una tarea
queda no verificable con efectos en juego, Igor no
decide solo ni repite a ciegas — pregunta. La duda
llega a Esequiel como evento «pregunta» con el motivo
entero, y su fallo entra por un acto expreso
(`POST /trabajos/{id}/resolver`, solo él): si confirma,
el paso en duda queda **saldado** en el diario — hecho
a efectos de no repetirse, y marcado para siempre
como cerrado por una persona, no por una comprobación
— y la tarea continúa por donde iba; si la duda era el
objetivo entero, su palabra lo cierra como verificado;
si no confirma, la tarea se queda aparcada con su
negativa anotada. Es la última rebanada del pulido:
con manos en juego, lo indemostrable lo falla el dueño.

**El diario encadenado** (X): cada asiento de la tabla
de operaciones nace con la huella SHA-256 del asiento
anterior y la suya propia calculada sobre su contenido
entero — la escritora única de la memoria hace que la
cadena no tenga carreras. Editar un asiento, o cambiar
un eslabón, rompe la cadena en la fila exacta, y
`GET /auditoria` lo dice: cuántos asientos la forman y
si está intacta. Las filas anteriores a X quedan fuera
de la cadena: su contenido no se puede encadenar con
verdad a toro pasado.

**Sin comandos arbitrarios** (S): `remoto.comando` se
retiró del registro — la herramienta que ejecutaba
cualquier texto por SSH ya no existe, y su página salió
del libro con ella. Quedan las operaciones con nombre
del brazo, cada una con su comando fijo escrito en el
código. El caso especial que derivaba la clave del texto
libre (S-02) se retiró en la misma rebanada: en una
operación con nombre, la clave declarada es la acción.

**La lista prohibida** (R) quedó firmada por Esequiel el
2026-12-05 y vive en la política: nueve fragmentos de
acción que no pasan nunca, aunque haya aprobación —
borrar en recursivo sobre rutas absolutas, `mkfs`,
volcar sobre dispositivos, `shutdown`, `reboot` y
cambios recursivos de permisos o dueño sobre rutas
absolutas. La puerta los busca en la clave real de la
acción al autorizar y al consultar en seco. Lo que no
está en la lista no está prohibido.

**OBSERVAR** (Q) es la primera ley del plan con efectos:
ningún paso que escriba o destruya pasa la evaluación si
antes, en el mismo plan, no hay un paso de lectura que
mire el mundo que se va a tocar. El planificador lo
aprende en su prompt; el supervisor lo impone sin
excepción.

**PREPARAR** (P) completa el diario: antes del inicio de
un paso con efecto, el ejecutor corre su verificación
declarada y guarda en el diario el valor que rinde — el
**estado inicial** (`previo`), el mundo antes del paso.
Un paso cuyo estado inicial no se puede observar no se
ejecuta: sin preparación no hay efecto. Las bases vivas
reciben la columna por migración al abrir.

## Qué la dispara

Todo trabajo que la cola entrega al trabajador: los planes
cerrados de las rutas conocidas y los planes abiertos del
planificador, vengan de Esequiel, de Muse o de una vigilia.

## Qué lee y qué toca

Lee el plan (herramienta, argumentos, verificación declarada y
clave de acción) y el registro de aprobaciones. Toca el mundo
solo a través de las herramientas del registro, y deja en el
diario el inicio y el cierre de cada paso.

La puerta decide en este orden, y cierra por defecto
(**fail-closed**):

- Lista negra: una herramienta prohibida no pasa nunca, ni con
  aprobación.
- Lectura: libre.
- Escritura: la petición trae la aprobación de Esequiel, o hay
  una aprobación expresa vigente para esa herramienta y clave.
- Destructivo: exige la aprobación expresa para la acción
  exacta, y la consume al autorizar — una aprobación, una
  ejecución.
- Nivel desconocido: se rechaza siempre. Un nivel que la ley no
  conoce no cae en ningún «aprobado».

La clave que la puerta juzga es la de la operación con
nombre: su clave declarada (S-02). Cuando existía el
comando libre, la clave era el comando mismo; esa
derivación se retiró con la herramienta (S).

La ejecución y la verificación corren **por el registro**: la
validación de esquemas — argumentos obligatorios y sus tipos —
se impone en ese camino, que es el real. Ninguna herramienta se
llama en directo.

## Qué devuelve

Un informe por plan: los pasos con su resultado y su verificado,
o la detención con su clase — la puerta lo frenó (espera
autorización) o la verificación no demostró el efecto (no
verificable). Lo demás es fallo, dicho como fallo.

La verificación compara **valores, nunca subcadenas**: el valor
que la comprobación rinde — su estado declarado en los datos
(`estado`), o su texto completo — debe ser igual al valor
esperado del paso. «inactive» no es «active» aunque lo contenga
como letras: un servicio detenido no se declara arrancado.

## Cuándo calla y cuándo avisa

Un paso de lectura se prueba con su propio resultado y no pide
más. Un paso que escribe o destruye sin verificación declarada
no se da por hecho: el plan se detiene y el informe lo dice. Si
el diario no puede anotar el inicio o el cierre de un paso, el
plan se detiene ahí — un efecto sin registro no es recuperable.

## Límites y leyes

- La verificación vale lo que vale el valor que la herramienta
  comprobadora rinde: si una herramienta no declara su estado
  como dato ni su texto es el valor, el plan debe esperarlo como
  texto completo y exacto.
- La aprobación no se hereda entre vueltas: la petición que
  abrió el ciclo la traía para su plan; la vuelta que el ciclo
  encola nace sin ella, y si su plan necesita escribir, para
  en la puerta a esperar el fallo de Esequiel.
- Una tarea en espera no se reanuda sola: la reanuda
  Esequiel por la API (POST /trabajos/{id}/reanudar) cuando
  la aprobación ya existe. Reanudar no aprueba nada — la
  tarea vuelve a la cola y pasa otra vez por la puerta al
  ejecutarse (N).
- Un paso que un corte dejó iniciado no se repite a ciegas: se
  reconcilia por su verificación — si el efecto ya ocurrió se
  cierra, si no ocurrió se ejecuta, y si no se puede saber, el
  plan se detiene a fallo de Esequiel.
- La puerta no conoce atajos: ni la identidad sola abre lo
  destructivo, ni una aprobación sirve para dos ejecuciones.
- El ciclo abierto no continúa desde una vuelta frenada por
  la puerta, no verificable o fallida: esas paradas cierran
  el trabajo como lo que son, sin parir otra vuelta.
- Un plan sin pasos solo cierra el objetivo con su
  declaración expresa en «final»; el vacío sin declaración
  no es un plan, y ningún silencio cumple un objetivo.
- Si la replanificación falla, el trabajo cierra no
  verificable — el plan se verificó, el objetivo queda sin
  determinar —; si falla el encolado de la siguiente
  vuelta, cierra fallida. «Verificada» es solo para el
  cumplimiento declarado o la vuelta encolada de verdad.
- El mayor del ciclo anota los pasos ya ejecutados y las
  vueltas ya encoladas: ningún paso con efecto se repite
  dentro del ciclo, y una vuelta ya nacida no se duplica
  aunque un corte recupere la anterior. Leer dos veces es
  observar dos veces; el mayor solo frena efectos.
- El planificador recibe el catálogo entero: viaja en la
  región de memoria, como la referencia que es; el informe
  de la vuelta anterior, en la de observación; en la de
  tarea quedan el objetivo y las instrucciones.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15: aprobación con destinatario, consumo atómico también en escritura, registro no mutable desde fuera.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15: La aprobación ata herramienta, etiqueta y argumentos exactos; el supervisor cuenta aprobaciones antes del primer efecto; la lista prohibida mira variantes y argumentos.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

Nota 2026-12-15 (altas 19 y 25): la intención -1 del mayor se reconcilia contra la cola antes de encolar otra vuelta, y la reconciliación de un paso iniciado mira el previo: efecto preexistente o sin previo no se salda.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 4 medias repasada, brain/security): la expresa de escritura se consume también con doble vía; el registro purga caducadas y ningún ID repetido sobrescribe una aprobación viva; AgregarDurable sincroniza el directorio; el contrato rechaza «..» y «.» como nombres de archivo.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la búsqueda de memoria tiene techo de 100 hallazgos; los argumentos enteros de herramientas rechazan NaN, infinitos y fracciones.

Medias repasada 2026-12-15: el supervisor cuenta la lectura ya hecha como observación y el efecto ya hecho en duplicados; la aprobación expresa se consume al correr el paso, no al prepararlo; plan vacío con final no completa ni se planifica; resolver no cierra un plan con pasos sin correr; el trabajador anuncia el error si Marcar* no aterriza.

> 2026-12-15 (bajas, rebanada 1, candidatas a media): el escaneo de argumentos prohibidos recorre por forma con reflexión, no por tipo literal: tools.Argumentos del planificador, mapas y listas nombradas o anidadas y claves de mapa quedan mirados; etiqueta inocente no esconde el comando.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 5, API/silencios): si RegistrarOperacion falla, el plan no cierra completo ni finge cierre: se detiene nombrando el registro fallido; en caminos de fallo el motivo suma ese hueco sin pisar el original. La validación de herramientas rechaza tipo de esquema desconocido y texto requerido vacío, y solo el permiso de lectura conocido es libre.

> 2026-12-15 (bajas familia 8, concurrencia menor): AvisarPregunta lee el avisador bajo su llave y FijarCiclo/seguirCiclo comparten la suya para el planificador del ciclo.

> 2026-12-15 (rebanada 10 de bajas, familia 9): la huella de paso no colisiona con campos que llevan   (forma v2 con longitudes, la histórica se conserva para pasos normales) ni traga el error de marshal; saldar un paso no lo marca verificado; el diario lleva sello de cola aparte y su truncamiento se detecta al verificar.
