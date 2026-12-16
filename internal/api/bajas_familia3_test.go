package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

// Bajas familia 3 (2026-12-15): dec.More() no ve un cierre suelto
// tras el cuerpo ({} ] pasaba). La API sigue estricta con campos
// desconocidos: es entrada externa, no un parte del recolector.
func TestDecodificarBasuraTrasCierre(t *testing.T) {
	type entrada struct {
		Nombre string `json:"nombre"`
	}
	for _, cuerpo := range []string{
		`{"nombre":"x"} ]`,
		`{"nombre":"x"} }`,
		`{"nombre":"x"} {"nombre":"y"}`,
		`{"nombre":"x"} basura`,
		`{"nombre":"x","inventado":1}`,
	} {
		var e entrada
		r := httptest.NewRequest("POST", "/", strings.NewReader(cuerpo))
		if err := decodificar(r, &e); err == nil {
			t.Errorf("cuerpo %q aceptado, quiero rechazo", cuerpo)
		}
	}
	var e entrada
	r := httptest.NewRequest("POST", "/", strings.NewReader("{\"nombre\":\"x\"} \n"))
	if err := decodificar(r, &e); err != nil || e.Nombre != "x" {
		t.Errorf("cuerpo limpio rechazado: %+v %v", e, err)
	}
}
