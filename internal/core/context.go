// Contexto de la petición en curso: quién pide, por qué canal, con qué permiso.
package core

import "igor/internal/contrato"

// La petición y sus identidades viven en el contrato compartido;
// aquí quedan sus nombres de siempre dentro de core.
type Peticion = contrato.Peticion

const (
	QuienEsequiel = contrato.QuienEsequiel
	QuienMuse     = contrato.QuienMuse
	QuienSistema  = contrato.QuienSistema
)
