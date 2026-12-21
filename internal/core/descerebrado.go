// ============================================================
// DESCEREBRADO HONESTO — REBANADA 5 DEL PRIMITIVO
// (2026-12-14, fallo de Esequiel: quitar el motor primario
// y el secundario y ver cómo funciona Igor sin ninguno).
//
// El primitivo sabe cuántos motores hay y en qué orden se
// delega (primario primero, secundario solo si falta el
// primario: ese orden ya vive en ClienteQwen.Salud/Pensar).
// Sin ninguno, manda el reflejo declarado:
//   - parte-estado: la ficha medular se presenta tal cual,
//     como tarjeta, con fuente y fecha («mira, aquí está»);
//   - doctrina: no se disfraza un inventario de respuesta ni
//     se finge comprensión; se dice el límite;
//   - orden: no se ejecuta descerebrado; espera fallo y motor;
//   - acuse: nunca de espera fingiendo respuesta del motor
//     (clase M del banco, ver communication).
// La frase es textual de Esequiel. Reversa: binario anterior.
// ============================================================

package core

import (
	"context"
	"fmt"
	"strings"
	"time"

	"igor/internal/brain"
	"igor/internal/planner"
)

// fraseSinMotor es textual (dictado 2026-12-14): el primitivo
// no finge, pide motor.
const fraseSinMotor = "no tengo un motor, conecta un motor para poder trabajar mejor"

// motoresConExtremos es lo que el cliente Qwen sabe de sí:
// sus extremos en orden de delegación (principal, suplente).
type motoresConExtremos interface {
	Extremos() []brain.Extremo
}

// Motores devuelve los nombres de los motores configurados en
// orden de delegación: primario primero, secundario después.
// Sin cliente que los declare, lista vacía: no se inventan.
func (c *Coordinador) Motores() []string {
	cliente, ok := c.cerebro.(motoresConExtremos)
	if !ok {
		return nil
	}
	var nombres []string
	for _, ext := range cliente.Extremos() {
		if ext.Maquina != "" {
			nombres = append(nombres, ext.Maquina)
		}
	}
	return nombres
}

// HayMotor dice si algún motor responde, delegando en orden:
// Salud prueba el primario y solo si falta, el secundario.
func (c *Coordinador) HayMotor(ctx context.Context) bool {
	if c == nil || c.cerebro == nil {
		return false
	}
	_, despierto := c.cerebro.Salud(ctx)
	return despierto
}

func encabezadoDescerebrado() string {
	return "Estoy descerebrado: " + fraseSinMotor + "."
}

// presentarFichaDescerebrado presenta la tarjeta tal cual, con
// fuente y fecha del parte: dato crudo declarado, no
// comprensión fingida ni parte rejuvenecido (medias
// repasada 2026-12-15). Fecha cero: se declara sin fecha.
func presentarFichaDescerebrado(fuente, contenido string, fechaParte time.Time) string {
	fecha := "sin fecha registrada"
	if !fechaParte.IsZero() {
		fecha = "parte del " + fechaParte.Local().Format("2006-01-02 15:04 -07:00")
	}
	return fmt.Sprintf("%s\nEsto es lo que la médula sabe (%s, %s):\n%s",
		encabezadoDescerebrado(), fuente, fecha, contenido)
}

func claseIntencion(texto string) string {
	if clase, confianza, ok := brain.ClasificarIntencionMini(texto); ok && confianza >= 0.50 {
		return clase
	}
	return brain.ClasificarIntencionSombra(texto).Clase
}

// verdadSinParte es la verdad de script de cada parte cuando
// aún no hay ficha fijada: se declara, no se inventa.
func verdadSinParte(minusculas string) string {
	switch {
	case preguntaDeFotos(minusculas):
		return "Aún no hay un parte vigente de fotos: se fija cuando se procesa un inventario de la biblioteca."
	case preguntaDeMultimedia(minusculas):
		return "Aún no hay un parte vigente del multimedia de Jellyfin: se fija cuando el recolector inventaría su catálogo y se procesa."
	case preguntaDeActualizaciones(minusculas):
		return "Aún no hay un parte vigente de actualizaciones: se fija cuando la mano refresca los índices y cuenta."
	case preguntaDeCorreo(minusculas):
		return "Aún no hay un parte vigente del correo: se fija cuando la mano cuenta los buzones y se procesa."
	case preguntaDeCenso(minusculas):
		return "Aún no hay un parte vigente del censo de red: se fija cuando el recolector barre la red y se procesa."
	case preguntaDeConsumo(minusculas):
		return "Aún no hay un parte vigente del consumo de la corriente."
	}
	return ""
}

// reflejoDescerebrado intercepta solo sin motor. Con motor
// presente devuelve false y la ruta sigue como siempre.
func (c *Coordinador) reflejoDescerebrado(ctx context.Context, pet Peticion, texto, minusculas string) (string, bool) {
	if c.HayMotor(ctx) {
		return "", false
	}
	clase := claseIntencion(texto)

	// Los ojos son reflejo medular: se dice tal cual, declarado.
	if respuesta, esDeOjos := respuestaDeOjos(pet, texto, minusculas); esDeOjos {
		return presentarFichaDescerebrado("ojos", respuesta, time.Now()), true
	}
	// Manos de correo: listar y parte diario viven sin motor.
	if pideParteDiarioCorreo(minusculas) {
		if !identidadCorreoValida(pet.Quien) {
			return encabezadoDescerebrado() + "\nEl correo solo lo leen Esequiel o Muse con delegación registrada.", true
		}
		parte, err := c.ParteDiarioCorreo(ctx, "ezekiel", pet.Quien)
		if err != nil {
			return encabezadoDescerebrado() + "\nNo pude leer el correo con la mano: " + err.Error() + ". No te doy números de memoria.", true
		}
		return presentarFichaDescerebrado("mano de correo, parte diario", parte, time.Now()), true
	}
	// Revisión de la casa: el informe medular, declarado.
	if (strings.Contains(minusculas, "revisa") || strings.Contains(minusculas, "revisión") ||
		strings.Contains(minusculas, "estado de la casa") ||
		strings.Contains(minusculas, "cómo está la casa") ||
		strings.Contains(minusculas, "como esta la casa")) &&
		!pideParteDiarioCorreo(minusculas) && !preguntaDeCorreo(minusculas) {
		if c.ejecutor != nil {
			inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanRevisionCasa())
			return presentarFichaDescerebrado("revisión medular de la casa", inf.Texto(), time.Now()), true
		}
	}
	// Parte-estado y emergencia con ficha: tarjeta tal cual.
	// Doctrina y orden no reciben la tarjeta disfrazada.
	if clase != brain.IntencionPreguntaDoctrina && clase != brain.IntencionOrdenAccion {
		if fuente, contenido, fechaParte, hay := c.fichaDeParte(ctx, pet, minusculas); hay {
			return presentarFichaDescerebrado(fuente, contenido, fechaParte), true
		}
		if verdad := verdadSinParte(minusculas); verdad != "" {
			return encabezadoDescerebrado() + "\n" + verdad, true
		}
	}
	// Identidad: la ficha escrita se presenta, no se improvisa.
	if strings.Contains(minusculas, "quién eres") || strings.Contains(minusculas, "quien eres") ||
		strings.Contains(minusculas, "cómo te llamas") || strings.Contains(minusculas, "como te llamas") {
		return "Soy Igor, el mayordomo de esta casa. " + encabezadoDescerebrado() +
			" Sigo vivo por la médula y el primitivo; lo que sé de la casa te lo presento como ficha.", true
	}
	switch clase {
	case brain.IntencionOrdenAccion:
		return encabezadoDescerebrado() +
			" No ejecuto esa orden descerebrado: queda esperando un motor conectado y tu fallo.", true
	case brain.IntencionEmergencia:
		if c.log != nil {
			c.log.Aviso("descerebrado: emergencia sin motor: %s", texto)
		}
		return encabezadoDescerebrado() +
			" Dejo constancia en la bitácora, pero sin motor no puedo diagnosticar la emergencia.", true
	default:
		// Doctrina y anomalía: el límite, dicho sin teatro.
		return encabezadoDescerebrado() +
			" Sin motor no puedo responder eso ni fingir que lo comprendo.", true
	}
}
