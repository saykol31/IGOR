# El parte del consumo: la cuarta cirugía del reloj

## Qué hace
La pregunta «¿cuánto se consumió ayer?» y su hermana
«¿cuánto se ha consumido?» ya tienen ruta: la MEDULAR
del consumo. La ruta conoce los dos verbos de la
casa — consumir y gastar («¿cuánto se gastó de
corriente ayer?», la forma que se le escapó en el
campo el 2026-12-05): con «gastar» hace falta nombrar
el dominio (la corriente, la luz, los kWh, el ciclo),
porque gastar sin apellido puede ser dinero. El parte vigente (estado «consumo») se
refresca en cada lectura — el brazo trae el CSV de la
corriente de la Legion al preguntar — y se dice tal
cual, sin pasar por el cerebro. Sin parte, la verdad
de script: aún no lo hay y cómo nace.

## Qué trae el parte
Lo reduce el paquete contador, que es quien sabe leer
el formato de la cadena, desde las filas del CSV:
- **El último día registrado**, con su fecha y sus
  kWh — la última fila del archivo.
- **Ayer**: la fila de ayer, si existe; si aún no
  aterrizó, el parte lo dice («aún no tiene fila»),
  sin rellenar con otro día.
- **Lo que va del ciclo**: el acumulado de la ventana
  del ciclo que contiene al último día registrado, con
  sus dos fechas a la vista y el conteo de días.

## Las dos ventanas
El parte conoce los dos cortes de la casa (fallo del
2026-12-05, tras el cotejo con la app oficial de
TXU, que fechó el corte en curso 13/11 → 15/12):
- **La ventana configurada del contador** — su inicio
  y su fin en el entorno — manda si el último día cae
  dentro: es el ciclo que el contador juzga (el
  primero del plan nuevo: 16/12/2026 → 14/1/2027).
- **Antes de ella, el corte viejo**: el último ciclo
  del plan Clear Deal 12 corrió del 13/11/2026 al
  15/12/2026. Su inicio es un hecho de esta casa
  (visto en la app de TXU), no una regla — por eso va
  escrito en el código y aquí.
- **Sin configuración**, la regla general del plan
  nuevo: el ciclo abre el día 16 y cierra el 15.

## Por qué hacía falta
La vigía del contador habla solo por guardas — un
PASE, una guardia roja — y calla el resto del tiempo
por diseño. Eso la dejaba sin boca para la pregunta
ordinaria: el dato estaba en la casa (y desde la
alimentación por el brazo, fresco), pero ninguna ruta
lo leía para responder. Esta pieza es la boca, no
otro juez: el contador sigue calculando y decidiendo
lo suyo; el parte solo cuenta lo que el archivo dice.

## Límites y leyes que la gobiernan
Los números salen del archivo, nunca del modelo: la
ruta es medular y el cerebro no expresa ni redondea
este dato. La frescura es la de la cadena — un dato
por día, que el recolector copia a las 14:05 y el
brazo trae en la lectura —: entre recogida y recogida
el parte dice el último día que la Legion tiene, con
su fecha a la vista, y no inventa el día en curso. El
acumulado usa la ventana que le toca al último día
(las dos ventanas, arriba); si el contrato cambia de
corte, la ventana se cambia en el código y en el
libro, juntos.

> 2026-12-15 (rebanada 2 medias repasada): duplicado de fecha: manda la revisión más nueva, no la última fila; techo de 500 kWh por día y en la proyección del informe.

> 2026-12-20 (promedio): el parte trae el promedio diario del ciclo (acumulado ÷ días, dividido por la médula); «promedio de consumo» sin dominio también es ruta de consumo. Campo: sin la línea, el motor inventó 17,9 kWh; el real era 36,59.

> 2026-12-20 (proyección): el parte proyecta el cierre por ritmo (media del ciclo × días de la ventana) y dice el ajuste diario contra los umbrales de Esequiel: sobre 1.100 kWh hay que bajar, bajo 1.050 hay que subir, entre los dos sin ajuste; la cantidad es el exceso o faltante repartido entre los días restantes, con el ritmo máximo o mínimo resultante. «Proyección de consumo» es ruta de consumo. Campo: 146,35 kWh en 4 días, media 36,59, ventana de 30 días → 1.097,62 kWh, sin ajuste.

> 2026-12-20 (respuestas separadas): cada pregunta dice solo lo suyo, natural — cuánto se consumió (último día), de qué día es, cuánto hasta ahora, promedio, proyección, y cómo vamos (subir/bajar y cuánto). Sin andamiaje: ni la línea del CSV ni las filas descartadas se dicen; la única fila descartada del campo era el encabezado `ESIID,...` del CSV, que ya ni cuenta como descarte. «Dime cuál…» ya no cae en la captura de dictado.

> 2026-12-20 (secuencia y nuevo ciclo): el parte interno trae la secuencia — empezó, termina, hoy es el día N de T, días registrados y días que quedan después de hoy, distinguiendo calendario de registro — y cada pregunta dice solo lo suyo: cuántos días llevamos, cuándo empieza, cuándo termina, cuántos quedan, cuántos tiene. Campo: «cuántos días llevamos en el ciclo de corriente» cayó al motor e inventó 14; el real era día 5 con 4 registrados. Mano de nuevo ciclo con aprobación de Esequiel: dicta «comenzó un nuevo ciclo el… y termina el…» (o solo el fin, y empezó hoy), Igor valida y propone, y solo con su «apruebo» en el mismo canal la ventana cambia — guardada en estado persistente con la anterior en el registro — y se recalcula parte, promedio, proyección y aviso. Sin avance automático.
