# archivos.duplicados

## Qué hace
Rinde el informe de archivos duplicados bajo una raíz
(argumento: raiz): qué se repite y dónde, para que Esequiel
falle con el informe delante.

## Qué la dispara
Un plan que la nombre, o un objetivo abierto que el planificador
resuelva con ella.

## Qué lee y qué toca
Lee y compara el contenido bajo la raíz, dentro de las raíces
permitidas (la jaula). No borra ni mueve nada. Permiso: lectura.

## Qué devuelve
El informe de duplicados: los grupos y sus rutas.

## Cuándo calla y cuándo avisa
No avisa por su cuenta: responde dentro del plan que la llamó.

## Límites y leyes que la gobiernan
Solo informa: **borrar es otra decisión** — y es de Esequiel.
Bajo la ley de etapa, Igor observa, informa y aprende; la mano
que borra es humana.

Desde la rebanada U el paseo va por el asa: la raíz se
abre como `os.Root` y el sistema resuelve cada paso sin
salir de ella — la jaula se decide sobre lo abierto, no
sobre una ruta comprobada antes de abrir, y la ventana
TOCTOU en la que un enlace podía cambiar entre el
chequeo y la apertura ya no existe.
