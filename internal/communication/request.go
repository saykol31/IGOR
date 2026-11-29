// La petición entrante, ya autenticada por la API.
package communication

import "igor/internal/core"

// PeticionEntrante es lo que llega por cualquier canal (consola,
// teléfono, Muse) una vez autenticado: quién, por dónde y qué pide.
type PeticionEntrante struct {
	ID       string `json:"id"`
	Quien    string `json:"quien"` // esequiel | Muse
	Canal    string `json:"canal"` // consola | api | telefono
	Texto    string `json:"texto"`
	Aprobada bool   `json:"aprobada"` // trae la aprobación de Esequiel para ejecutar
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
		Objetivo: p.Texto, ConAprobacion: p.Aprobada,
	}
}
