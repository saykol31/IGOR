# Vigía del contador

## Qué hace
Vigila el ciclo de TXU con el programa contador: proyecta el
consumo contra la banda del plan y avisa solo cuando hay algo
que decidir. Igor reporta; el cálculo lo hace el contador, un
programa cerrado en Go.

## Qué la dispara
Su propio bucle, pero solo mira a partir de las **14:15**: antes,
el dato del día aún no aterrizó en Smart Meter Texas y el
veredicto sería el de ayer — avisar con el dato viejo es avisar
mal. La recogida diaria deja el CSV en la Legion a las 13:00 y
la MSI lo baja a las 14:00.

## Qué lee y qué toca
Lee el veredicto del binario contador (bin/contador) sobre el
CSV del ciclo y el historial. No toca la cuenta de TXU ni el
medidor: lee el dato ya recogido.

## Qué devuelve
Nada si no hay aviso. Con aviso: nivel y título según la palabra
del contador — PASE → actuar; EMPUJE y FUERA DE ALCANCE →
vigilar; guardia roja → vigilar; guardia amarilla → info.

## Cuándo calla y cuándo avisa
Calla en banda y sin datos. El mismo aviso no se repite: la
clave del informe deduplica, y cuando el ciclo vuelve a la banda
la clave se limpia — la próxima alerta nace aunque sea del mismo
nivel.

## Límites y leyes que la gobiernan
La banda del plan Smart 1000 Select 14: llegar a 1.000 kWh por
el crédito, no pasar de 1.050. Lo cerrado va a script: el
contador calcula, Igor solo mira y avisa.
