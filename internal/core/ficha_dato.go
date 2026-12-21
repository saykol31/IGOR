// ============================================================
// FICHA COMO DATO — REBANADA 3 DEL PRIMITIVO (2026-12-14,
// fallo de Esequiel: «Puerta rebanada tres, ficha como dado»).
//
// La ruta se activa con motor presente:
//   - pregunta-doctrina: motor-solo. La palabra medular ya no
//     roba la pregunta enseñando la tarjeta cruda.
//   - parte-estado: motor-con-ficha. La ficha medular sube
//     como DATO estructurado (fuente, fecha, contenido) y el
//     motor la dice con sus palabras. Los números medidos no
//     se reescriben: si la respuesta trae un número que no
//     está en la ficha ni en la pregunta, se descarta y se
//     entrega la ficha cruda declarada.
//   - orden/emergencia/anomalía: sin cambio en esta rebanada
//     (la orden sigue por su puerta; lo demás, rebanadas
//     siguientes).
// Sin motor o con confianza baja del mini: comportamiento de
// siempre (reflejo medular). Reversa: binario anterior.
// ============================================================

package core

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"igor/internal/brain"
	"igor/internal/planner"
)

const confianzaMinimaRuta = 0.70

var reNumero = regexp.MustCompile(`-?\d+(?:[.,]\d+)?`)

// numerosDe extrae los números de un texto normalizando la
// coma decimal a punto para comparar.
func numerosDe(s string) map[string]bool {
	out := map[string]bool{}
	for _, n := range numerosEnOrden(s) {
		out[n] = true
	}
	return out
}

// numerosEnOrden extrae los números en su orden, con
// signo: -5 no es 5 (medias repasada 2026-12-15). El
// guion pegado a un dígito anterior es separador de
// fecha o rango (2026-12-10), no signo.
func numerosEnOrden(s string) []string {
	var out []string
	for _, loc := range reNumero.FindAllStringIndex(s, -1) {
		n := s[loc[0]:loc[1]]
		if strings.HasPrefix(n, "-") && loc[0] > 0 {
			previo := s[loc[0]-1]
			if previo >= '0' && previo <= '9' {
				n = n[1:]
			}
		}
		out = append(out, strings.Replace(n, ",", ".", 1))
	}
	return out
}

// numerosFieles: los números de la respuesta deben ser una
// subsecuencia, en orden y con signo, de los de la ficha
// más los de la pregunta (medias repasada 2026-12-15: el
// conjunto dejaba pasar el signo cambiado, el valor
// repetido y los valores cruzados entre etiquetas).
// Omitir está permitido; inventar, repetir o cruzar, no.
// Respuesta vacía no es fiel: es hueco, y cae a la ficha.
func numerosFieles(respuesta, ficha, pregunta string) bool {
	if strings.TrimSpace(respuesta) == "" {
		return false
	}
	permitidos := append(numerosEnOrden(ficha), numerosEnOrden(pregunta)...)
	i := 0
	for _, n := range numerosEnOrden(respuesta) {
		for i < len(permitidos) && permitidos[i] != n {
			i++
		}
		if i >= len(permitidos) {
			return false
		}
		i++
	}
	return true
}

// fichaComoDato estructura la ficha medular para el motor:
// fuente y fecha delante, instrucción de no reescribir
// números, y el contenido tal cual lo midió la mano.
func fichaComoDato(fuente, contenido string, fechaParte time.Time) string {
	// La fecha es la del parte, no la de presentarse
	// (medias repasada 2026-12-15): un parte viejo se
	// presenta viejo, y sin fecha se declara.
	fecha := "sin fecha registrada; no la inventes ni la des por de hoy"
	if !fechaParte.IsZero() {
		fecha = fechaParte.Local().Format("2006-01-02 15:04 -07:00")
	}
	return fmt.Sprintf("FICHA MEDULAR (dato medido, no doctrina)\n"+
		"fuente: %s\nfecha del parte: %s\n"+
		"Regla: responde la pregunta con tus palabras usando solo esta ficha. "+
		"Los números se copian exactos, sin redondear ni convertir. "+
		"Si la ficha no trae lo preguntado, dilo; no lo inventes. "+
		"No enseñes la ficha cruda ni hables de la ficha.\n"+
		"contenido:\n%s", fuente, fecha, contenido)
}

// fichaDeParte obtiene la ficha medular que hoy se enseñaría
// cruda para una pregunta de parte-estado, con la fecha del
// parte (medias repasada 2026-12-15: presentarla con la
// fecha de hoy rejuvenecía un parte viejo). La sonda en
// vivo (túnel, tablero) lleva la fecha de ahora porque se
// midió ahora. ok=false si no hay ficha conocida: entonces
// no se intercepta nada.
func (c *Coordinador) fichaDeParte(ctx context.Context, pet Peticion, minusculas string) (fuente, contenido string, fecha time.Time, ok bool) {
	estado := func(clave string) (string, time.Time, bool) {
		parte, fecha, err := c.memoria.EstadoConFecha(ctx, clave)
		return parte, fecha, err == nil && parte != ""
	}
	switch {
	case preguntaDeMultimedia(minusculas):
		if p, f, hay := estado("multimedia"); hay {
			return "parte vigente multimedia/Jellyfin", p, f, true
		}
	case preguntaDeFotos(minusculas):
		if p, f, hay := estado("fotos"); hay {
			return "parte vigente de fotos", p, f, true
		}
	case preguntaDeActualizaciones(minusculas):
		if p, f, hay := estado("actualizaciones"); hay {
			return "parte vigente de actualizaciones", p, f, true
		}
	case preguntaDeCorreo(minusculas):
		if p, f, hay := estado("correo"); hay {
			return "parte vigente del correo", p, f, true
		}
	case preguntaDeCenso(minusculas):
		if p, err := c.estadoDeCenso(ctx); err == nil && p != "" {
			_, f, _ := estado("censo")
			return "parte vigente del censo de red", p, f, true
		}
	case preguntaDeConsumo(minusculas):
		if p, err := c.estadoDeConsumo(ctx); err == nil && p != "" {
			_, f, _ := estado("consumo")
			return "parte vigente del consumo", respuestaConsumo(minusculas, p), f, true
		}
	case preguntaDeTunel(minusculas):
		return "sonda del túnel qBittorrent", c.respuestaDeTunel(ctx), time.Now(), true
	case preguntaEstadoMaquina(minusculas):
		// Cura 2026-12-14: la Legion/servidor como máquina
		// completa no es un servicio del tablero; su ficha es
		// el tablero entero subido como dato, para que el motor
		// lo diga con sus palabras y no se enseñe crudo.
		inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanServicios())
		if texto := strings.TrimSpace(inf.Texto()); texto != "" {
			return "tablero de servicios de la Legion, máquina completa", texto, time.Now(), true
		}
	default:
		if clave, nombrado := servicioNombrado(minusculas); nombrado && !esPreguntaDeDato(minusculas) {
			inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanServicios())
			if linea := lineaDelServicio(inf.Texto(), clave); linea != "" {
				return "tablero de servicios, línea de " + clave, linea, time.Now(), true
			}
		}
	}
	return "", "", time.Time{}, false
}

// esCopiaCruda: la respuesta es la ficha tal cual o trae
// su arranque literal largo (80 runas, no bytes: el corte
// por bytes partía la runa del borde y pesaba las
// multibyte como arranque largo, bajas familia 3) —
// enseñar la tarjeta, no decirla.
func esCopiaCruda(resp, contenido string) bool {
	r, c := strings.TrimSpace(resp), strings.TrimSpace(contenido)
	if r == c {
		return true
	}
	if runas := []rune(c); len(runas) > 80 && strings.Contains(r, string(runas[:80])) {
		return true
	}
	return false
}

// rutaFichaDato es la puerta de la rebanada 3. Devuelve
// (respuesta, true) si interceptó; (\"\", false) si la
// pregunta sigue por el camino de siempre.
func (c *Coordinador) rutaFichaDato(ctx context.Context, pet Peticion, convID int64, texto, minusculas string) (string, bool) {
	// El resumen/parte de correo es mano en vivo, no ficha
	// vieja expresada por el motor (fallo 2026-12-15).
	if pideParteDiarioCorreo(minusculas) || pideCorreoNuevoHoy(minusculas) || pideCorreoSinLeer(minusculas) || pideCorreoTotal(minusculas) || pideRemitentesCorreoHoy(minusculas) || esResumenCorreoRemitente(minusculas) {
		return "", false
	}
	// Búsqueda por remitente: mano en vivo, nunca la
	// ficha del conteo expresada por el motor.
	if _, busca := busquedaCorreoRemitente(minusculas); busca {
		return "", false
	}
	clase, confianza, hayMini := brain.ClasificarIntencionMini(texto)
	if !hayMini || confianza < confianzaMinimaRuta {
		return "", false
	}
	if clase != brain.IntencionPreguntaDoctrina && clase != brain.IntencionParteEstado {
		return "", false
	}
	if c.cerebro == nil {
		return "", false
	}
	if _, despierto := c.cerebro.Salud(ctx); !despierto {
		return "", false // sin motor: reflejo de siempre
	}
	// Una ficha de parte conocida manda sobre la clase
	// del mini: si la médula tiene el parte medido, es
	// parte-estado aunque el clasificador diga doctrina
	// (censo 2026-12-15: «equipos inactivos» caía a
	// motor-solo sin ficha y el motor rellenaba).
	fuente, contenido, fechaParte, hay := c.fichaDeParte(ctx, pet, minusculas)
	if clase == brain.IntencionPreguntaDoctrina && !hay {
		// Solo intercepta el robo: si la médula no iba a
		// enseñar tarjeta, el camino abierto ya era motor.
		if rutaRealAproximada(pet, texto, minusculas) != "reflejo-medular" {
			return "", false
		}
		resp, err := c.pensarRespuesta(ctx, convID, texto)
		if err != nil {
			c.log.Aviso("ficha-dato: motor-solo falló, sigue camino de siempre: %v", err)
			return "", false
		}
		return resp, true
	}
	// parte-estado: ficha como dato.
	if !hay {
		return "", false
	}
	ficha := fichaComoDato(fuente, contenido, fechaParte)
	resp, err := c.pensarRespuestaObs(ctx, convID, texto, ficha)
	if err != nil {
		c.log.Aviso("ficha-dato: motor-con-ficha falló, ficha cruda: %v", err)
		return contenido, true
	}
	if esCopiaCruda(resp, contenido) {
		// El motor enseñó la tarjeta tal cual: un
		// reintento con la orden explícita de decirlo
		// en frase propia. Si repite, se acepta: dato
		// fiel vale más que forma.
		if resp2, err2 := c.pensarRespuestaObs(ctx, convID,
			texto+" Respóndeme en una o dos frases tuyas, sin copiar la ficha ni usar su formato.", ficha); err2 == nil && !esCopiaCruda(resp2, contenido) {
			resp = resp2
		}
	}
	if !numerosFieles(resp, contenido, texto) {
		c.log.Aviso("ficha-dato: respuesta con número no medido, se entrega la ficha cruda")
		return contenido, true
	}
	return resp, true
}

// preguntaEstadoMaquina: estado de la Legion/servidor como
// máquina completa (encendida, corriendo, caída), no un
// servicio suelto ni un dato de memoria (IP/hostname).
func preguntaEstadoMaquina(minusculas string) bool {
	if esPreguntaDeDato(minusculas) {
		return false
	}
	maquina := strings.Contains(minusculas, "legion") ||
		strings.Contains(minusculas, "legión") ||
		strings.Contains(minusculas, "servidor")
	if !maquina {
		return false
	}
	for _, palabra := range []string{"corriendo", "caída", "caida", "caído", "caido", "encendid", "apagad", "cómo está", "como esta", "estado", "viva", "vivo", "responde", "contesta", "funcionando", "funciona", "activa", "activo", "en pie", "en línea", "en linea", "parte"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// huecoParteIlegible: pregunta de parte-estado cuyo parte no
// se pudo leer. Devuelve el hueco dicho, o "" si el parte se
// leyó (haya o no haya) o la pregunta no es de parte.
func (c *Coordinador) huecoParteIlegible(ctx context.Context, minusculas string) string {
	claves := []struct {
		pregunta func(string) bool
		clave    string
		nombre   string
	}{
		{preguntaDeFotos, "fotos", "fotos"},
		{preguntaDeMultimedia, "multimedia", "multimedia"},
		{preguntaDeActualizaciones, "actualizaciones", "actualizaciones"},
		{preguntaDeCorreo, "correo", "correo"},
	}
	for _, k := range claves {
		if k.pregunta(minusculas) {
			if _, err := c.memoria.Estado(ctx, k.clave); err != nil {
				return "No pude leer el parte vigente de " + k.nombre +
					": no sé el dato y no lo invento."
			}
			return ""
		}
	}
	if preguntaDeCenso(minusculas) {
		if _, err := c.estadoDeCenso(ctx); err != nil {
			return "No pude leer el parte vigente de censo: no sé el dato y no lo invento."
		}
	}
	if preguntaDeConsumo(minusculas) {
		if _, err := c.estadoDeConsumo(ctx); err != nil {
			return "No pude leer el parte vigente de consumo: no sé el dato y no lo invento."
		}
	}
	return ""
}
