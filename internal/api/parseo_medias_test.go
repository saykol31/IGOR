package api

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOrdenCorreoEstricta(t *testing.T) {
	for _, body := range []string{`{"buzon":"ezekiel","uids":[1],"autorizacion":"x","extra":1}`, `{"buzon":"ezekiel","uids":[1],"autorizacion":"x"} {}`, strings.Repeat(" ", (1<<20)+1)} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("POST", "/", strings.NewReader(body))
		if _, ok := leerOrdenCorreo(w, r); ok {
			t.Errorf("aceptó %.30q", body)
		}
	}
}
