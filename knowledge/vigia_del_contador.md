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

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.

> 2026-12-20 (proyección): la vigía avisa sola por la proyección por ritmo (media del ciclo × días de la ventana, no la mezclada con el homólogo del núcleo, que ese día decía 921 con ritmo real de 1.097,62): sobre 1.100 kWh bajar, bajo 1.050 subir, con la cantidad diaria y el ritmo resultante en el aviso. La clave lleva el día: un aviso diario con la cantidad vigente mientras siga fuera de la zona 1.050–1.100; dentro, silencio y clave limpia.
