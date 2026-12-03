package main

import "testing"

// TestCosturaAcuseYRespuesta: con una petición en vuelo, el acuse se
// pasa al chat y la respuesta cierra el ciclo (y baja el contador).
func TestCosturaAcuseYRespuesta(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) { dichos = append(dichos, s) }}
	c.enVuelo = 1
	c.procesar([]byte(`{"tipo":"acuse","titulo":"Sí, amo.","detalle":"recibo"}`))
	c.procesar([]byte(`{"texto":"La casa está bien."}`))
	if len(dichos) != 2 || dichos[0] != "Sí, amo." || dichos[1] != "La casa está bien." {
		t.Fatalf("dichos = %v", dichos)
	}
	if c.enVuelo != 0 {
		t.Fatalf("enVuelo = %d, quiero 0", c.enVuelo)
	}
}

// TestCosturaAcuseSinVuelo: un acuse de una petición de otro canal
// no se cuela en el chat.
func TestCosturaAcuseSinVuelo(t *testing.T) {
	dichos := 0
	c := &costuraIgor{responder: func(string) { dichos++ }}
	c.procesar([]byte(`{"tipo":"acuse","titulo":"Sí, amo.","detalle":"recibo"}`))
	if dichos != 0 {
		t.Fatalf("se pasaron %d acuses sin vuelo", dichos)
	}
}

// TestCosturaEvento: un evento de Igor llamando (una alerta) sí pasa.
func TestCosturaEvento(t *testing.T) {
	var dichos []string
	c := &costuraIgor{responder: func(s string) { dichos = append(dichos, s) }}
	c.procesar([]byte(`{"tipo":"alerta","titulo":"Disco al 87%","detalle":"G-DRIVE"}`))
	if len(dichos) != 1 || dichos[0] != "Disco al 87% — G-DRIVE" {
		t.Fatalf("dichos = %v", dichos)
	}
}
