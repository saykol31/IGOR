# Las notas de Igor

## Qué hace

Igor se escribe notas a sí mismo en su cuaderno de notas: textos cortos que el sistema guarda en el índice de texto completo con clase propia, «nota», para encontrarlos después por sus palabras. La nota es materia pensada — no la materia prima de mensajes e informes —: cada una lleva dentro su fecha y su fuente, y dice una sola cosa que vale la pena recordar.

## Qué la dispara

Dos puertas, y ninguna es el modelo. La primera es el dictado: un texto que abre con «anota:», «anota esto:» o «anota que» es una nota, no una orden — la ruta es cerrada y va antes que las demás, así que «anota: revisa la casa» anota esa frase y no revisa nada. La segunda es el sistema tras un ciclo: cuando el vigía de red confirma a alguien nuevo y lanza su alerta, deja también la nota del hecho, para que la alerta pase y el hecho quede.

## Qué lee y qué toca

Escribe en el índice (search_index) con clase «nota» y una referencia única por nota; no toca hechos, mensajes ni documentos. La escritura la hace el coordinador con AnotarNota: compone el texto con su sello — día, fecha y hora de la casa — y la fuente entre paréntesis: «de Esequiel» si fue dictada, «del vigía de red» si nació de su alerta.

## Qué devuelve

Al dictado, la confirmación trae la nota entera tal como quedó escrita: «Anotado. Nota del viernes, 4 de diciembre de 2026 — 19:46 (de Esequiel): …». Después, la nota vive en el índice: la búsqueda la encuentra por sus palabras, y la memoria recuperada que entra en la ventana la trae con su clase — «(nota)» — junto a hechos y documentos.

## Cuándo calla y cuándo avisa

La nota no avisa: no es una alerta ni un acuse, es memoria. Escribirla no interrumpe a nadie. Un dictado sin cuerpo no guarda nada y lo dice: «Sin texto no hay nota».

## Límites y leyes

La nota nace de una observación o de la palabra de Esequiel, nunca de una invención del modelo: el modelo no tiene manos, y esta es una mano más, con su puerta — el modelo puede expresar una nota que el sistema escribió, no escribirla él. La clase «nota» está separada de «mensaje» a propósito: ninguna nota vuelve a la ventana como precedente disfrazado, la cámara de eco que se cerró con la hora. Una nota no se renueva como un documento: cada una es suya, con su sello; si una nota resulta mala, se extirpa por su frase con la cirugía del reloj, como cualquier invención que echa raíz.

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
