package main

import (
	"fmt"
	"testing"
	"time"
)

// Inundación 2026-12-16: un acuse viejo sin peticion_id se
// decía porque había cualquier petición en vuelo.
func TestAcuseSinPeticionIDNoSeDiceAunqueHayaVuelo(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte("{\"tipo\":\"acuse\",\"id\":1,\"titulo\":\"viejo\"}"))
	if dichos != 0 {
		t.Fatalf("acuse sin peticion_id dicho %d veces", dichos)
	}
	if c.marca != 1 {
		t.Fatalf("marca=%d, quiero 1: callar no frena la marca", c.marca)
	}
}

// Un acuse repuesto no se dice ni con peticion_id exacto: ya
// no acusa nada en el chat, solo avanza la marca.
func TestAcuseRepuestoNoSeDiceNiConIDExacto(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) error { dichos++; return nil },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte("{\"tipo\":\"acuse\",\"id\":1,\"peticion_id\":\"p-1\",\"repuesto\":true,\"titulo\":\"viejo\"}"))
	if dichos != 0 || c.marca != 1 {
		t.Fatalf("dichos=%d marca=%d, quiero 0 y 1", dichos, c.marca)
	}
}

// La reposición drena sin inundar: una alerta informativa
// vieja se registra en silencio; una reciente y el parte de
// las 8:30 sí llegan aunque vengan repuestos.
func TestReposicionNoInundaPeroNoPierdeLoQueLlama(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) error { dichos = append(dichos, s); return nil },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	vieja := time.Now().Add(-48 * time.Hour).Format(time.RFC3339Nano)
	reciente := time.Now().Add(-time.Minute).Format(time.RFC3339Nano)
	c.procesar([]byte(fmt.Sprintf("{\"tipo\":\"alerta\",\"id\":1,\"repuesto\":true,\"titulo\":\"Correo contado\",\"cuando\":%q}", vieja)))
	c.procesar([]byte(fmt.Sprintf("{\"tipo\":\"alerta\",\"id\":2,\"repuesto\":true,\"titulo\":\"Reciente\",\"cuando\":%q}", reciente)))
	c.procesar([]byte(fmt.Sprintf("{\"tipo\":\"alerta\",\"id\":3,\"repuesto\":true,\"titulo\":\"Parte de correo de las 8:30\",\"detalle\":\"resumen\",\"cuando\":%q}", vieja)))
	if len(dichos) != 2 || dichos[0] != "Reciente" || dichos[1] != "Parte de correo de las 8:30 — resumen" {
		t.Fatalf("dichos=%v", dichos)
	}
	if c.marca != 3 {
		t.Fatalf("marca=%d, quiero 3", c.marca)
	}
}
