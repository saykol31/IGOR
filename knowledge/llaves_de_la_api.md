# Llaves de la API

## Qué son
Las credenciales con nombre de la puerta de Igor (W).
Además de las dos llaves de configuración — la de
Esequiel y la de Muse, que nacen con la casa — Igor
admite llaves acuñadas, una por dispositivo o cliente:
«telefono», «puente», «surface»… Cada una dice a quién
representa y vive en la tabla `llaves_api` de la memoria,
donde solo consta su huella SHA-256: la llave en claro
existe una sola vez, en la respuesta que la crea.

## Cómo se administran
Solo Esequiel, con su llave de siempre:

- `POST /llaves` con `{"nombre": "…", "quien": "esequiel"}`
  acuña una llave y la devuelve una vez.
- `GET /llaves` lista nombres, quiénes y estado; las
  huellas no salen.
- `POST /llaves/revocar` con `{"nombre": "…"}` apaga
  esa llave y solo esa.

## La revocación individual
Revocar es apagar un nombre: desde ese momento la
puerta trata esa llave como a una desconocida, y las
demás — las de configuración y las acuñadas — no se
enteran. Un teléfono perdido deja de ser un cambio de
cerradura de toda la casa: se revoca «telefono» y el
resto sigue entrando.

## Límites y leyes que la gobiernan
La puerta comprueba primero las llaves de
configuración y después las acuñadas por su huella; una
llave revocada no autentica nunca. Acuñar exige la
identidad de Esequiel demostrada: ni Muse ni una llave
acuñada pueden crear llaves. Los quiénes acuñables son
los de la casa: Esequiel y Muse.

> 2026-12-15: Llaves iguales de Esequiel y Muse no autentican como nadie; `config.local.json` roto se dice y detiene la carga.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): una llave con nombre viva autentica aunque no haya llaves de config; el 503 solo declara ambigüedad o ausencia total de llaves vivas.

> 2026-12-15 (bajas familia 5, API/silencios): Bearer sin distinción de mayúsculas, una llave errónea no tapa a la buena y dos identidades a la vez es ambiguo; nombre de llave de solo espacios es 400, sin Memoria 500, duplicado 409 y otro fallo de base 500; /estado declara trabajos_errores y herramientas nunca null, validación floja (estado inventado, limite, uid, resolver {}) ahora es 400.
