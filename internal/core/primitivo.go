// El cerebro primitivo en el tronco: la formación reticular
// es su única puerta (rebanada 4, §6 de la especificación).
package core

import (
	"igor/internal/brain"
)

// ClaseRespaldoMedula nombra el veredicto de respaldo:
// cuando el primitivo no responde — ausente, sin iniciar,
// detenido o fuera de plazo — la reticular no se bloquea
// ni se traga el acontecimiento: aplica la regla de la
// médula y sigue.
const ClaseRespaldoMedula = "respaldo-medula"

// VeredictoRespaldoMedula es el veredicto de respaldo de
// la médula: se avisa (nada se pierde en silencio) y no se
// despierta a Qwen por una duda — el motor no se molesta
// con un «quizá».
var VeredictoRespaldoMedula = brain.Veredicto{
	Clase: ClaseRespaldoMedula,
	Avisa: true,
	Motor: false,
}

// FijarPrimitivo conecta el servicio del primitivo al
// coordinador. Lo construye el arranque, que es quien lee
// el entorno (IGOR_PRIMITIVO_PESOS), como el brazo SSH.
func (c *Coordinador) FijarPrimitivo(s *brain.ServicioPrimitivo) {
	c.primitivo = s
}

// Primitivo devuelve el servicio conectado (o nil).
func (c *Coordinador) Primitivo() *brain.ServicioPrimitivo {
	return c.primitivo
}

// EstadoPrimitivo declara la presencia del primitivo por
// propiocepción: «presente» o «ausente». Un primitivo
// ausente es un estado con nombre, no un error silencioso
// (§5): la casa sigue por médula y lo dice.
func (c *Coordinador) EstadoPrimitivo() string {
	if c.primitivo != nil && c.primitivo.Presente() {
		return "presente"
	}
	return "ausente"
}

// ClasificarEvento pide un veredicto por la formación
// reticular: si el primitivo responde dentro del plazo,
// su veredicto manda; si no responde, el veredicto es el
// respaldo de la médula. El tronco nunca espera más del
// plazo ni pierde el acontecimiento.
func (c *Coordinador) ClasificarEvento(ev brain.Evento) brain.Veredicto {
	if c.primitivo != nil {
		if v, ok := c.primitivo.Clasificar(ev, brain.PlazoPrimitivo); ok {
			return v
		}
	}
	return VeredictoRespaldoMedula
}

// DetenerPrimitivo cierra la puerta del primitivo, si la
// hay: lo llama el apagado ordenado de Igor.
func (c *Coordinador) DetenerPrimitivo() {
	if c.primitivo != nil {
		c.primitivo.Detener()
	}
}
