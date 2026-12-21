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
// preparar la propuesta, pedir la aprobación de Esequiel
// en el mismo canal y solo entonces ejecutar y verificar.
// Sin aprobación no se marca nada.
//
// Fallo de Esequiel, 2026-12-20: la ley de smart-tag
// intocable queda derogada — se incluye como cualquier
// remitente — y los lotes se encadenan bajo una sola
// aprobación: la propuesta nombra TODOS los sin leer y un
// solo «apruebo» ejecuta en tandas internas de 50 (el tope
// de la mano) verificadas hasta terminar.

const clavePropuestaMarcarCorreo = "propuesta-marcar-correo"

const caducidadPropuestaMarcar = 30 * time.Minute
const topeLoteMarcar = 50

type propuestaMarcarCorreo struct {
	Lote  string `json:"lote"`
	Buzon string `json:"buzon"`
	UIDs  []int  `json:"uids"`
	Canal string `json:"canal"`
	Fecha string `json:"fecha"`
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
	for _, correo := range lista {
		if correo.Leido || (soloHoy && !correoEsDeHoy(correo.Fecha, ahora)) {
			continue
		}
		uids = append(uids, correo.UID)
	}
	if len(uids) == 0 {
		return "No hay correos sin leer para marcar. No marco nada.", true
	}
	propuesta := propuestaMarcarCorreo{
		Lote:  "lote-marcar-" + ahora.Format("20060102-150405"),
		Buzon: "ezekiel",
		UIDs:  uids,
		Canal: pet.Canal,
		Fecha: time.Now().UTC().Format(time.RFC3339),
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
	// Sin uids ni nombre interno del lote en lo dicho
	// (fallos de Esequiel, 2026-12-20): quedan guardados
	// dentro; los sinónimos de aprobación (aprobar,
	// aprobado, hazlo, sí, bien) también son consumo
	// interno —Igor entiende cómo habla él— y no se
	// recitan entre paréntesis: se dice solo «apruebo».
	// en la propuesta interna; a Esequiel se le dice el
	// conteo, sin header de máquina. Smart-tag va incluido
	// (ley derogada ese día) y se dice, para que conste.
	return fmt.Sprintf("Preparo %d correos %s para marcar como leídos, incluidos los de smart-tag.net. "+
		"No he marcado nada. Di «apruebo» en este canal para ejecutar y verificar, o «no marques» para descartarlo.",
		len(uids), alcance), true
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
		return "Descartado; no marqué nada.", true
	}
	if pet.Quien != QuienEsequiel {
		return "Solo Esequiel aprueba marcar correos. No marco nada.", true
	}
	// Una aprobación, una ejecución: la propuesta se consume
	// antes de tocar el buzón. Si ni consumir se puede, se
	// aborta sin ejecutar: aprobar dos veces el mismo lote
	// sería peor que no marcar.
	if err := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, ""); err != nil {
		return fmt.Sprintf("No pude consumir la propuesta (%s); no marco nada. Repite «apruebo» si sigue valiendo.",
			err.Error()), true
	}
	// Encadenado (fallo 2026-12-20): una sola aprobación
	// ejecuta todas las tandas internas de 50, cada una
	// verificada por la mano, hasta terminar. Si una tanda
	// falla a mitad, se declara el parcial exacto.
	total := len(propuesta.UIDs)
	marcadosTotal := 0
	for inicio := 0; inicio < total; inicio += topeLoteMarcar {
		fin := inicio + topeLoteMarcar
		if fin > total {
			fin = total
		}
		tanda := propuesta.UIDs[inicio:fin]
		autorizacion := fmt.Sprintf("aprobación de Esequiel en canal %s para el lote %s (%d correos, tanda %d-%d, smart-tag incluido)",
			pet.Canal, propuesta.Lote, total, inicio+1, fin)
		marcados, err := c.MarcarLeidoManos(ctx, propuesta.Buzon, tanda, pet.Quien, autorizacion)
		if err != nil {
			if marcadosTotal == 0 && errors.Is(err, remote.ErrCorreoSinEfecto) {
				// Fallo antes del verbo en la primera tanda:
				// el buzón no se tocó y la aprobación no se
				// quema. Se restaura la propuesta exacta
				// (misma fecha, la caducidad no se renueva)
				// solo si el estado sigue vacío: si otra
				// propuesta ocupó el sitio, no se pisa.
				actual, errEstado := c.memoria.Estado(ctx, clavePropuestaMarcarCorreo)
				if errEstado == nil && actual == "" {
					if errRestaurar := c.memoria.FijarEstado(ctx, clavePropuestaMarcarCorreo, guardada); errRestaurar == nil {
						return fmt.Sprintf("No se marcó nada: %s. La propuesta sigue viva tal cual; di «apruebo» de nuevo para reintentarlo o «no marques» para descartarla.",
							err.Error()), true
					}
				}
				return fmt.Sprintf("No se marcó nada: %s. No pude restaurar la propuesta; repite la orden si quieres reintentarlo.",
					err.Error()), true
			}
			if marcadosTotal > 0 {
				return fmt.Sprintf("Marqué %d de %d correos y verificado; la tanda siguiente falló: %s. La propuesta quedó consumida; repite la orden si quieres marcar el resto.",
					marcadosTotal, total, err.Error()), true
			}
			return fmt.Sprintf("No se marcó: %s. La propuesta quedó consumida; repite la orden si quieres reintentarlo.",
				err.Error()), true
		}
		for _, correo := range marcados {
			if !correo.Leido {
				return fmt.Sprintf("Marqué %d de %d, pero la verificación no cerró: el correo de %s, asunto %q, sigue sin leer.",
					marcadosTotal, total, correo.De, correo.Asunto), true
			}
		}
		if len(marcados) != len(tanda) {
			return fmt.Sprintf("Marqué %d de %d, pero la verificación contó %d de %d en una tanda.",
				marcadosTotal, total, len(marcados), len(tanda)), true
		}
		marcadosTotal += len(marcados)
	}
	return fmt.Sprintf("Marcados leídos %d correos y verificado.", marcadosTotal), true
}
