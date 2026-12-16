# Monitor de servicios

## Qué hace
Toma el pulso de la casa en bucle: la salud de la memoria, el
cerebro y el tablero de servicios, y avisa de las caídas
verificadas — nunca de un tropiezo suelto.

## Qué la dispara
Su propio bucle, desde el arranque: una pasada al nacer y otra
con cada tic del periodo.

## Qué lee y qué toca
Lee el pulso completo (`/salud` interno): memoria, extremo del
cerebro y los servicios — los de la Legion por el brazo, con
Jellyfin cruzado. No toca ningún servicio: los mira.

## Qué devuelve
Alertas al difusor cuando una caída queda verificada, y el
error en bitácora si la memoria no responde.

## Cuándo calla y cuándo avisa
Una alerta no nace de un solo chequeo (C-04): hacen falta **dos
fallos seguidos** del mismo servicio. Avisada una caída, no se
repite hasta pasado el enfriamiento; la recuperación limpia la
cuenta y la próxima caída cuenta desde cero.

## Límites y leyes que la gobiernan
El veredicto de Jellyfin es cruzado (C-02): sonda HTTP caída con
el contenedor corriendo no es un servicio caído — es una sonda
que no llegó, y se dice así; caído por las dos vías, verificado.
La falsa «Servicio caído» del 2026-12-01 y la del 2026-12-03
nacieron de avisar sin cruzar y sin esperar el segundo fallo.


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15 (rebanada 3 medias repasada, concurrencia): la época viaja con la respuesta que la produjo, no como global compartida; Cerrar cancela y espera la corrida de ingreso entera y cancelar antes de lanzar impide lanzar; FijarAvisador va bajo llave en jobs y los censos leen el avisador bajo la suya; un aviso no se consume sin avisador conectado; acuses idénticos no cuelgan Decir; el difusor no retiene su cerrojo durante SQLite; el contador JSON-RPC del puente es atómico.

Medias repasada 2026-12-15: el monitor alerta «Servicio degradado» además de caído.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.
