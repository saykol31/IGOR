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
