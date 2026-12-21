package contador

// La proyección por ritmo y su ajuste (fallo de Esequiel
// 2026-12-20): Igor debe saber a cuánto cierra el ciclo
// si el ritmo sigue, y avisar solo con la cantidad diaria
// que hay que bajar o subir. Umbrales suyos: sobre 1.100
// kWh proyectados hay que bajar; bajo 1.050 hay que subir;
// entre los dos, silencio. La proyección es la media del
// ciclo por los días de la ventana — no la mezclada con el
// homólogo histórico del núcleo, que el 2026-12-20 decía
// 921 kWh con un ritmo real de 36,59 kWh/día (1.097,62).
const (
	TechoProyeccion = 1100.0
	PisoProyeccion  = 1050.0
)

// ajusteDeProyeccion dice la dirección y la cantidad
// diaria: el exceso o el faltante contra el umbral,
// repartido entre los días que quedan para actuar. El
// ritmo resultante es la media que hay que llevar desde
// hoy para cerrar en el umbral. Sin días restantes no hay
// cantidad diaria que repartir (cantidad 0).
func ajusteDeProyeccion(proyeccion, media float64, restantes int) (direccion string, cantidad, ritmo float64) {
	switch {
	case proyeccion > TechoProyeccion:
		direccion = "bajar"
		if restantes > 0 {
			cantidad = (proyeccion - TechoProyeccion) / float64(restantes)
		}
		ritmo = media - cantidad
	case proyeccion < PisoProyeccion:
		direccion = "subir"
		if restantes > 0 {
			cantidad = (PisoProyeccion - proyeccion) / float64(restantes)
		}
		ritmo = media + cantidad
	}
	return direccion, cantidad, ritmo
}
