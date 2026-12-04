package communication

import (
	"testing"
	"time"
)

// El adaptador de trabajos publica el estado como evento del
// difusor: con la frase de la sección del estado si el banco la
// tiene, y con la palabra del estado si no — el estado se dice
// igual, y el evento lleva el ID de la tarea y su título.
func TestAvisadorDeTrabajosPublicaElEstado(t *testing.T) {
	d := NuevoDifusor()
	canal := d.Suscribir()
	defer d.Desuscribir(canal)
	a := NuevoAvisadorDeTrabajos(d, nil)
	a.AvisarTrabajo(42, "Revisar la casa", "cumplido")
	ev := <-canal
	if ev.Tipo != "trabajo" || ev.TrabajoID != 42 || ev.Detalle != "Revisar la casa" {
		t.Fatalf("el evento = %+v; quiero tipo trabajo, tarea 42 y su título", ev)
	}
	if ev.Titulo != "Cumplido" {
		t.Fatalf("sin banco, el título = %q; quiero la palabra del estado", ev.Titulo)
	}

	banco := CargarBancoAcuses(escribirBanco(t, "[entrega]\nServido y comprobado. [R]\n"))
	a = NuevoAvisadorDeTrabajos(d, banco)
	a.AvisarTrabajo(43, "Otra tarea", "cumplido")
	ev = <-canal
	if ev.Titulo != "Servido y comprobado." {
		t.Fatalf("con banco, el título = %q; quiero la frase de [entrega]", ev.Titulo)
	}
}

// La banda horaria manda en el sorteo: un saludo acotado a la
// mañana no sale de noche, y sí sale a su hora. La banda que
// cruza la medianoche cubre los dos lados.
func TestBancoAcusesBandaHoraria(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, `[recibo]
Buenos días, señor. [h:5-12] [L]
A sus órdenes. [R]
Buenas noches, señor. [h:20-5] [L]
`))
	if b == nil {
		t.Fatal("el banco de prueba debe cargar")
	}
	b.ahora = func() time.Time { return time.Date(2026, 1, 1, 0, 30, 0, 0, time.Local) }
	for i := 0; i < 200; i++ {
		if frase := b.Decir("recibo"); frase == "Buenos días, señor." {
			t.Fatal("a las 00:30 salió el saludo de la mañana")
		}
	}
	vioNoche := false
	for i := 0; i < 200 && !vioNoche; i++ {
		vioNoche = b.Decir("recibo") == "Buenas noches, señor."
	}
	if !vioNoche {
		t.Fatal("a las 00:30 el saludo de la noche (banda 20-5) debe poder salir")
	}
	b.ahora = func() time.Time { return time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local) }
	vioDia := false
	for i := 0; i < 200; i++ {
		frase := b.Decir("recibo")
		if frase == "Buenas noches, señor." {
			t.Fatal("a las 09:00 salió el saludo de la noche")
		}
		vioDia = vioDia || frase == "Buenos días, señor."
	}
	if !vioDia {
		t.Fatal("a las 09:00 el saludo de la mañana debe poder salir")
	}
}
