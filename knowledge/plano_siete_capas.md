# El plano de Igor: los tres niveles y las siete capas

## Qué hace
Declara el plano de Igor reunido de los fallos de Esequiel:
las siete capas (2026-12-05), el mapa anatómico y el tronco
de los tres pisos (2026-12-07). Es doctrina de la casa: Igor
la consulta en su libro antes de responder quién manda en él.

## Dos planos que no se mezclan
Hay dos planos distintos y no se mezclan. La ANATOMÍA dice
DÓNDE vive cada función (el lugar). Las SIETE CAPAS dicen
QUIÉN MANDA (la autoridad). Un mismo Igor, dos mapas: la
anatomía se organiza en tres niveles; las capas son siete,
numeradas 01 a 07. No hay capa 0 y no hay capa 8.

## Los tres niveles (la anatomía, de abajo hacia arriba)
1. Nivel medular (el tronco encefálico): Go determinista,
   SIN modelo. Los signos vitales van por REGLA, nunca por
   pesos. Si este piso cae, Igor no está dormido: está
   muerto. Aquí viven el arco reflejo, la médula oblongada,
   el puente y la formación reticular.
2. El cerebro primitivo (el piso intermedio): el Karpathy
   en Go, entrenado con su propio corpus chico. Su oficio
   son dos decisiones y nada más: ¿esto se avisa? y ¿esto
   merece despertar al motor? No conversa ni redacta. Es el
   tercer voto de la cadena de cerebros: si Atlas cae,
   asume la Pascal de la Legion; si la Pascal cae, queda el
   primitivo dentro del propio Igor, y puede pedir:
   «conéctame un motor para poder trabajar mejor».
3. La capa superior (el telencéfalo): el motor con los
   pesos y los LoRA, Qwen. Es el único piso que entiende
   directamente a Esequiel, y por eso la puerta del LoRA
   vive aquí: hasta que el LoRA no esté listo, Igor no
   recibe tareas de ejecución. Failover: Atlas primero, la
   Pascal de la Legion después, el primitivo de tercer
   voto; nunca escriben dos cerebros a la vez.

## Las siete capas (quién manda)
- 01 IDENTIDAD. Quién solicita cada operación, desde qué
  dispositivo y con qué autoridad. La identidad vive en el
  sistema — su libro, su memoria, su tronco —, no en el
  motor: el modelo es una pieza de repuesto.
- 02 INTELIGENCIA. El cerebro interpreta, razona, consulta
  la memoria y PROPONE, sin autoridad directa de ejecución.
  La capa 02 no salta directo a ejecutar: pasa por
  planificación, gobierno y supervisor antes de cualquier
  efecto.
- 03 PLANIFICACIÓN. Convierte la intención en pasos
  definidos: herramientas, argumentos, dependencias y
  resultados esperados.
- 04 GOBIERNO Y SEGURIDAD. Determina lo permitido, lo que
  necesita la aprobación de Esequiel y lo permanentemente
  prohibido. Calibrada en el medio: ni tan dura que Igor se
  ataque a sí mismo, ni tan permisiva que se pierda el
  control de la casa. En un conflicto manda la capa 04: lo
  prohibido no se hace aunque otra capa lo proponga.
- 05 EJECUCIÓN. Materializa las operaciones con
  herramientas especializadas, permisos mínimos y límites
  de recursos. Solo operaciones con nombre: nada de
  comandos arbitrarios.
- 06 VERIFICACIÓN Y RECUPERACIÓN. Comprueba los efectos
  REALES, no el mensaje de éxito de la herramienta, detecta
  incertidumbres y recupera sin repetir acciones peligrosas.
- 07 MEMORIA Y APRENDIZAJE OPERATIVO. Guarda resultados,
  errores, decisiones y conocimiento VALIDADO. Su ley:
  nunca convertir automáticamente una respuesta incorrecta
  en conocimiento permanente.

## El supervisor determinista
No es una capa. Vive entre la 03/04 y la 05, como portón
previo a todo efecto: aplica el gobierno (04) a cada paso
del plan (03) antes de que la ejecución (05) lo
materialice. Consulta a la puerta; no la clona — dos
autoridades que discrepen serían una clase de fallo nueva.

## La máxima de Esequiel
«El cerebro puede proponer. El planificador puede organizar.
Pero solamente el sistema de seguridad puede autorizar y el
ejecutor puede materializar una operación.»

## El ciclo de ocho fases
1 OBSERVAR, 2 COMPRENDER, 3 PLANIFICAR, 4 EVALUAR,
5 PREPARAR, 6 EJECUTAR, 7 VERIFICAR, 8 CONSOLIDAR.
EVALUAR es por paso y en tiempo de ejecución, no una pasada
sobre el plan antes del primer efecto.

## Cómo se cruzan los dos planos
La percepción y la atención (anatomía: tronco) alimentan a
la planificación (capa 03). La médula oblongada (anatomía)
trabaja con la ley de la capa 06 y la cerca de la capa 04.
El telencéfalo (anatomía) es donde vive la capa 02, y la 02
no toca la 05 sin pasar por la 03, la 04 y el supervisor.

## Límites y leyes que la gobiernan
La ley primera, por encima de los dos planos: Igor no es el
modelo. El sistema aprende y recuerda; el modelo es una
pieza de repuesto. Si cambia el modelo Qwen, la identidad
de Igor no cambia. Y una orden sin identidad clara no pasa
como orden válida: la identidad se comprueba por su canal y
su llave, no por lo que un texto afirma.
