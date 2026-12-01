// La petición entrante, ya autenticada por la API.
package communication

import "igor/internal/core"

// PeticionEntrante es lo que llega por cualquier canal (consola,
// teléfono, Muse) una vez autenticado: quién, por dónde y qué
// pide. La aprobación NO viaja aquí (R-1): vive solo en el registro
// de aprobaciones, concedida por Esequiel fuera de banda; ningún
// cliente la declara en su propia petición.
type PeticionEntrante struct {
	ID    string `json:"id"`
	Quien string `json:"quien"` // esequiel | Muse — lo fija la autenticación, no el cliente
	Canal string `json:"canal"` // consola | api | telefono
	Texto string `json:"texto"`
}

// ComoPeticion la convierte en el contexto interno de Igor.
func (p PeticionEntrante) ComoPeticion() core.Peticion {
	quien := p.Quien
	if quien != core.QuienEsequiel && quien != core.QuienMuse {
		quien = core.QuienSistema // identidad no reconocida: sin privilegios
	}
	canal := p.Canal
	if canal == "" {
		canal = "api"
	}
	return core.Peticion{
		ID: p.ID, Quien: quien, Canal: canal,
		Objetivo: p.Texto,
	}
}
