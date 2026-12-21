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
los archivos de cada Maildir de <dominio-local>: cur más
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

## Manos completas (fallo de Esequiel, 2026-12-14)
Leer, archivar y marcar leído. Sin borrar, sin enviar,
sin desuscribir: esas manos no existen.

- remoto.correo_listar: remitentes, asuntos, fecha y
  leído/sin leer de la bandeja. Lectura.
- remoto.correo_leer: abre un correo por su uid.
  Lectura; la lectura queda registrada.
- remoto.correo_marcar: marca leído un lote nombrado
  de uids. Escritura, puerta de aprobación.
- remoto.correo_archivar: mueve el lote nombrado a
  Archive. Escritura, puerta de aprobación. Reversible.
- Parte diario con importancia según REMITENTES.md:
  importantes primero, ruido contado aparte.

Van por doveadm dentro de poste en la Legion, por el
brazo. Fronteras en el código: lote nombrado siempre,
máximo 50 por tanda de la mano, buzones de la casa,
y archivar/marcar exigen el fallo por lote de Esequiel
citado en la orden. Cada acción queda en bitácora y
memoria.

## Regla anti-phishing (fallo de Esequiel, 2026-12-14)
Si el nombre visible reclama una marca y el dominio
remitente no concuerda con esa marca, es phishing:
«Robinhood Security Account» <cc@segurosge.pt> dice
Robinhood y envía otra gente. La mano de listar lo
marca PHISHING con motivo, el parte diario lo pone
primero aunque no sea de hoy, y solo se archiva por
remoto.correo_archivar con fallo por lote. Nunca se
borra. Sin exención por dominio desde el 2026-12-20.
Marcas y dominios que concuerdan viven en
internal/tools/remote/phishing.go.

## Actualización 2026-12-15 (core en verde)
Las manos listar/leer/marcar/archivar viven en
correo_manos.go y se registran en el brazo;
marcar y archivar exigen puerta de aprobación,
nunca borrar. (smart-tag intocable hasta el 2026-12-20.)


> 2026-12-15: rebanada utilidades — itoa a mano sustituido por strconv y guardas getenv/contiene unidas en internal/utilidades; conducta igual.

> 2026-12-15: rebanada correo — marcar y archivar comparten una sola vía por verbo en core, remote y api; autorización actual y smart-tag intocable, conducta igual.

Nota 2026-12-15 (rebanada 6 medias, parseo): validación estricta de entradas, remitente/dominio sin falsificar, opciones no inyectables y salidas con tope.

> 2026-12-15: Puerta completa: por herramienta también exige identidad de Esequiel o Muse con delegación; marcar/archivar exigen `autorizacion` con el fallo por lote citado.

Nota 2026-12-15 (alta 29): marcar y archivar verifican su efecto re-leyendo —Seen presente, o fuera de INBOX con su GUID en Archive— y UIDVALIDITY se coteja antes y después: si cambia, no se toca o no se afirma.

> 2026-12-15 (rebanada 2 medias repasada): listar admite el centinela 1001 para declarar el truncado del parte diario.

> 2026-12-15 (rebanada 2 medias repasada): tope 1001 de centinela para declarar truncado; listar sigue solo lectura.

> 2026-12-15 (rebanada 2 medias repasada): sin cambio de conducta; huella por el archivo compartido del correo.

> 2026-12-15 (bajas familia 2, substrings): las rutas y la clasificación casan por palabra entera o frase, no por subcadena — «llamada» no es llama, «tipo» no es ip, «credencial» no es red, «andaluz» no es luz, «cuidado» no es uid, «no autorizo» no autoriza, «borrador/apagado» no ordenan, «excelente pregunta» no aprueba ni enunciar la ley corrige, «## No importantes» no clasifica; phishing mira también parte local, etiquetas del dominio, homoglyphs y asunto con contexto; la lista prohibida se lee por segmentos shell, no por subcadena.

> 2026-12-15 (bajas familia 3, reloj/zona/contratos/parseo): los sellos llevan desplazamiento de zona, «hoy» del correo se parsea y se convierte a la zona local, el atraso de la instantánea no se redondea, los recortes son por runas sin partir UTF-8, los contratos llevan versión y validan fecha real, rango y cotas, la basura JSON tras el cierre rechaza, el campo nuevo del recolector ya no rompe la lectura del parte, el nombre de parte exige calendario real y el contador solo acepta campos exactos y kWh decimal llano.

> 2026-12-15 (rebanada 8 de bajas, familia 6 sondas/métricas): la sonda declara el hueco en vez de inventar el cero — duplicados y degradado no cuentan como fallo ni recuperación, Jellyfin activo exige cuerpo Healthy, unidad inexistente no es inactiva, SMART sin veredicto no es FAILED, available_spare se guarda y alerta bajo, lo no medido no se imprime como 0, correo/servicios contradictorios salen desconocidos declarados y el parcial bueno no se tira por el hueco.

> 2026-12-15 (resumen de correo y parte 8:30): doveadm search devuelve «guid uid» y la sonda cuenta postmaster sin marcarlo fantasma; el asunto encoded-word con relleno de más se decodifica.

> 2026-12-15 (costura marcar leído): la orden «marca todos los correos como leidos» es ruta medular — prepara lote nombrado de hasta 50 sin leer excluyendo smart-tag.net, pide la aprobación de Esequiel en el mismo canal («apruebo») y solo entonces ejecuta remoto.correo_marcar y verifica \Seen; sin aprobación no marca nada y la propuesta caduca a la media hora.

> 2026-12-15 (arreglo UIDVALIDITY): la causa de que aprobar no marcara era la allowlist sudo del brazo igor en la Legion sin `doveadm mailbox status` (tenía fetch/search/flags/move/mailbox create); se añadió esa línea de solo lectura. Y si el transporte cae ANTES del verbo (status o fetch de revisión), el error lleva ErrCorreoSinEfecto y la propuesta aprobada se restaura exacta, sin renovar su caducidad: la aprobación no se quema sin haber tocado el buzón. UIDVALIDITY cambiada, rechazo del lote, error del verbo o de la verificación sí consumen la propuesta.

> 2026-12-16 (sinónimos de aprobación): la puerta del lote acepta como mensaje entero apruebo, aprobar, aprobado, hazlo, sí y bien (fallo de Esequiel tras decir «Aprobar» y que cayera al motor). Solo con propuesta viva en el mismo canal; sin propuesta no secuestra el texto, otro canal y caducada no marcan, y un genérico (sí/bien/hazlo) con propuesta de nota más reciente en el canal confirma la nota, no el lote.

> 2026-12-20 (derogación smart-tag y lotes encadenados, fallo de Esequiel): la ley de smart-tag.net intocable queda derogada — se marca y se archiva como cualquier remitente, pasa la regla anti-phishing sin exención y si reclama robinhood discordante entra al auto-archivo. «Marca todos los correos como leídos» prepara TODOS los sin leer (smart-tag incluido) y una sola aprobación ejecuta en tandas internas de 50 verificadas hasta terminar; si una tanda falla a mitad se declara el parcial exacto. El tope de 50 sigue dentro de la mano, no en la aprobación.
