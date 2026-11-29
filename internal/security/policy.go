// La política: qué puede Igor hacer solo y qué necesita autorización.
package security

import "time"

// Politica reúne los interruptores de la ley de la casa. Vive en
// código y en configuración, nunca en el modelo.
type Politica struct {
	// TTL de una aprobación expresa para acciones destructivas:
	// pasada esa ventana, la aprobación caduca y hay que pedirla
	// otra vez. Una aprobación no es un permiso para siempre.
	TTLDestructiva time.Duration
	// Herramientas prohibidas siempre, por nombre, aunque haya
	// aprobación: la lista negra de la casa.
	Prohibidas map[string]bool
}

// PoliticaDeLaCasa es la política con la que Igor nace.
func PoliticaDeLaCasa() Politica {
	return Politica{
		TTLDestructiva: 15 * time.Minute,
		Prohibidas:     map[string]bool{},
	}
}

// Prohibida dice si una herramienta está en la lista negra.
func (p Politica) Prohibida(nombre string) bool {
	return p.Prohibidas != nil && p.Prohibidas[nombre]
}
