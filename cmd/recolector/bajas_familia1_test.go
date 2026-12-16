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

func TestContadorCopiaPrivada(t *testing.T) {
	dir := t.TempDir()
	fuente := filepath.Join(dir, "DailyData.csv")
	if err := os.WriteFile(fuente, []byte("a,b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	salida := filepath.Join(dir, "instantaneas")
	if err := os.MkdirAll(salida, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := correrContador(salida, fuente); err != nil {
		t.Fatal(err)
	}
	info, _ := os.Stat(filepath.Join(salida, remote.NombreDatosCorriente))
	if info.Mode().Perm() != 0o640 {
		t.Fatalf("copia del CSV quedó %o, quiero 640", info.Mode().Perm())
	}
	info, _ = os.Stat(salida)
	if info.Mode().Perm() != 0o750 {
		t.Fatalf("salida quedó %o, quiero 750", info.Mode().Perm())
	}
}

func TestJellyfinEscapaIDDeBiblioteca(t *testing.T) {
	var consulta string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/Library/VirtualFolders":
			_, _ = w.Write([]byte(`[{"Name":"Cine","CollectionType":"movies","ItemId":"a&Limit=999#x"}]`))
		case "/Items/Counts":
			_, _ = w.Write([]byte(`{"MovieCount":1}`))
		case "/Items":
			consulta = r.URL.RawQuery
			_, _ = w.Write([]byte(`{"TotalRecordCount":7}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	inv, err := tomarMultimedia(context.Background(), srv.URL, "llave-falsa")
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Bibliotecas) != 1 || inv.Bibliotecas[0].Elementos != 7 {
		t.Fatalf("inventario: %+v", inv)
	}
	if !strings.Contains(consulta, "ParentId=a%26Limit%3D999%23x") ||
		strings.Contains(consulta, "Limit=999") {
		t.Fatalf("id sin escapar en la consulta: %q", consulta)
	}
}
