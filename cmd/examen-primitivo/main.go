package main

import (
	"fmt"
	"os"
	"time"

	"igor/internal/brain"
)

func main() {
	ruta := "/Igor/primitivo/pesos.prim"
	if len(os.Args) > 1 {
		ruta = os.Args[1]
	}
	svc := brain.NuevoServicioPrimitivo(ruta)
	fmt.Println("presente:", svc.Presente(), "pesos:", ruta)
	svc.Iniciar()
	defer svc.Detener()

	casos := []struct {
		ev       brain.Evento
		esperada string
	}{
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
	for _, c := range casos {
		v, ok := svc.Clasificar(c.ev, 2*time.Second)
		marca := "OK  "
		if !ok || v.Clase != c.esperada {
			marca = "FALLA"
		}
		fmt.Printf("%s %-55q -> %-15s avisa=%-5v motor=%-5v conf=%.3f (esperada %s)\n",
			marca, c.ev.Texto, v.Clase, v.Avisa, v.Motor, v.Confianza, c.esperada)
	}
}
