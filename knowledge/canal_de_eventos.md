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
