// Definición de una vigilia programada.
package scheduler

import "time"

// Vigilia es una revisión periódica con nombre y periodo. Cada
// vigilia nace de una necesidad, no de un catálogo: la corta mira
// la casa cada cinco días; la larga, una vez al mes.
type Vigilia struct {
	Nombre  string        `json:"nombre"`
	Periodo time.Duration `json:"-"`
	// TituloTrabajo es el título del plan que la vigilia encola
	// (los planes cerrados se resuelven por título).
	TituloTrabajo string `json:"titulo_trabajo"`
}

// VigiliasDeLaCasa son las vigilias con las que Igor nace.
func VigiliasDeLaCasa() []Vigilia {
	return []Vigilia{
		{Nombre: "revision-corta", Periodo: 5 * 24 * time.Hour, TituloTrabajo: "Revisión de la casa"},
		{Nombre: "revision-larga", Periodo: 30 * 24 * time.Hour, TituloTrabajo: "Revisión de la casa"},
	}
}
