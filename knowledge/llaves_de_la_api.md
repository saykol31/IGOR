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
