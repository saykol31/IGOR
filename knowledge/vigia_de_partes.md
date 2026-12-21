# El vigía de partes

## Qué hace
Es el vigía de partes, la primera rebanada de la capa
reverberante (fallo del 2026-12-10): Igor se da cuenta
de que su parte está viejo sin que Esequiel pregunte.
Detecta la vejez, **propone** el ingreso y espera el
fallo; nunca ingresa solo — el ingreso es orden con
aprobación, la mano del dueño.

## Qué la dispara
Su propio reloj: una ronda al arrancar y después cada
hora, que los partes envejecen en días, no en minutos.

## Qué lee y qué toca
Lee la fecha de actualización de cada clave en la tabla
de estados y la cruza con el umbral de frescura de cada
parte: consumo 2 días; fotos, multimedia y censo 7 días.
Solo las claves de esa tabla son partes vigilados; las
demás claves de estados (la memoria de los vigías) no
se juzgan. Su memoria entre rondas vive en la misma
tabla, clave «vigia-partes»: la propuesta viva de cada
parte, con la fecha del parte propuesto y el último
aviso.

## Qué devuelve
Silencio, salvo un caso: la **alerta** «Parte viejo»,
con la edad del parte, su umbral y la ruta de ingreso
que lo refrescaría. La propuesta también queda como
nota de Igor: lo que propone y Esequiel falla es
material de ficha.

## Cuándo calla y cuándo avisa
1. **Parte fresco** → silencio; si había propuesta,
   muere con el ingreso que lo refrescó.
2. **Parte viejo por primera vez** → la propuesta nace
   y avisa una vez.
3. **Sigue viejo** → recordatorio como máximo cada
   tres días. Una propuesta viva por parte: la
   reverberación no puede convertirse en ruido.
4. **Parte ausente** (nunca fijado) → no se juzga; eso
   es otro asunto.

## Límites y leyes que la gobiernan
Propone, no ejecuta: sin el fallo de Esequiel no hay
ingreso, aunque el parte tenga un año. Los umbrales son
suyos: corregirlos es cambiar un número en la tabla y
recompilar. El vigía no sabe si existe una instantánea
nueva esperando ingreso; solo sabe la edad del parte
vigente — proponer el ingreso de un parte sin
instantánea nueva es posible, y el ingreso procesará
lo que haya.

## Nota del parte del correo (2026-12-10)
El correo tiene ahora su parte vigente, su ruta
medular y su ingreso, espejo del de fotos. La
conducta de esta página no cambia; el órgano
nuevo tiene su propia página (parte_de_correo.md).

## Nota del vigía del correo (2026-12-10)
internal/core/lifecycle.go levanta ahora también
el vigía del correo, piso 2 del circuito del
correo. La conducta de esta página no cambia; el
órgano nuevo tiene su propia página
(vigia_de_correo.md).

## Nota del parte de actualizaciones (2026-12-11)
Las actualizaciones pendientes tienen ahora su
parte vigente, contado con los índices frescos:
apt update solo para contar, nunca upgrade. La
conducta de esta página no cambia; la pieza nueva
tiene su propia página
(parte_de_actualizaciones.md).

Nota 2026-12-15: el estado del vigía se carga y guarda
con el helper genérico de `vigia_estado.go`; clave, JSON
y conducta ante estado ausente o ilegible, iguales.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

Nota 2026-12-15 (rebanada 3 medias): avisar antes de guardar estado; aviso caído no marca propuesta/alertado y la ronda reintenta. Censos con dedup C-01, marca tras avisar.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): el directorio de datos de Igor nace privado (750) y el preexistente flojo se aprieta al arrancar.

> 2026-12-15 (resumen de correo y parte 8:30): «resumen del correo» e importantes van a la mano medular en vivo —cuenta exacta, fecha America/Chicago, importante sin leer aunque sea de ayer, phishing marcado— y si la mano falla se declara, sin caer al motor ni dar números de memoria. Cada mañana 8:30 America/Chicago el parte sale una vez por el difusor/outbox, con estado anti-duplicado y línea base el día de la instalación.
