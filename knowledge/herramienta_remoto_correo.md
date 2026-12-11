# La mano del correo (remoto.correo)

## Qué hace
Cuenta los correos de cada buzón de la casa en poste,
en la Legion: total en la bandeja, los que llegaron hoy
y los sin leer. Nació del fallo del 2026-12-10: Igor no
supo decir cuántos correos hay porque ninguna mano
contaba, y el motor rellenó el hueco inventando que el
servidor de correo no existía.

## Qué la dispara
La pregunta por el correo: el planificador la llama
cuando Esequiel pregunta cuántos correos hay. Es
herramienta de lectura.

## Qué lee y qué toca
Corre su sonda por el brazo SSH en la Legion y cuenta
los archivos de cada Maildir de penabarro.com: cur más
new para el total, los de hoy por fecha, y sin leer es
lo de new más lo de cur sin la marca S de visto. Solo
lectura: contar no toca ningún correo.

## Qué devuelve
Una frase por buzón con su cuenta y el total de la
casa. Si el brazo no responde o la sonda no devuelve
ningún buzón, error con nombre: el hueco se dice, no
se rellena.

## Límites y leyes que la gobiernan
Cuenta la bandeja de entrada, no las carpetas (Junk,
Sent y demás quedan fuera). «Hoy» es el día de la
Legion. Los números salen de la mano, nunca del
modelo: la descripción de la herramienta se lo dice al
motor en su registro.
