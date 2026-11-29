// Los pasos de un plan y su orden.
package planner

import "igor/internal/tools"

// Paso es una llamada a una herramienta dentro de un plan, con su
// verificación declarada: ejecutar sin verificar no cierra un paso.
type Paso struct {
	Herramienta string           `json:"herramienta"`
	Argumentos  tools.Argumentos `json:"argumentos,omitempty"`
	// VerificarCon es la herramienta de lectura que comprueba el
	// efecto del paso (vacío = el propio resultado hace de prueba).
	VerificarCon  string           `json:"verificar_con,omitempty"`
	VerificarArgs tools.Argumentos `json:"verificar_args,omitempty"`
	// ClaveAccion identifica la acción concreta ante la puerta
	// (p. ej. el comando exacto de un remoto.comando).
	ClaveAccion string `json:"clave_accion,omitempty"`
	Descripcion string `json:"descripcion,omitempty"`
}

// ResultadoPaso es el desenlace de un paso: qué se hizo, qué
// devolvió la herramienta y si la verificación lo confirma.
type ResultadoPaso struct {
	Paso       Paso            `json:"paso"`
	Resultado  tools.Resultado `json:"resultado"`
	Verificado bool            `json:"verificado"`
	Error      string          `json:"error,omitempty"`
}

// Informe es el resultado completo de ejecutar un plan.
type Informe struct {
	Tarea      string          `json:"tarea"`
	Pasos      []ResultadoPaso `json:"pasos"`
	Completo   bool            `json:"completo"`
	DetenidoEn int             `json:"detenido_en,omitempty"` // paso que frenó el plan, si lo hubo
	Motivo     string          `json:"motivo,omitempty"`
}

// Texto resume el informe para el informe mayor y la conversación.
func (i Informe) Texto() string {
	s := "Plan «" + i.Tarea + "»: "
	if i.Completo {
		s += "completo, verificado paso a paso."
	} else {
		s += "detenido en el paso " + itoa(i.DetenidoEn+1) + " — " + i.Motivo
	}
	for _, rp := range i.Pasos {
		s += "\n- " + rp.Paso.Herramienta + ": " + rp.Resultado.Texto
		if rp.Error != "" {
			s += " (error: " + rp.Error + ")"
		}
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	if neg {
		return "-" + string(d)
	}
	return string(d)
}
