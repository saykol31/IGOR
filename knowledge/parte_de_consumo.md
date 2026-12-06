# El parte del consumo: la cuarta cirugía del reloj

## Qué hace
La pregunta «¿cuánto se consumió ayer?» y su hermana
«¿cuánto se ha consumido?» ya tienen ruta: la MEDULAR
del consumo. El parte vigente (estado «consumo») se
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
- **Lo que va del ciclo**: el acumulado desde el
  último día 16 (el ciclo de la casa abre el 16) hasta
  el último día registrado, con el conteo de días.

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
acumulado usa la regla del ciclo de la casa (abre el
16); si el contrato cambia de día de corte, la regla
se cambia aquí y en el libro, juntos.
