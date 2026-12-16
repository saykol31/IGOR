// El examen del primitivo: la tabla de casos contra los
// pesos vivos. Sale con código de fallo si algún caso
// falla o el primitivo no está presente: imprimir FALLA
// y salir 0 era un examen que nunca suspende (medias
// repasada 2026-12-15).
package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"igor/internal/brain"
)

type casoExamen struct {
	ev       brain.Evento
	esperada string
}

func casosExamen() []casoExamen {
	return []casoExamen{
		{brain.Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}, "normal"},
		{brain.Evento{Tipo: "correo", Origen: "poste", Texto: "Llegó un correo de Newegg"}, "correo"},
		{brain.Evento{Tipo: "disco", Origen: "recolector-disco", Texto: "El G-DRIVE llegó al 88%"}, "disco-limite"},
		{brain.Evento{Tipo: "servicio", Origen: "recolector-servicios", Texto: "La Legion no responde"}, "servicio-caido"},
		{brain.Evento{Tipo: "red", Origen: "recolector-red", Texto: "Apareció un dispositivo desconocido en la red"}, "anomalia"},
		{brain.Evento{Tipo: "motor", Origen: "failover", Texto: "Qwen principal caído"}, "motor-caido"},
		{brain.Evento{Tipo: "orden", Origen: "ventana", Texto: "¿cuántas fotos hay?"}, "medula"},
		{brain.Evento{Tipo: "sistema", Origen: "recolector", Texto: "Hay un consumo que no cuadra"}, "anomalia"},
		{brain.Evento{Tipo: "orden", Origen: "ventana", Texto: "Anota: el DVR queda con la IP fija"}, "medula"},
		{brain.Evento{Tipo: "sistema", Origen: "recolector", Texto: "zxqw plim norf tuxa belm"}, "anomalia"},
	}
}

// correrExamen pasa los casos y devuelve cuántos fallaron.
func correrExamen(casos []casoExamen, clasificar func(brain.Evento) (brain.Veredicto, bool), salida io.Writer) int {
	fallas := 0
	for _, c := range casos {
		v, ok := clasificar(c.ev)
		marca := "OK  "
		if !ok || v.Clase != c.esperada {
			marca = "FALLA"
			fallas++
		}
		fmt.Fprintf(salida, "%s %-55q -> %-15s avisa=%-5v motor=%-5v conf=%.3f (esperada %s)\n",
			marca, c.ev.Texto, v.Clase, v.Avisa, v.Motor, v.Confianza, c.esperada)
	}
	fmt.Fprintf(salida, "examen: %d de %d bien\n", len(casos)-fallas, len(casos))
	return fallas
}

func main() {
	ruta := "/Igor/primitivo/pesos.prim"
	if len(os.Args) > 1 {
		ruta = os.Args[1]
	}
	svc := brain.NuevoServicioPrimitivo(ruta)
	fmt.Println("presente:", svc.Presente(), "pesos:", ruta)
	svc.Iniciar()
	fallas := correrExamen(casosExamen(), func(ev brain.Evento) (brain.Veredicto, bool) {
		return svc.Clasificar(ev, 2*time.Second)
	}, os.Stdout)
	if !svc.Presente() {
		fallas++
		fmt.Println("FALLA el primitivo no está presente")
	}
	svc.Detener()
	if fallas > 0 {
		os.Exit(1)
	}
}
