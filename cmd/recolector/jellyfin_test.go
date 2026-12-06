package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/tools/remote"
)

// El modo multimedia contra un Jellyfin de mentira: las
// bibliotecas y los conteos de su API componen el
// inventario, y la corrida lo deja con nombre de la casa.
func servidorJellyfinDeMentira(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/Library/VirtualFolders", func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Authorization"), `Token="llave-de-prueba"`) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = w.Write([]byte(`[
			{"Name":"Peliculas","CollectionType":"movies","ItemId":"lib1"},
			{"Name":"Series","CollectionType":"tvshows","ItemId":"lib2"}
		]`))
	})
	mux.HandleFunc("/Items/Counts", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"MovieCount":850,"SeriesCount":40,"EpisodeCount":900,"SongCount":3,"VideoCount":12}`))
	})
	mux.HandleFunc("/Items", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("ParentId") {
		case "lib1":
			_, _ = w.Write([]byte(`{"TotalRecordCount":850,"Items":[]}`))
		case "lib2":
			_, _ = w.Write([]byte(`{"TotalRecordCount":940,"Items":[]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func TestTomarMultimedia(t *testing.T) {
	s := servidorJellyfinDeMentira(t)
	inv, err := tomarMultimedia(context.Background(), s.URL, "llave-de-prueba")
	if err != nil {
		t.Fatal(err)
	}
	if inv.Peliculas != 850 || inv.Series != 40 || inv.Episodios != 900 || inv.Canciones != 3 || inv.Videos != 12 {
		t.Fatalf("los conteos no cuadran: %+v", inv)
	}
	if len(inv.Bibliotecas) != 2 || inv.Bibliotecas[0].Elementos != 850 || inv.Bibliotecas[1].Elementos != 940 {
		t.Fatalf("las bibliotecas no cuadran: %+v", inv.Bibliotecas)
	}
}

func TestCorrerMultimediaDejaElInventario(t *testing.T) {
	s := servidorJellyfinDeMentira(t)
	dir := t.TempDir()
	llave := filepath.Join(dir, "jellyfin.key")
	if err := os.WriteFile(llave, []byte("llave-de-prueba\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	salida := filepath.Join(dir, "instantaneas")
	if err := correrMultimedia(salida, s.URL, llave); err != nil {
		t.Fatal(err)
	}
	entradas, err := os.ReadDir(salida)
	if err != nil || len(entradas) != 1 {
		t.Fatalf("debía quedar un inventario: %v, %v", entradas, err)
	}
	if !remote.NombreMultimediaValido(entradas[0].Name()) {
		t.Fatalf("el nombre no es de la casa: %s", entradas[0].Name())
	}
	crudo, _ := os.ReadFile(filepath.Join(salida, entradas[0].Name()))
	if !strings.Contains(string(crudo), `"peliculas": 850`) {
		t.Fatalf("el inventario no trae los conteos:\n%s", crudo)
	}
}
