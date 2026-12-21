// El parte vigente del correo: el espejo del de fotos,
// sobre los buzones de poste. La mano del correo cuenta
// en vivo por el brazo; el ingreso fija la cuenta como
// estado y la médula la dice tal cual — cirugía del
// reloj del 2026-12-05: un dato fijado no se expresa,
// se dice. Nació del fallo del 2026-12-10: sin mano ni
// parte, el motor inventó que el correo no existía.
package core

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"igor/internal/tools/remote"
)

// textoParteCorreo compone el parte vigente del correo
// desde la cuenta de la mano: el único texto que responde
// por los buzones hasta que otro ingreso lo pise. Lleva
// las palabras de sus preguntas — correo, buzón, sin
// leer — y su fecha.
func textoParteCorreo(lista []remote.BuzonCorreo, fecha time.Time) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Correo de la casa — parte vigente del %s:",
		fecha.Format("2006-01-02 15:04 -07:00")))
	total, hoy, sinLeer := 0, 0, 0
	for _, buzon := range lista {
		sb.WriteString(fmt.Sprintf(" %s %d correos (hoy %d, sin leer %d);",
			buzon.Usuario, buzon.Total, buzon.Hoy, buzon.SinLeer))
		total += buzon.Total
		hoy += buzon.Hoy
		sinLeer += buzon.SinLeer
	}
	sb.WriteString(fmt.Sprintf(" total %d correos en los buzones (hoy %d, sin leer %d).",
		total, hoy, sinLeer))
	return sb.String()
}

// preguntaDeCorreo dice si el texto pregunta por la
// CUENTA del correo — cuántos hay, cuántos sin leer — y
// no una orden sobre el correo: «envía un correo» es
// acción y va por otra ruta.
func preguntaDeCorreo(minusculas string) bool {
	// Búsqueda por remitente no es conteo: «¿tengo correo
	// de la Killough?» va a la mano que busca, no a la
	// ficha del parte (fallo de campo 2026-12-16).
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return false
	}
	if !strings.Contains(minusculas, "correo") && !strings.Contains(minusculas, "buzón") &&
		!strings.Contains(minusculas, "buzon") {
		return false
	}
	for _, palabra := range []string{"cuántos", "cuantos", "cuántas", "cuantas",
		"sin leer", "llegaron", "tengo", "hay"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// pideCorreoNuevoHoy dice si solo se pregunta cuántos
// correos entraron hoy («algún correo nuevo»): respuesta
// corta y natural con la cuenta en vivo, no el parte
// entero (fallo de Esequiel, 2026-12-20). Importantes,
// resumen, lista o remitente van por sus rutas.
func pideCorreoNuevoHoy(minusculas string) bool {
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return false
	}
	// «correo nuevo de Killough» nombra remitente aunque el
	// adjetivo rompa el patrón «correo de…»: no es cuenta.
	if (strings.Contains(minusculas, "nuevo de ") || strings.Contains(minusculas, "nuevos de ")) &&
		!strings.Contains(minusculas, "de hoy") {
		return false
	}
	if !contienePalabra(minusculas, "correo", "correos") {
		return false
	}
	if contienePalabra(minusculas, "importante", "importantes", "resumen",
		"resúmeme", "resumeme", "lista", "remitente", "remitentes",
		"asunto", "asuntos", "novedades", "envía", "envia", "manda",
		"escribe", "redacta") {
		return false
	}
	if contienePalabra(minusculas, "nuevo", "nuevos", "nueva", "nuevas") {
		return true
	}
	return contienePalabra(minusculas, "hoy") &&
		contienePalabra(minusculas, "llegaron", "entraron", "hay", "tengo",
			"cuántos", "cuantos", "cuántas", "cuantas")
}

// respuestaCorreoNuevoHoy cuenta en vivo por la mano: el
// total entrado hoy en el buzón de Esequiel, dicho corto.
// La fecha/hora orienta por dentro; no se recita. Si la
// mano falla se declara, sin números de memoria.
func (c *Coordinador) respuestaCorreoNuevoHoy(ctx context.Context, quien string) string {
	if !identidadCorreoValida(quien) {
		return "El correo solo lo leen Esequiel o Muse con delegación registrada."
	}
	if c.brazo == nil {
		return "No pude contar el correo de hoy: sin brazo configurado. No te doy números de memoria."
	}
	cuentas, err := c.brazo.ContarCorreo(ctx)
	if err != nil {
		return "No pude contar el correo de hoy con la mano: " + err.Error() + ". No te doy números de memoria."
	}
	for _, cuenta := range cuentas {
		if cuenta.Usuario == "ezekiel" {
			switch cuenta.Hoy {
			case 0:
				return "No. Hoy no tienes correos nuevos."
			case 1:
				return "Sí. Hoy tienes 1 correo nuevo."
			default:
				return fmt.Sprintf("Sí. Hoy tienes %d correos nuevos.", cuenta.Hoy)
			}
		}
	}
	return "No pude contar el correo de hoy: la sonda no trajo tu buzón. No te doy números de memoria."
}

// pideCorreoSinLeer dice si solo se pregunta cuántos
// correos hay sin leer en total en el buzón: respuesta
// corta con la cuenta en vivo, no el parte entero
// (fallo de Esequiel, 2026-12-20). Importantes, resumen,
// lista, remitente, marcar/archivar, hoy o nuevos van
// por sus rutas.
func pideCorreoSinLeer(minusculas string) bool {
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return false
	}
	if !strings.Contains(minusculas, "sin leer") {
		return false
	}
	if !contienePalabra(minusculas, "correo", "correos", "buzón", "buzon") {
		return false
	}
	// «sin leer de Killough» nombra remitente: no es cuenta.
	if strings.Contains(minusculas, "sin leer de ") {
		return false
	}
	return !contienePalabra(minusculas, "importante", "importantes",
		"resumen", "resúmeme", "resumeme", "lista", "remitente",
		"remitentes", "asunto", "asuntos", "novedades", "marca",
		"marcar", "márcalos", "marcalos", "archiva", "archivar",
		"envía", "envia", "manda", "escribe", "redacta", "hoy",
		"nuevo", "nuevos", "nueva", "nuevas")
}

// respuestaCorreoSinLeer cuenta en vivo por la mano: el
// total sin leer del buzón de Esequiel, dicho corto y
// natural. Cómo se contó es consumo interno de Igor; no
// se recita. Si la mano falla se declara, sin números
// de memoria.
func (c *Coordinador) respuestaCorreoSinLeer(ctx context.Context, quien string) string {
	if !identidadCorreoValida(quien) {
		return "El correo solo lo leen Esequiel o Muse con delegación registrada."
	}
	if c.brazo == nil {
		return "No pude contar los correos sin leer: sin brazo configurado. No te doy números de memoria."
	}
	cuentas, err := c.brazo.ContarCorreo(ctx)
	if err != nil {
		return "No pude contar los correos sin leer con la mano: " + err.Error() + ". No te doy números de memoria."
	}
	for _, cuenta := range cuentas {
		if cuenta.Usuario == "ezekiel" {
			switch cuenta.SinLeer {
			case 0:
				return "No tienes correos sin leer."
			case 1:
				return "Tienes 1 correo sin leer."
			default:
				return fmt.Sprintf("Tienes %d correos sin leer.", cuenta.SinLeer)
			}
		}
	}
	return "No pude contar los correos sin leer: la sonda no trajo tu buzón. No te doy números de memoria."
}

// pideCorreoTotal dice si solo se pregunta cuántos
// correos hay en total en SU buzón: respuesta corta con
// la cuenta en vivo, no la suma de la casa desde la
// ficha vieja (fallo de Esequiel, 2026-12-20: dijo 554
// de todos los buzones; su buzón era 508). Sin leer,
// nuevos/hoy, importantes, resumen, lista, remitente o
// todos los buzones van por sus rutas.
func pideCorreoTotal(minusculas string) bool {
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return false
	}
	if !contienePalabra(minusculas, "correo", "correos", "buzón", "buzon") {
		return false
	}
	if contienePalabra(minusculas, "buzones", "importante", "importantes",
		"resumen", "resúmeme", "resumeme", "lista", "remitente",
		"remitentes", "asunto", "asuntos", "novedades", "marca",
		"marcar", "archiva", "archivar", "envía", "envia", "manda",
		"escribe", "redacta", "hoy", "nuevo", "nuevos", "nueva",
		"nuevas") || strings.Contains(minusculas, "sin leer") {
		return false
	}
	// «cuántos correos tengo de Killough» nombra remitente
	// sin el patrón «correo de…»: no es cuenta total.
	if strings.Contains(minusculas, "tengo de ") || strings.Contains(minusculas, "hay de ") {
		return false
	}
	if contienePalabra(minusculas, "total") {
		return true
	}
	// El genérico «cuántos correos tengo» sigue en su ruta
	// de siempre; solo el total o su buzón nombrado cuentan
	// en vivo y solo el suyo.
	return contienePalabra(minusculas, "cuántos", "cuantos",
		"cuántas", "cuantas") &&
		contienePalabra(minusculas, "buzón", "buzon")
}

// respuestaCorreoTotal cuenta en vivo por la mano: el
// total del buzón de Esequiel y solo el suyo, dicho
// corto y natural. Si la mano falla se declara, sin
// números de memoria ni de la ficha vieja.
func (c *Coordinador) respuestaCorreoTotal(ctx context.Context, quien string) string {
	if !identidadCorreoValida(quien) {
		return "El correo solo lo leen Esequiel o Muse con delegación registrada."
	}
	if c.brazo == nil {
		return "No pude contar los correos de tu buzón: sin brazo configurado. No te doy números de memoria."
	}
	cuentas, err := c.brazo.ContarCorreo(ctx)
	if err != nil {
		return "No pude contar los correos de tu buzón con la mano: " + err.Error() + ". No te doy números de memoria."
	}
	for _, cuenta := range cuentas {
		if cuenta.Usuario == "ezekiel" {
			switch cuenta.Total {
			case 0:
				return "No tienes correos en tu buzón."
			case 1:
				return "Tienes 1 correo en tu buzón."
			default:
				return fmt.Sprintf("Tienes %d correos en tu buzón.", cuenta.Total)
			}
		}
	}
	return "No pude contar los correos de tu buzón: la sonda no trajo tu buzón. No te doy números de memoria."
}

// pideRemitentesCorreoHoy dice si se pregunta quiénes
// escribieron hoy: remitentes agrupados con cuántos
// envió cada uno, no solo la cuenta ni el parte entero
// (fallo de Esequiel, 2026-12-20). Importantes, resumen,
// asuntos o un remitente nombrado van por sus rutas.
func pideRemitentesCorreoHoy(minusculas string) bool {
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return false
	}
	if !contienePalabra(minusculas, "hoy") {
		return false
	}
	if contienePalabra(minusculas, "ayer", "mañana", "manana",
		"importante", "importantes", "resumen", "resúmeme", "resumeme",
		"asunto", "asuntos", "marca", "marcar", "archiva", "archivar",
		"envía", "envia", "manda", "escribe", "redacta", "buzones") ||
		strings.Contains(minusculas, "sin leer") ||
		strings.Contains(minusculas, " hoy de ") {
		return false
	}
	quien := contienePalabra(minusculas, "quién", "quien", "quiénes", "quienes")
	if quien && contienePalabra(minusculas, "escribió", "escribio",
		"escribieron", "escrito", "escriben", "mandó", "mando",
		"mandaron", "envió", "envio", "enviaron", "enviado",
		"remitente", "remitentes") {
		return true
	}
	if contienePalabra(minusculas, "remitente", "remitentes") {
		return true
	}
	return quien && contienePalabra(minusculas, "correo", "correos")
}

// grupoRemitenteHoy acumula los correos de hoy de un
// remitente: cantidad y nombres vistos para elegir el
// más claro al decirlo.
type grupoRemitenteHoy struct {
	cantidad int
	nombres  map[string]int
	phishing bool
	dominio  string
}

func (g *grupoRemitenteHoy) nombre() string {
	mejor := ""
	mejorCantidad := -1
	for nombre, cantidad := range g.nombres {
		if cantidad > mejorCantidad ||
			(cantidad == mejorCantidad && len([]rune(nombre)) < len([]rune(mejor))) ||
			(cantidad == mejorCantidad && len([]rune(nombre)) == len([]rune(mejor)) && nombre < mejor) {
			mejor, mejorCantidad = nombre, cantidad
		}
	}
	return mejor
}

// dominioRegistrable reduce subdominios del mismo
// remitente a su dominio raíz: email.bestbuy.com y
// notification.capitalone.com agrupan con su casa.
func dominioRegistrable(dominio string) string {
	partes := strings.Split(strings.Trim(dominio, "."), ".")
	if len(partes) <= 2 {
		return dominio
	}
	ultima := partes[len(partes)-1]
	penultima := partes[len(partes)-2]
	if len(ultima) == 2 {
		switch penultima {
		case "co", "com", "org", "net", "gob", "edu", "ac":
			return strings.Join(partes[len(partes)-3:], ".")
		}
	}
	return strings.Join(partes[len(partes)-2:], ".")
}

var dominiosCorreoPersonal = map[string]bool{
	"gmail.com": true, "googlemail.com": true, "yahoo.com": true,
	"yahoo.es": true, "hotmail.com": true, "outlook.com": true,
	"live.com": true, "icloud.com": true, "me.com": true,
	"aol.com": true, "proton.me": true, "protonmail.com": true,
	"gmx.com": true, "mail.com": true, "zoho.com": true,
	"yandex.com": true,
}

// claveRemitenteHoy identifica al remitente para agrupar
// y da el nombre a decir. Una organización agrupa por su
// dominio raíz aunque cambie la dirección o el reclamo
// comercial; una persona en correo personal agrupa por
// su dirección, no con todo su proveedor. Phishing se
// nombra por el dominio real, nunca por la marca que
// reclama: decir «Robinhood te envió» sería legitimarlo.
func claveRemitenteHoy(correo remote.CorreoResumen) (clave, nombre string) {
	de := strings.TrimSpace(correo.De)
	nombre = de
	direccion := ""
	if i := strings.Index(de, "<"); i >= 0 {
		nombre = strings.TrimSpace(de[:i])
		if j := strings.Index(de[i:], ">"); j >= 0 {
			direccion = strings.TrimSpace(de[i+1 : i+j])
		}
	} else if strings.Contains(de, "@") {
		nombre = ""
		direccion = de
	}
	dominio := strings.ToLower(strings.TrimSpace(correo.Dominio))
	if dominio == "" {
		if i := strings.LastIndex(direccion, "@"); i >= 0 {
			dominio = strings.ToLower(strings.TrimSpace(direccion[i+1:]))
		}
	}
	nombre = strings.Trim(nombre, " \"'")
	nombre = strings.Join(strings.Fields(nombre), " ")
	for _, sufijo := range []string{", Inc.", " Inc.", ", LLC", " LLC", " & Co.", " & Co"} {
		nombre = strings.TrimSpace(strings.TrimSuffix(nombre, sufijo))
	}
	if !strings.Contains(nombre, " ") {
		for _, sufijo := range []string{".com", ".net", ".org"} {
			if strings.HasSuffix(strings.ToLower(nombre), sufijo) {
				nombre = nombre[:len(nombre)-len(sufijo)]
			}
		}
	}
	if correo.Phishing {
		desde := dominio
		if desde == "" {
			desde = nombre
		}
		if desde == "" {
			desde = "remitente sin nombre"
		}
		return "phishing|" + desde, desde
	}
	if nombre == "" {
		if dominio != "" {
			nombre = dominio
		} else if direccion != "" {
			nombre = direccion
		} else {
			nombre = "remitente sin nombre"
		}
	}
	if dominio != "" && dominiosCorreoPersonal[dominioRegistrable(dominio)] && direccion != "" {
		return "correo|" + strings.ToLower(direccion), nombre
	}
	if dominio != "" {
		return "dominio|" + dominioRegistrable(dominio), nombre
	}
	return "nombre|" + plegarAcentos(nombre), nombre
}

// respuestaRemitentesCorreoHoy lista en vivo el buzón de
// Esequiel y agrupa los correos recibidos hoy por
// remitente, ordenados por cantidad. Solo su buzón: la
// suma de la casa no contesta quién le escribió a él.
// Si la mano falla se declara, sin nombres de memoria.
func (c *Coordinador) respuestaRemitentesCorreoHoy(ctx context.Context, quien string) string {
	if !identidadCorreoValida(quien) {
		return "El correo solo lo leen Esequiel o Muse con delegación registrada."
	}
	if c.brazo == nil {
		return "No pude revisar quiénes te escribieron hoy: sin brazo configurado. No te doy nombres de memoria."
	}
	lista, err := c.ListarCorreoManos(ctx, "ezekiel", 1001, quien)
	if err != nil {
		return "No pude revisar quiénes te escribieron hoy con la mano: " + err.Error() + ". No te doy nombres de memoria."
	}
	truncado := len(lista) > 1000
	if truncado {
		lista = lista[:1000]
	}
	ahora := time.Now().In(zonaCasa())
	grupos := map[string]*grupoRemitenteHoy{}
	encontrados := 0
	for _, correo := range lista {
		if !correoEsDeHoy(correo.Fecha, ahora) {
			continue
		}
		encontrados++
		clave, nombre := claveRemitenteHoy(correo)
		grupo := grupos[clave]
		if grupo == nil {
			grupo = &grupoRemitenteHoy{nombres: map[string]int{}, phishing: correo.Phishing}
			if correo.Phishing {
				grupo.dominio = nombre
			}
			grupos[clave] = grupo
		}
		grupo.cantidad++
		grupo.nombres[nombre]++
	}
	// Cotejo con la cuenta exacta de hoy: si la lista
	// revisada no trae todos, se declara en vez de servir
	// un agrupado parcial como si fuera el día entero.
	nota := ""
	if cuentas, err := c.brazo.ContarCorreo(ctx); err == nil {
		for _, cuenta := range cuentas {
			if cuenta.Usuario == "ezekiel" && cuenta.Hoy != encontrados {
				nota = fmt.Sprintf(" La cuenta de hoy dice %d y en la lista revisada encontré %d; te agrupo esos %d.",
					cuenta.Hoy, encontrados, encontrados)
			}
		}
	} else if truncado {
		nota = " La lista revisada puede estar incompleta."
	}
	if encontrados == 0 {
		if nota != "" {
			return "Hoy no encontré correos en la lista revisada." + nota
		}
		return "Hoy nadie te ha escrito."
	}
	var normales, phishing []*grupoRemitenteHoy
	for _, grupo := range grupos {
		if grupo.phishing {
			phishing = append(phishing, grupo)
		} else {
			normales = append(normales, grupo)
		}
	}
	ordenar := func(lista []*grupoRemitenteHoy) {
		sort.Slice(lista, func(i, j int) bool {
			if lista[i].cantidad != lista[j].cantidad {
				return lista[i].cantidad > lista[j].cantidad
			}
			return lista[i].nombre() < lista[j].nombre()
		})
	}
	ordenar(normales)
	ordenar(phishing)
	var sb strings.Builder
	if len(normales) > 0 {
		sb.WriteString("Hoy te escribieron: ")
		frases := make([]string, 0, len(normales))
		for _, grupo := range normales {
			sustantivo := "correos"
			if grupo.cantidad == 1 {
				sustantivo = "correo"
			}
			frases = append(frases, fmt.Sprintf("%s te envió %d %s",
				grupo.nombre(), grupo.cantidad, sustantivo))
		}
		sb.WriteString(strings.Join(frases, "; "))
		sb.WriteString(".")
	}
	for _, grupo := range phishing {
		if sb.Len() > 0 {
			sb.WriteString(" Además ")
		} else {
			sb.WriteString("Hoy solo ")
		}
		if grupo.cantidad == 1 {
			fmt.Fprintf(&sb, "llegó 1 correo de PHISHING desde %s.", grupo.dominio)
		} else {
			fmt.Fprintf(&sb, "llegaron %d correos de PHISHING desde %s.", grupo.cantidad, grupo.dominio)
		}
	}
	return sb.String() + nota
}

// ProcesarCorreo cuenta los buzones por el brazo y fija
// el parte vigente del correo en la memoria, EN SILENCIO
// (fallo de Esequiel, 2026-12-16): el conteo horario es
// para conocimiento de Igor, para estar actualizado cuando
// le pregunten; no se anuncia al chat cada hora. Lo que sí
// se dice: el parte de las 8:30 y la respuesta a la
// pregunta. El vigía de partes vigila su vejez y propone
// este ingreso cuando el parte pasa su umbral.
func (c *Coordinador) ProcesarCorreo(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	// Bloqueo Robinhood (fallo de Esequiel, 2026-12-16):
	// antes de contar, fuera del INBOX lo que diga
	// Robinhood con dominio discordante. Si la mano
	// falla se anota y el conteo sigue: no se maquilla
	// ni se pierde el parte por el bloqueo.
	if _, err := c.autoArchivarRobinhood(ctx); err != nil {
		c.log.Error("coordinador: auto-archivo robinhood: %v", err)
	}
	lista, err := c.brazo.ContarCorreo(ctx)
	if err != nil {
		return 0, err
	}
	parte := textoParteCorreo(lista, time.Now())
	if err := c.memoria.FijarEstado(ctx, "correo", parte); err != nil {
		c.log.Error("coordinador: fijar el parte del correo: %v", err)
		return 0, err
	}
	if err := c.memoria.Aprender(ctx, "correo", parte, "correo"); err != nil {
		c.log.Error("coordinador: aprender el parte del correo: %v", err)
	}
	c.log.Evento("correo", "parte vigente fijado: "+parte)
	return 1, nil
}
