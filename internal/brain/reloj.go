// El reloj de la casa: la fecha y la hora que el sistema
// estampa en cada ventana. El modelo no tiene reloj — ningún
// motor lo tiene —; la hora es un hecho del sistema, como la
// identidad o la memoria, y viaja en el prompt para cualquier
// motor que se monte. Se lee en cada ensamblado: la petición
// de las 14:34 no hereda la hora de la de las 09:00.
package brain

import (
	"fmt"
	"time"
)

// diasSemana y meses nombran el calendario en español: Go no
// trae locales, y la línea de ahora se escribe para la casa.
var diasSemana = [...]string{
	"domingo", "lunes", "martes", "miércoles",
	"jueves", "viernes", "sábado",
}

var meses = [...]string{
	"enero", "febrero", "marzo", "abril", "mayo", "junio",
	"julio", "agosto", "septiembre", "octubre", "noviembre",
	"diciembre",
}

// lineaAhora es el sello: «Es jueves, 4 de diciembre de 2026
// — 14:34, hora de la casa.» La hora es la del reloj del
// sistema donde corre Igor.
func (p Presupuesto) lineaAhora() string {
	ahora := time.Now
	if p.Ahora != nil {
		ahora = p.Ahora
	}
	t := ahora()
	return fmt.Sprintf("Es %s, %d de %s de %d — %02d:%02d, hora de la casa.",
		diasSemana[t.Weekday()], t.Day(), meses[t.Month()-1],
		t.Year(), t.Hour(), t.Minute())
}
