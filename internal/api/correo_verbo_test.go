package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"igor/internal/core"
)

// Caracterización rebanada 5: JSON roto 400 y error de
// la mano 502, igual en marcar y archivar.
func TestCorreoVerbosCaracterizacion(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Coordinador: &core.Coordinador{}}}
	for _, caso := range []struct {
		nombre  string
		manejar func(http.ResponseWriter, *http.Request)
	}{
		{"marcar", s.manejarMarcarCorreo},
		{"archivar", s.manejarArchivarCorreo},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			conIdentidad := func(req *http.Request) *http.Request {
				return req.WithContext(context.WithValue(req.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
			}
			res := httptest.NewRecorder()
			caso.manejar(res, conIdentidad(httptest.NewRequest(http.MethodPost, "/", strings.NewReader("{roto"))))
			if res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "orden JSON inválida:") {
				t.Fatalf("JSON roto: %d %s", res.Code, res.Body.String())
			}
			res = httptest.NewRecorder()
			caso.manejar(res, conIdentidad(httptest.NewRequest(http.MethodPost, "/",
				strings.NewReader(`{"buzon":"ezekiel","uids":[7],"autorizacion":"fallo"}`))))
			if res.Code != http.StatusBadGateway || !strings.Contains(res.Body.String(), "sin brazo configurado") {
				t.Fatalf("sin brazo: %d %s", res.Code, res.Body.String())
			}
		})
	}
}
