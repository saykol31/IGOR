# El canal de eventos

## Qué hace

Es la conexión abierta entre la app e Igor: por ella
Igor empuja sus eventos en tiempo real — los acuses de
los trabajos, las alertas, las respuestas — y la app
manda sus peticiones y sus confirmaciones de entrega de
la outbox. Una sola conexión hace de calle de ida y de
vuelta.

## Qué la dispara

La app abre la conexión y la mantiene viva: un ping de
mantenimiento sale cada minuto e Igor contesta los del
cliente con su pong. Al abrir con marca, el cliente
recibe primero lo que la outbox aún no le confirmó,
en orden, antes de lo nuevo.

## Qué lee y qué toca

Lee las tramas del cliente por el lector del protocolo y
los eventos del difusor. Toca solo la conexión: escribe
tramas, contesta cierres y corta la conexión que rompe
el protocolo o deja de leer.

## Qué devuelve

Al cliente, los eventos y las respuestas en cuanto
ocurren. A Igor, las peticiones del cliente como
peticiones entrantes del canal «telefono» y las marcas
de confirmación para la outbox.

## Cuándo calla y cuándo avisa

El canal no avisa de sí mismo: si la conexión muere, el
difusor sigue guardando en la outbox y la reposición al
reconectar trae lo perdido. La bitácora de la API guarda
los cortes que el servidor sí registra.

## Límites y leyes

- El protocolo es el RFC 6455 entero, también para el
  cliente: toda su trama viene con máscara, las de
  control no se fragmentan ni pasan de 125 bytes, y los
  bits reservados sin extensión o un código desconocido
  cierran la conexión con el código 1002.
- El apretón de manos se valida entero: método,
  cabeceras, versión 13 y la llave como base64 de
  16 bytes.
- Toda escritura lleva plazo de 30 segundos y toda
  lectura el suyo de tres minutos: una conexión que
  puede vivir horas no se cuelga en un cliente que dejó
  de leer ni en uno que dejó de hablar.
- Escritor único: todo lo que sale pasa por un solo
  cauce, para que dos tramas nunca se pisen.

El cliente de este canal — la costura del puente —
reconecta solo (V): una supervisora cose la primera
vez y cose de nuevo tras cada corte, con la espera
doblando entre fallos seguidos (5 s, 10 s, 20 s…) hasta
un techo de un minuto, y volviendo a la base tras cada
costura lograda. La marca de agua de la outbox hace el
resto: al reconectar, la costura declara su marca
(`?desde=N`) y recibe lo que no había confirmado, de
modo que un reinicio de Igor ya no deja al puente
muerto ni pierde eventos por el camino. Si el par
escribe mientras no hay costura, el puente lo dice en
el chat en vez de callar.

2026-12-15: rebanada 5 de medias, concurrencia y ciclo de vida.


> 2026-12-15 (rebanada 7 de medias, persistencia atómica): escrituras por temporal+fsync+renombre (utilidades.EscribirAtomico/AgregarDurable) y cola de memoria en transacción con synchronous=FULL; un corte no deja archivos a medias ni compuestos a mitad.

> 2026-12-15 (rebanada 2 de la repasada, altas 9–15 datos y memoria): el acumulado del contador ilegible o corrupto no se pisa; el diario de pasos no resucita terminales ni cierra sin verificación; la outbox confirma por cliente con techo; la cola de memoria transacciona en conexión dedicada, cancelar en cola cancela y un pánico no la mata; el evaluador RAA no confunde negación con confesión ni «sin fallo» con fallo.

Nota 2026-12-15 (altas 22–23 y 26): si el escritor WebSocket muere, la conexión se cierra entera; la costura del puente entrega antes de confirmar la outbox y no dice dos veces un evento reentregado; el login fallido sin rescate sale con error.

> 2026-12-15 (rebanada 5 de medias de la repasada, API/tools): la reposición al suscribir no duplica: el bombeo en vivo descarta lo ya repuesto por ID.

Medias repasada 2026-12-15: el puente respeta el estado HTTP, acepta solo peticiones de contacto de verdad (contentType 11 / notificación tipo 5), marca wss/https con TLS (la llave no viaja en claro) y pone plazos a marcar, apretón y escritura; las señales de apagado se registran antes de arrancar en igor y puente.

> 2026-12-15 (bajas, rebanada 1, candidatas a media): cada trama WebSocket recibida renueva el plazo de lectura, pong incluido; una conexión sana pero ociosa que contesta al ping ya no muere a los tres minutos.

> 2026-12-15 (bajas, rebanada 2, familia 1 secretos/permisos/forja): la llave de Igor se valida antes del apretón (un CRLF no inyecta cabeceras), la base se une sin concatenar, la marca de agua queda 640 y lo que el puente imprime de fuera va saneado a una línea sin ANSI.

> 2026-12-15 (bajas familia 5, API/silencios): el difusor avisa al suscriptor que perdió eventos con el conteo exacto antes del siguiente; el WS cierra con código RFC (1002/1003/1007/1009), declara fallos de reposición/confirmación como evento error, y texto con confirmar_hasta confirma y atiende.

> 2026-12-15 (bajas familia 8, crecimiento): pendientes del puente caducan a la hora, la reposición se pide siempre (desde=0 incluido) y la marca salta el hueco solo tras entregar, con aviso; vistos con techo 1000.

> 2026-12-15 (rebanada 10 de bajas, familia 9): el apretón del puente exige línea de estado HTTP/1.1 101 exacta, Sec-WebSocket-Accept presente y exacto y cabeceras bajo techo de 64 KiB; las señales que llegan antes del login se consumen en orden tras entrar, no se pierden.

> 2026-12-15 (puente Waku, troceo WinRAR): Waku limita en bytes (recomendado 4 KiB) y el parte de correo de 4.231 caracteres no aterrizaba en la app Status. Lo largo viaja ahora como cadena numerada [parte i/n], texto de cada parte bajo 3 KiB en bytes (1 KiB de margen para la sobrecarga del sobre), en orden y cortando por líneas sin partir runas; quitadas las cabeceras se reensambla el original exacto. Lo corto va intacto. Si una parte falla, la cadena se detiene nombrándola y no se confirma entrega completa.

> 2026-12-16 (inundación de acuses): la reposición marca cada evento como repuesto y drena todos los lotes en la misma conexión. El puente nunca dice un acuse repuesto y en vivo exige peticion_id exacto; sin ID no vale que haya una petición en vuelo. La alerta informativa vieja repuesta se registra en silencio para que la marca avance sin inundar; lo reciente, lo que pide actuar y el parte de correo de las 8:30 sí se dicen.
