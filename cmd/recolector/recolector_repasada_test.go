package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/fotos"
)

// Alta 24: una ruta del detalle que sale de la biblioteca —o un
// enlace que apunta fuera— no se hashea ni se sube: cuenta como
// fallo nombrado y la buena entra.
func TestIngresoNoSaleDeLaBiblioteca(t *testing.T) {
	base := t.TempDir()
	biblioteca := filepath.Join(base, "biblioteca")
	salida := filepath.Join(base, "salida")
	for _, d := range []string{biblioteca, salida} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(base, "fuera.jpg"), []byte("fuera"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(biblioteca, "buena.jpg"), []byte("buena"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(base, "fuera.jpg"), filepath.Join(biblioteca, "enlace.jpg")); err != nil {
		t.Fatal(err)
	}
	detalle := "[unicas] 3\n../fuera.jpg\nenlace.jpg\nbuena.jpg\n\n"
	if err := os.WriteFile(filepath.Join(salida, "inventario-20261215-120000-detalle.txt"), []byte(detalle), 0o644); err != nil {
		t.Fatal(err)
	}
	inv := `{"fecha":"2026-12-15T12:00:00Z","maquina":"prueba","detalle":"inventario-20261215-120000-detalle.txt"}`
	if err := os.WriteFile(filepath.Join(salida, "inventario-20261215-120000.json"), []byte(inv), 0o644); err != nil {
		t.Fatal(err)
	}
	llave := filepath.Join(base, "llave.txt")
	if err := os.WriteFile(llave, []byte("llave-de-prueba"), 0o600); err != nil {
		t.Fatal(err)
	}
	var subidas []string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/assets/bulk-upload-check", func(w http.ResponseWriter, r *http.Request) {
		var dto struct {
			Assets []itemChequeo `json:"assets"`
		}
		_ = json.NewDecoder(r.Body).Decode(&dto)
		var resultados []map[string]any
		for _, it := range dto.Assets {
			resultados = append(resultados, map[string]any{"id": it.ID, "action": "accept"})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"results": resultados})
	})
	mux.HandleFunc("/api/assets", func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseMultipartForm(1 << 20)
		subidas = append(subidas, r.FormValue("filename"))
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "created"})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	// Con fallidas la corrida devuelve error (medias
	// repasada), aunque el informe quede escrito.
	if err := correrIngreso(salida, biblioteca, srv.URL, llave, 0); err == nil {
		t.Fatal("con 2 fallidas el ingreso debió devolver error")
	}
	if len(subidas) != 1 || subidas[0] != "buena.jpg" {
		t.Fatalf("solo la buena debió subir: %v", subidas)
	}
	entradas, _ := os.ReadDir(salida)
	var ing contrato.IngresoFotos
	encontrado := false
	for _, e := range entradas {
		if strings.HasPrefix(e.Name(), "ingreso-") && strings.HasSuffix(e.Name(), ".json") {
			crudo, _ := os.ReadFile(filepath.Join(salida, e.Name()))
			if err := json.Unmarshal(crudo, &ing); err == nil {
				encontrado = true
			}
		}
	}
	if !encontrado || ing.Subidas != 1 || ing.Fallidas != 2 || ing.Intentadas != 3 {
		t.Fatalf("cuenta del ingreso: %+v encontrado=%v", ing, encontrado)
	}
}

// Alta 24: el nombre de detalle del inventario no puede salir de
// la carpeta de salida.
func TestUltimoInventarioDetalleNoEscapa(t *testing.T) {
	salida := t.TempDir()
	inv := `{"fecha":"2026-12-15T12:00:00Z","maquina":"prueba","detalle":"../secreto.txt"}`
	if err := os.WriteFile(filepath.Join(salida, "inventario-20261215-120000.json"), []byte(inv), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := ultimoInventario(salida); err == nil {
		t.Fatal("un detalle con ../ debió rechazarse")
	}
}

// Alta 24: un nombre con salto de línea no inyecta una ruta
// extra en el detalle: se escribe escapado y se lee como una.
func TestDetalleNombreConSaltoNoInyectaRuta(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "detalle.txt")
	listas := fotos.Listas{Unicas: []string{"mala\n../../fuera.jpg", "buena.jpg"}}
	if err := escribirDetalle(ruta, listas); err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	unicas := fotos.LeerUnicas(crudo)
	if len(unicas) != 2 || unicas[0] != "mala\n../../fuera.jpg" || unicas[1] != "buena.jpg" {
		t.Fatalf("únicas leídas: %q", unicas)
	}
}
