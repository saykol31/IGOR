package main

import (
	"errors"
	"testing"
)

// Alta 22: login fallido sin flota (o sin cuenta previa) no sigue
// como si Igor estuviera en la red; con flota y cuenta, rescata.
func TestJuzgarLogin(t *testing.T) {
	var ok eventoLogin
	if rescatar, err := juzgarLogin(ok, "", 0); rescatar || err != nil {
		t.Fatalf("login limpio: rescatar=%v err=%v", rescatar, err)
	}
	malo := eventoLogin{Error: "wrong password"}
	if rescatar, err := juzgarLogin(malo, "", 1); rescatar || err == nil {
		t.Fatalf("sin flota debió fallar: rescatar=%v err=%v", rescatar, err)
	}
	if rescatar, err := juzgarLogin(malo, "casa.penabarro", 0); rescatar || err == nil {
		t.Fatalf("sin cuenta previa debió fallar: rescatar=%v err=%v", rescatar, err)
	}
	if rescatar, err := juzgarLogin(malo, "casa.penabarro", 1); !rescatar || err != nil {
		t.Fatalf("con flota y cuenta debió rescatar: rescatar=%v err=%v", rescatar, err)
	}
	ya := eventoLogin{Error: "node is already running"}
	if rescatar, err := juzgarLogin(ya, "", 1); rescatar || err != nil {
		t.Fatalf("nodo ya corriendo no es login fallido: rescatar=%v err=%v", rescatar, err)
	}
}

// Alta 23: un evento reentregado por la outbox no se dice dos
// veces en el chat, ni siquiera adelantado tras un hueco.
func TestCosturaEventoRepetidoNoSeDiceDosVeces(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos"}`))
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos"}`))
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos"}`))
	if dichos != 2 {
		t.Fatalf("cada evento debió decirse una vez: %d dichos", dichos)
	}
	if c.marca != 2 {
		t.Fatalf("marca=%d, quiero 2", c.marca)
	}
}

// Alta 23: si la entrega al chat falla, la marca no avanza ni el
// evento se confirma: la reposición lo traerá de nuevo.
func TestCosturaEntregaFallidaNoConfirma(t *testing.T) {
	intentos := 0
	c := &costuraIgor{responder: func(string) error {
		intentos++
		if intentos == 1 {
			return errors.New("chat caído")
		}
		return nil
	}, pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	if c.marca != 0 || len(c.vistos) != 0 {
		t.Fatalf("sin entrega no hay confirmación: marca=%d vistos=%v", c.marca, c.vistos)
	}
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	if intentos != 2 || c.marca != 1 {
		t.Fatalf("la reentrega debió decirse y confirmar: intentos=%d marca=%d", intentos, c.marca)
	}
}

// Alta 23: el acuse tampoco se confirma antes de entregarse ni
// se repite.
func TestCosturaAcuseFallidoYRepetido(t *testing.T) {
	intentos := 0
	c := &costuraIgor{responder: func(string) error {
		intentos++
		if intentos == 1 {
			return errors.New("chat caído")
		}
		return nil
	}, pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	acuse := []byte(`{"tipo":"acuse","id":1,"peticion_id":"p-1","titulo":"Sí, amo."}`)
	c.procesar(acuse)
	if c.marca != 0 {
		t.Fatalf("acuse sin entregar confirmado: marca=%d", c.marca)
	}
	c.procesar(acuse)
	c.procesar(acuse)
	if intentos != 2 || c.marca != 1 {
		t.Fatalf("acuse: intentos=%d marca=%d", intentos, c.marca)
	}
}
