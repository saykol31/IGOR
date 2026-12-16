package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"igor/internal/core"
)

// Repasada alta 2 (API): listar/leer/parte sin identidad de
// Esequiel o Muse con delegación se niegan con 403 antes
// de tocar el brazo.
func TestCorreoLecturaAPIExigeIdentidad(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Coordinador: &core.Coordinador{}}}
	for _, caso := range []struct {
		nombre  string
		manejar func(http.ResponseWriter, *http.Request)
		ruta    string
	}{
		{"listar", s.manejarListarCorreo, "/correo/listar?buzon=yolaymis"},
		{"leer", s.manejarLeerCorreo, "/correo/leer?buzon=dafne&uid=7"},
		{"parte", s.manejarParteDiarioCorreo, "/correo/parte-diario?buzon=daniela"},
	} {
		req := httptest.NewRequest(http.MethodGet, caso.ruta, nil)
		req = req.WithContext(context.WithValue(req.Context(), claveContexto{}, identidad{Quien: core.QuienSistema}))
		res := httptest.NewRecorder()
		caso.manejar(res, req)
		if res.Code != http.StatusForbidden || !strings.Contains(res.Body.String(), "identidad") {
			t.Errorf("%s con sistema: %d %s", caso.nombre, res.Code, res.Body.String())
		}
	}
}

// Repasada alta 3 (API): si las dos llaves coinciden, la
// presentada no autentica como nadie.
func TestLlavesIgualesNoAutentican(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Cfg: &core.Config{APIKeyEsequiel: "misma", APIKeyClaude: "misma"}}}
	if quien, ok := s.quienAutenticado("misma"); ok {
		t.Fatalf("llave ambigua autenticó como %q", quien)
	}
}
