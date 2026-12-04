package main

import "testing"

// TestCosturaAcuseYRespuesta: con una petición en vuelo, el acuse se
// pasa al chat y la respuesta cierra el ciclo por su ID.
func TestCosturaAcuseYRespuesta(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) { dichos = append(dichos, s) },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","id":1,"peticion_id":"p-1","titulo":"Sí, amo.","detalle":"recibo"}`))
	c.procesar([]byte(`{"id":"p-1","texto":"La casa está bien."}`))
	if len(dichos) != 2 || dichos[0] != "Sí, amo." || dichos[1] != "La casa está bien." {
		t.Fatalf("dichos = %v", dichos)
	}
	if len(c.pendientes) != 0 {
		t.Fatalf("pendientes = %v, quiero ninguno", c.pendientes)
	}
	if c.marca != 1 {
		t.Fatalf("marca = %d, quiero 1 (el acuse también es evento de la outbox)", c.marca)
	}
}

// TestCosturaAcuseDeOtraPeticion: el acuse de una petición que no
// está en vuelo en esta costura no se cuela en el chat, aunque haya
// otra en vuelo — la correlación es por ID, no por contador.
func TestCosturaAcuseDeOtraPeticion(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) { dichos++ },
		pendientes: map[string]bool{"p-1": true}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","id":3,"peticion_id":"p-9","titulo":"Sí, amo.","detalle":"recibo"}`))
	if dichos != 0 {
		t.Fatalf("se pasaron %d acuses de otra petición", dichos)
	}
}

// TestCosturaAcuseSinVuelo: un acuse sin petición en vuelo no se
// cuela en el chat.
func TestCosturaAcuseSinVuelo(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) { dichos++ },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"acuse","peticion_id":"p-1","titulo":"Sí, amo.","detalle":"recibo"}`))
	if dichos != 0 {
		t.Fatalf("se pasaron %d acuses sin vuelo", dichos)
	}
}

// TestCosturaEvento: un evento de Igor llamando (una alerta) sí pasa.
func TestCosturaEvento(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) { dichos = append(dichos, s) },
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","titulo":"Disco al 87%","detalle":"G-DRIVE"}`))
	if len(dichos) != 1 || dichos[0] != "Disco al 87% — G-DRIVE" {
		t.Fatalf("dichos = %v", dichos)
	}
}

// TestCosturaMarcaContigua: la marca de agua solo avanza por
// terreno contiguo; un evento adelantado espera en vistos hasta
// que el hueco llega, y un repetido no mueve nada.
func TestCosturaMarcaContigua(t *testing.T) {
	c := &costuraIgor{responder: func(string) {},
		pendientes: map[string]bool{}, vistos: map[int64]bool{}}
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos"}`))
	if c.marca != 0 {
		t.Fatalf("marca = %d con el 1 sin llegar, quiero 0", c.marca)
	}
	c.procesar([]byte(`{"tipo":"alerta","id":1,"titulo":"uno"}`))
	if c.marca != 2 {
		t.Fatalf("marca = %d al cerrar el hueco, quiero 2", c.marca)
	}
	c.procesar([]byte(`{"tipo":"alerta","id":2,"titulo":"dos otra vez"}`))
	if c.marca != 2 {
		t.Fatalf("marca = %d tras un repetido, quiero 2", c.marca)
	}
}
