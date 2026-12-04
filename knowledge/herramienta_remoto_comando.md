# remoto.comando

## Qué hace
Ejecuta un comando en la Legion por SSH (argumento: comando).
Es la única mano con permiso destructivo de las 17 — la que sí
toca.

## Qué la dispara
Un plan que la nombre con su clave_accion: el comando exacto,
escrito en el plan antes de ejecutarse. Nada de comandos
improvisados por el modelo en el momento.

## Qué lee y qué toca
Entra por SSH a la Legion con la identidad verificada por huella
(R-3) y ejecuta el comando allí: puede tocar lo que el comando
toque en la Legion.

## Qué devuelve
La salida del comando y su resultado, que el plan verifica con
su herramienta de lectura declarada (verificar_con y
verificar_espera): sin efecto comprobado, el plan se detiene.

## Cuándo calla y cuándo avisa
No actúa por su cuenta jamás: cada uso pasa por la Puerta.

## Límites y leyes que la gobiernan
Nivel destructivo: **solo con aprobación expresa de Esequiel
para ese comando**. Bajo la ley de etapa («se mira y no se
toca»), esta mano es la excepción aprobada caso a caso, no la
regla: la ejecución es humana, e Igor mira lo que Esequiel hace
y lo guarda como aprendizaje hasta el día en que pueda hacerlo
por sí solo.
