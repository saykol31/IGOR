package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Un Immich de mentira con el contrato de la especificación
// 3.4.2: el chequeo acepta a.jpg y rechaza b.jpg por
// duplicada; la subida crea y declara su estado.
func immichDeMentira(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/assets/bulk-upload-check", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "llave-de-prueba" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var dto struct {
			Assets []itemChequeo `json:"assets"`
		}
		if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var resultados []map[string]any
		for _, it := range dto.Assets {
			if strings.HasSuffix(it.ID, "b.jpg") {
				resultados = append(resultados, map[string]any{"id": it.ID, "action": "reject", "reason": "duplicate"})
			} else {
				resultados = append(resultados, map[string]any{"id": it.ID, "action": "accept"})
			}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": resultados})
	})
	mux.HandleFunc("/api/assets", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "llave-de-prueba" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.FormValue("fileCreatedAt") == "" || r.FormValue("filename") == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if _, _, err := r.FormFile("assetData"); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "00000000-0000-4000-8000-000000000000", "status": "created"})
	})
	return httptest.NewServer(mux)
}

func TestClienteChequeoYSubida(t *testing.T) {
	srv := immichDeMentira(t)
	defer srv.Close()
	c := nuevoClienteImmich(srv.URL, "llave-de-prueba")
	ctx := context.Background()

	veredictos, err := c.Chequear(ctx, []itemChequeo{
		{ID: "a.jpg", Checksum: "aaa"}, {ID: "b.jpg", Checksum: "bbb"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if veredictos["a.jpg"].Action != "accept" {
		t.Errorf("a.jpg debía ser accept: %+v", veredictos["a.jpg"])
	}
	if v := veredictos["b.jpg"]; v.Action != "reject" || v.Reason != "duplicate" {
		t.Errorf("b.jpg debía ser reject/duplicate: %+v", v)
	}

	ruta := filepath.Join(t.TempDir(), "a.jpg")
	if err := os.WriteFile(ruta, []byte("foto"), 0o644); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(ruta)
	estado, err := c.Subir(ctx, ruta, info)
	if err != nil {
		t.Fatal(err)
	}
	if estado != "created" {
		t.Errorf("la subida debía declarar created: %q", estado)
	}

	malo := nuevoClienteImmich(srv.URL, "llave-equivocada")
	if _, err := malo.Chequear(ctx, []itemChequeo{{ID: "a.jpg", Checksum: "aaa"}}); err == nil {
		t.Error("con la llave equivocada el chequeo debía fallar")
	}
}
