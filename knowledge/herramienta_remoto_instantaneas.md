# remoto.instantaneas

## Qué hace
Lista las instantáneas que el recolector ha dejado en la Legion,
incluidas las atrasadas: el parte de sentidos de la casa lejana,
esperando ser procesado.

## Qué la dispara
La revisión de la casa la trae siempre; también el ciclo de
procesamiento de instantáneas, para saber qué falta.

## Qué lee y qué toca
Lista por el brazo (SSH) la carpeta de instantáneas en la
Legion. No toca nada. Permiso: lectura.

## Qué devuelve
Los nombres de las instantáneas presentes.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan o del ciclo
que la llamó. Lo ya procesado no se reprocesa (C-01).

## Límites y leyes que la gobiernan
Listar no es procesar: el juicio de cada instantánea (umbrales,
alertas, interpretación) vive en su página del libro. Bajo la
ley de etapa, Igor observa y aprende.

## Nota de la mano del correo (2026-12-10)
internal/tools/remote/remote.go registra ahora también
la herramienta remoto.correo, que cuenta los buzones de
poste en la Legion. La conducta de esta página no
cambia; la mano nueva tiene su propia página
(herramienta_remoto_correo.md).
