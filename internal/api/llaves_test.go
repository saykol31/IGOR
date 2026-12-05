package api

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/core"
	"igor/internal/memory"
)

// W: una llave acuñada por la API autentica a su quién; al
// revocarla, la puerta la trata como desconocida. Y solo
// Esequiel acuña: la identidad de Muse recibe un 403.
func TestLlavesEnLaPuerta(t *testing.T) {
	almacen, err := memory.Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer almacen.Cerrar()
	ig := &core.Igor{Cfg: &core.Config{APIKeyEsequiel: "llave-del-dueno"}, Memoria: almacen, Log: core.BitacoraEnMemoria(io.Discard)}
	s := &Servidor{igor: ig}

	// Muse no acuña.
	pet := httptest.NewRequest(http.MethodPost, "/llaves", strings.NewReader(`{"nombre":"telefono","quien":"esequiel"}`))
	pet = pet.WithContext(context.WithValue(pet.Context(), claveContexto{}, identidad{Quien: core.QuienMuse}))
	res := httptest.NewRecorder()
	s.manejarCrearLlave(res, pet)
	if res.Code != http.StatusForbidden {
		t.Fatalf("Muse no debe acuñar llaves: %d", res.Code)
	}

	// Esequiel acuña la del teléfono.
	pet = httptest.NewRequest(http.MethodPost, "/llaves", strings.NewReader(`{"nombre":"telefono","quien":"esequiel"}`))
	pet = pet.WithContext(context.WithValue(pet.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
	res = httptest.NewRecorder()
	s.manejarCrearLlave(res, pet)
	if res.Code != http.StatusCreated {
		t.Fatalf("acuñar debía dar 201: %d (%s)", res.Code, res.Body.String())
	}
	// La llave devuelta sale del cuerpo: se lee a mano.
	cuerpo := res.Body.String()
	i := strings.Index(cuerpo, `"llave":"`)
	if i < 0 {
		t.Fatalf("la respuesta debía traer la llave una vez: %s", cuerpo)
	}
	llave := strings.Split(cuerpo[i+9:], `"`)[0]

	quien, ok := s.quienAutenticado(llave)
	if !ok || quien != core.QuienEsequiel {
		t.Fatalf("la llave acuñada debía autenticar a Esequiel: %q, %v", quien, ok)
	}

	// Revocada, la puerta la desconoce.
	if _, err := almacen.RevocarLlave(context.Background(), "telefono"); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.quienAutenticado(llave); ok {
		t.Fatal("una llave revocada no autentica")
	}
	// La del dueño, de configuración, sigue entrando.
	if quien, ok := s.quienAutenticado("llave-del-dueno"); !ok || quien != core.QuienEsequiel {
		t.Fatal("la llave de configuración no se entera de la revocación")
	}
}
