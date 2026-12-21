package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"igor/internal/tools/remote"
)

// La costura de marcar leído (fallo 2026-12-15): la orden
// «marca todos los correos como leidos» caía al motor, que
// inventó que excedía su gobierno. La mano
// remoto.correo_marcar existía; faltaba la ruta medular:
// preparar lote nombrado (≤50, smart-tag fuera), pedir la
// aprobación de Esequiel en el mismo canal y solo entonces
// ejecutar y verificar. Sin aprobación no se marca nada.

const clavePropuestaMarcarCorreo = "propuesta-marcar-correo"

const caducidadPropuestaMarcar = 30 * time.Minute
const topeLoteMarcar = 50

type propuestaMarcarCorreo struct {
	Lote      string `json:"lote"`
	Buzon     string `json:"buzon"`
	UIDs      []int  `json:"uids"`
	Excluidos int    `json:"excluidos_smart_tag"`
	Restantes int    `json:"restantes"`
	Canal     string `json:"canal"`
	Fecha     string `json:"fecha"`
}

// pideMarcarCorreo reconoce la orden de marcar leído, no
// una pregunta sobre marcar ni una nota dictada.
func pideMarcarCorreo(minusculas string) bool {
	if !contienePalabra(minusculas, "marca", "marcar", "marques", "márcalos", "marcalos") {
		return false
	}
	if !contienePalabra(minusculas, "leído", "leido", "leídos", "leidos", "leída", "leida") {
		return false
	}
	return contienePalabra(minusculas, "correo", "correos", "buzón", "buzon", "todos", "todas")
}

func esSmartTag(dominio string) bool {
	return dominio == "smart-tag.net" || strings.HasSuffix(dominio, ".smart-tag.net")
}

// rutaMarcarCorreo se queda con la orden y con la
// aprobación/descarte de la propuesta viva. Devuelve la
// respuesta y si la ruta atendió el texto.
func (c *Coordinador) rutaMarcarCorreo(ctx context.Context, pet Peticion, minusculas string) (string, bool) {
	limpio := strings.Trim(minusculas, " .!¡")
	// Sinónimos exactos de aprobación (fallo de Esequiel
	// 2026-12-16, tras decir «Aprobar» y que la puerta lo
	// dejara caer al motor): mensaje entero, nada más.
	// Solo aprueban con propuesta viva en este canal —
	// resolverPropuestaMarcar devuelve no-atendido sin
	// propuesta, y rechaza otro canal o caducada.
	apruebo := limpio == "apruebo" || limpio == "aprobar" ||
		limpio == "aprobado" || limpio == "hazlo" ||
		limpio == "sí" || limpio == "si" || limpio == "bien" ||
		limpio == "apruebo el lote" || limpio == "sí, marca" ||
		limpio == "si, marca" || limpio == "ejecuta el lote"
	descarta := limpio == "no marques" || limpio == "descarta el lote"
	if apruebo || descarta {
		// «sí»/«bien»/«hazlo» son genéricos: si la
		// propuesta de nota viva en este canal es más
		// reciente que el lote, el genérico confirma la
		// nota, no el correo. Los inequívocos
		// (apruebo/aprobar/aprobado) siempre son del lote.
		if limpio == "sí" || limpio == "si" || limpio == "bien" || limpio == "hazlo" {
			if c.notaMasRecienteQueLote(ctx, pet.Canal) {
				return "", false
			}
		}
		return c.resolverPropuestaMarcar(ctx, pet, apruebo)
	}
	if !pideMarcarCorreo(minusculas) {
		return "", false
	}
	if pet.Quien != QuienEsequiel {
		return "Marcar correos como leídos se prepara solo por orden de Esequiel y se ejecuta solo con su aprobación.", true
	}
	lista, err := c.ListarCorreoManos(ctx, "ezekiel", 1001, pet.Quien)
	if err != nil {
		return "No pude leer el correo con la mano: " + err.Error() + ". No preparo lote de memoria.", true
	}
	soloHoy := contienePalabra(minusculas, "hoy")
	ahora := time.Now().In(zonaCasa())
	var uids []int
	excluidos, restantes := 0, 0
	for _, correo := range lista {
		if correo.Leido || (soloHoy && !correoEsDeHoy(correo.Fecha, ahora)) {
			continue
		}
		if esSmartTag(correo.Dominio) {
			excluidos++
			continue
		}
		if len(uids) >= topeLoteMarcar {
			restantes++
			continue
		}
		uids = append(uids, correo.UID)
	}
	if len(uids) == 0 {
		return fmt.Sprintf("No hay correos sin leer para marcar (%d de smart-tag intocables excluidos). No marco nada.", excluidos), true
	}
	propuesta := propuestaMarcarCorreo{
		Lote:      "lote-marcar-" + ahora.Format("20060102-150405"),
		Buzon:     "ezekiel",
		UIDs:      uids,
		Excluidos: excluidos,
		Restantes: restantes,
		Canal:     pet.Canal,
		Fecha:     time.Now().UTC().Format(time.RFC3339),
	}
	datos, err := json.Marshal(propuesta)
	if err != nil {
		return "No pude preparar el lote: " + err.Error(), true
	}
	if err := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, string(datos)); err != nil {
		return "No pude guardar la propuesta del lote: " + err.Error() + ". No marco nada.", true
	}
	alcance := "sin leer"
	if soloHoy {
		alcance = "de hoy sin leer"
	}
	extra := ""
	if restantes > 0 {
		extra = fmt.Sprintf(" Quedan %d más fuera del lote (tope %d); se preparan en otro lote si lo ordenas.", restantes, topeLoteMarcar)
	}
	return fmt.Sprintf("Preparo el lote %s: %d correos %s de ezekiel, uids %v. "+
		"Excluidos %d de smart-tag.net, intocables.%s "+
		"No he marcado nada. Di «apruebo» (o aprobar, aprobado, hazlo, sí, bien) en este canal para ejecutar y verificar, o «no marques» para descartarlo.",
		propuesta.Lote, len(uids), alcance, uids, excluidos, extra), true
}

// notaMasRecienteQueLote dice si hay propuesta de nota viva
// en el canal y más reciente que el lote de marcar: en ese
// caso un «sí»/«bien»/«hazlo» es de la nota.
func (c *Coordinador) notaMasRecienteQueLote(ctx context.Context, canal string) bool {
	guardadaNota, err := c.memoria.Estado(ctx, clavePropuestaNota)
	if err != nil || guardadaNota == "" {
		return false
	}
	var nota propuestaNota
	if err := json.Unmarshal([]byte(guardadaNota), &nota); err != nil || nota.Hecho == "" || nota.Canal != canal {
		return false
	}
	fechaNota, err := time.Parse(time.RFC3339, nota.Fecha)
	if err != nil || time.Since(fechaNota) > caducidadPropuestaNota || fechaNota.After(time.Now()) {
		return false
	}
	guardadaLote, err := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if err != nil || guardadaLote == "" {
		return true
	}
	var lote propuestaMarcarCorreo
	if err := json.Unmarshal([]byte(guardadaLote), &lote); err != nil {
		return true
	}
	fechaLote, err := time.Parse(time.RFC3339, lote.Fecha)
	if err != nil {
		return true
	}
	return !fechaNota.Before(fechaLote)
}

func (c *Coordinador) resolverPropuestaMarcar(ctx context.Context, pet Peticion, apruebo bool) (string, bool) {
	guardada, err := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
	if err != nil || guardada == "" {
		return "", false // sin propuesta viva, el texto no es de esta ruta
	}
	var propuesta propuestaMarcarCorreo
	if err := json.Unmarshal([]byte(guardada), &propuesta); err != nil || len(propuesta.UIDs) == 0 {
		_ = c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, "")
		return "La propuesta de marcar estaba ilegible; la descarto y no marco nada. Repite la orden si sigue valiendo.", true
	}
	if propuesta.Canal != pet.Canal {
		return "Esa propuesta de marcar se aprueba en el canal donde se preparó. No marco nada desde aquí.", true
	}
	fecha, errFecha := time.Parse(time.RFC3339, propuesta.Fecha)
	if errFecha != nil || time.Since(fecha) > caducidadPropuestaMarcar || fecha.After(time.Now()) {
		_ = c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, "")
		return "La propuesta de marcar caducó; no marco nada. Repite la orden si sigue valiendo.", true
	}
	if !apruebo {
		_ = c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, "")
		return fmt.Sprintf("Descartado el lote %s; no marqué nada.", propuesta.Lote), true
	}
	if pet.Quien != QuienEsequiel {
		return "Solo Esequiel aprueba marcar correos. No marco nada.", true
	}
	// Una aprobación, una ejecución: la propuesta se consume
	// antes de tocar el buzón. Si ni consumir se puede, se
	// aborta sin ejecutar: aprobar dos veces el mismo lote
	// sería peor que no marcar.
	if err := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, ""); err != nil {
		return fmt.Sprintf("No pude consumir la propuesta del lote %s (%s); no marco nada. Repite «apruebo» si sigue valiendo.",
			propuesta.Lote, err.Error()), true
	}
	autorizacion := fmt.Sprintf("aprobación de Esequiel en canal %s para el lote %s (%d uids, smart-tag excluido)",
		pet.Canal, propuesta.Lote, len(propuesta.UIDs))
	marcados, err := c.MarcarLeidoManos(ctx, propuesta.Buzon, propuesta.UIDs, pet.Quien, autorizacion)
	if err != nil {
		if errors.Is(err, remote.ErrCorreoSinEfecto) {
			// Fallo antes del verbo: el buzón no se tocó y
			// la aprobación no se quema. Se restaura la
			// propuesta exacta (misma fecha, la caducidad
			// no se renueva) solo si el estado sigue vacío:
			// si otra propuesta ocupó el sitio, no se pisa.
			actual, errEstado := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
			if errEstado == nil && actual == "" {
				if errRestaurar := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, guardada); errRestaurar == nil {
					return fmt.Sprintf("No se marcó nada del lote %s: %s. La propuesta sigue viva tal cual; di «apruebo» de nuevo para reintentarlo o «no marques» para descartarla.",
						propuesta.Lote, err.Error()), true
				}
			}
			return fmt.Sprintf("No se marcó nada del lote %s: %s. No pude restaurar la propuesta; repite la orden si quieres reintentarlo.",
				propuesta.Lote, err.Error()), true
		}
		return fmt.Sprintf("El lote %s no se marcó: %s. La propuesta quedó consumida; repite la orden si quieres reintentarlo.",
			propuesta.Lote, err.Error()), true
	}
	for _, correo := range marcados {
		if !correo.Leido {
			return fmt.Sprintf("Marqué el lote %s pero la verificación no cerró: uid %d sigue sin leer.", propuesta.Lote, correo.UID), true
		}
	}
	if len(marcados) != len(propuesta.UIDs) {
		return fmt.Sprintf("Marqué el lote %s pero la verificación contó %d de %d.", propuesta.Lote, len(marcados), len(propuesta.UIDs)), true
	}
	return fmt.Sprintf("Marcados leídos %d correos del lote %s y verificado con la mano (\\Seen en los %d). Smart-tag quedó fuera.",
		len(marcados), propuesta.Lote, len(marcados)), true
}
