// ============================================================
// ACUSES POR INTENCIÓN — REBANADA 4 DEL PRIMITIVO
// (2026-12-14, fallo de Esequiel: «corta la rebanada cuatro,
// acuses»).
//
// El acuse es del MiniMind, la respuesta es del motor. Antes
// el carril 1 decía siempre una frase genérica de [recibo];
// ahora el mini clasifica la intención (rebanada 2) y escoge
// la sección del banco ampliado (banco_acuses_minimind,
// 18 clases nacidas de las 3.103 preguntas) que coordina con
// lo preguntado. Sale al instante, sin modelo, mientras el
// motor compone por el carril 2.
//
// Cercas del banco:
//   - Coherencia obligatoria: «¿cuántos correos tengo?»
//     nunca recibe «ya lo traje».
//   - Acuse no es autorización: la orden sin fallo claro
//     acusa espera de fallo, nunca promete ejecución.
//   - El acuse no adelanta el dato respuesta.
//   - Sin sección en el banco, respaldo [recibo] de siempre.
// Reversa: binario anterior y acuses_igor.txt respaldado.
// ============================================================

package communication

import (
	"igor/internal/utilidades"
	"strings"
	"unicode"

	"igor/internal/brain"
)

// serviciosAcuse: nombres que pueden entrar en la variable
// {servicio} de una frase del banco.
var serviciosAcuse = []struct{ clave, nombre string }{
	{"jellyfin", "Jellyfin"},
	{"immich", "Immich"},
	{"qbittorrent", "qBittorrent"},
	{"gluetun", "Gluetun"},
	{"tailscale", "Tailscale"},
	{"wireguard", "WireGuard"},
	{"samba", "Samba"},
	{"docker", "Docker"},
	{"legion", "la Legion"},
	{"msi", "la MSI"},
	{"correo", "el correo"},
	{"contador", "el contador"},
}

func servicioDeAcuse(minusculas string) string {
	for _, s := range serviciosAcuse {
		if contienePalabra(minusculas, s.clave) {
			return s.nombre
		}
	}
	return ""
}

// contienePalabra busca la palabra o frase completa, no la
// subcadena incrustada en otra palabra (bajas familia 2,
// 2026-12-15): «cuidado» no nombra el uid que lleva dentro
// ni un msi incrustado nombra la MSI. La puntuación pegada
// («la msi,») sigue contando como frontera.
func contienePalabra(texto string, palabras ...string) bool {
	runas := []rune(texto)
	for _, palabra := range palabras {
		aguja := []rune(palabra)
		for i := 0; i+len(aguja) <= len(runas); i++ {
			if string(runas[i:i+len(aguja)]) != palabra {
				continue
			}
			antes := i == 0 || !unicode.IsLetter(runas[i-1]) && !unicode.IsDigit(runas[i-1])
			despues := i+len(aguja) == len(runas) ||
				!unicode.IsLetter(runas[i+len(aguja)]) && !unicode.IsDigit(runas[i+len(aguja)])
			if antes && despues {
				return true
			}
		}
	}
	return false
}

// seccionAcuse escoge la sección del banco acorde a la
// intención clasificada por el mini y al tema nombrado.
// La intención manda; el tema afina dentro de ella.
func seccionAcuse(texto string) string {
	minusculas := strings.ToLower(texto)
	clase, confianza, hayMini := brain.ClasificarIntencionMini(texto)
	if !hayMini || confianza < 0.50 {
		// Sin mini seguro, reglas de la sombra como respaldo.
		clase = brain.ClasificarIntencionSombra(texto).Clase
	}

	// Temas con clase propia en el banco ampliado: afinan
	// cualquier intención que no sea orden ni emergencia.
	tema := ""
	switch {
	case utilidades.ContieneAlguno(minusculas, "phishing", "remitente", "dominio del correo"):
		tema = "acuse-correo"
	case utilidades.ContieneAlguno(minusculas, "correo", "correos", "buzón", "buzon"):
		tema = "acuse-correo"
	case utilidades.ContieneAlguno(minusculas, "contador", "electricidad", "consumo", "kwh", "corriente"):
		tema = "acuse-contador"
	case utilidades.ContieneAlguno(minusculas, "túnel", "tunel", "tailscale", "wireguard", "gluetun", "wi-fi", "wifi"):
		tema = "acuse-red"
	case contienePalabra(minusculas, "permiso", "permisos", "acceso", "accesos", "uid", "gid", "acl"):
		tema = "acuse-permisos"
	case utilidades.ContieneAlguno(minusculas, "vulnerab", "actualiz", "seguridad", "exposición", "exposicion"):
		tema = "acuse-seguridad"
	case utilidades.ContieneAlguno(minusculas, "parte diario", "resumen del día", "resumen del dia", "parte de hoy"):
		tema = "acuse-parte"
	}

	switch clase {
	case brain.IntencionEmergencia:
		return "acuse-emergencia"
	case brain.IntencionOrdenAccion:
		// Acuse no es autorización: solo con fallo dicho
		// en la propia orden se acusa ejecución. La
		// negación manda (bajas familia 2): «no autorizo»
		// lleva autorizo dentro y no es fallo.
		negado := utilidades.ContieneAlguno(minusculas,
			"no autorizo", "no lo autorizo", "nunca autorizo",
			"no está autorizado", "no esta autorizado",
			"no autorizado", "no autorizada",
			"desautorizo", "desautorizado",
			"no tienes mi fallo", "sin mi fallo",
			"no aprobado por mí", "no aprobado por mi")
		fallo := contienePalabra(minusculas, "autorizo", "autorizado", "autorizada") ||
			utilidades.ContieneAlguno(minusculas, "con mi fallo", "tienes mi fallo", "aprobado por mí", "aprobado por mi")
		if fallo && !negado {
			return "acuse-orden-fallo"
		}
		return "acuse-espera-fallo"
	case brain.IntencionPreguntaDoctrina:
		if tema == "acuse-permisos" || tema == "acuse-seguridad" {
			return tema
		}
		if utilidades.ContieneAlguno(minusculas, "diagnóstico", "diagnostico", "por qué falla", "por que falla", "qué pasó", "que paso", "causa") {
			return "acuse-diagnostico"
		}
		return "acuse-doctrina"
	case brain.IntencionParteEstado:
		if tema != "" {
			return tema
		}
		if utilidades.ContieneAlguno(minusculas, "cuántos", "cuantos", "cuántas", "cuantas", "cuánto", "cuanto") {
			return "acuse-conteo"
		}
		if utilidades.ContieneAlguno(minusculas, "quedó", "quedo", "terminó", "termino", "verifica", "comprueba el resultado") {
			return "acuse-verificacion"
		}
		return "acuse-estado"
	default: // anomalía / duda
		if tema != "" {
			return tema
		}
		return "acuse-general"
	}
}

// acusePara devuelve la frase de acuse acorde a la petición
// y la sección de donde salió (para el registro del evento).
// Banco nil o sección vacía: respaldo [recibo]; sin banco,
// cadena vacía y el patrón sigue como si no existiera.
func (e *Enrutador) acusePara(texto string) (frase, seccion string) {
	seccion = seccionAcuse(texto)
	servicio := servicioDeAcuse(strings.ToLower(texto))
	if frase = e.banco.DecirCon(seccion, servicio); frase != "" {
		return frase, seccion
	}
	return e.banco.Decir("recibo"), "recibo"
}

// acuseSinMotor es la clase M del banco: sin motor no hay
// acuse de espera. Sin sección en el banco, la frase textual
// de Esequiel sale igual: pedir motor es función primitiva.
func (e *Enrutador) acuseSinMotor() (frase, seccion string) {
	if e.banco != nil {
		if frase = e.banco.Decir("acuse-sin-motor"); frase != "" {
			return frase, "acuse-sin-motor"
		}
	}
	return "No tengo un motor, conecta un motor para poder trabajar mejor.", "acuse-sin-motor"
}
