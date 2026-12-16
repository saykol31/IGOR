package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Bajas familia 8 (zona C): el recolector leía los cuerpos
// de Jellyfin e Immich sin techo (ReadAll/Decode contra
// servidores locales). Pasado el techo, error declarado.
func TestRecolectorTechoLecturaJellyfin(t *testing.T) {
	relleno := strings.Repeat("x", 17<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `[{"Name":%q,"CollectionType":"movies","ItemId":"lib1"}]`, relleno)
	}))
	defer srv.Close()
	if _, err := tomarMultimedia(context.Background(), srv.URL, "llave"); err == nil ||
		!strings.Contains(err.Error(), "techo") {
		t.Fatalf("Jellyfin desbocado: err=%v, quiero error de techo", err)
	}
}

func TestRecolectorTechoLecturaImmich(t *testing.T) {
	relleno := strings.Repeat("x", 17<<20)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		switch r.URL.Path {
		case "/api/assets/bulk-upload-check":
			fmt.Fprintf(w, `{"results":[],"relleno":%q}`, relleno)
		case "/api/assets":
			w.WriteHeader(http.StatusCreated)
			fmt.Fprintf(w, `{"status":"created","relleno":%q}`, relleno)
		}
	}))
	defer srv.Close()
	c := nuevoClienteImmich(srv.URL, "llave")
	ctx := context.Background()
	if _, err := c.Chequear(ctx, []itemChequeo{{ID: "a.jpg", Checksum: "aaa"}}); err == nil ||
		!strings.Contains(err.Error(), "techo") {
		t.Errorf("chequeo Immich desbocado: err=%v, quiero error de techo", err)
	}
	ruta := filepath.Join(t.TempDir(), "a.jpg")
	if err := os.WriteFile(ruta, []byte("foto"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(ruta)
	if _, err := c.Subir(ctx, ruta, info); err == nil ||
		!strings.Contains(err.Error(), "techo") {
		t.Errorf("subida Immich desbocada: err=%v, quiero error de techo", err)
	}
}
