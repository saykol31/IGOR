# archivos.buscar

## Qué hace
Busca archivos por nombre bajo una raíz (argumentos: raiz,
patron): dónde vive cada cosa dentro de las raíces de la casa.

## Qué la dispara
Un plan que la nombre, o un objetivo abierto que el planificador
resuelva con ella — «¿dónde está…?» es su pregunta natural.

## Qué lee y qué toca
Recorre la raíz buscando el patrón, solo dentro de las raíces
permitidas (la jaula). No toca nada. Permiso: lectura.

## Qué devuelve
Las rutas que coinciden con el patrón.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.

## Límites y leyes que la gobiernan
Fuera de las raíces permitidas no busca: la jaula manda. Bajo
la ley de etapa, Igor observa y aprende; no actúa sobre los
archivos por ella.

Desde la rebanada U el paseo va por el asa: la raíz se
abre como `os.Root` y el sistema resuelve cada paso sin
salir de ella — la jaula se decide sobre lo abierto, no
sobre una ruta comprobada antes de abrir, y la ventana
TOCTOU en la que un enlace podía cambiar entre el
chequeo y la apertura ya no existe.
