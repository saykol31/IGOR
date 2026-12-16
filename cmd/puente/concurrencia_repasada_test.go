package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// El contador JSON-RPC del puente: llamadas concurrentes no
// comparten ni repiten id (y el detector no caza carrera).
func TestContadorPuenteConcurrente(t *testing.T) {
	var mu sync.Mutex
	ids := map[int]bool{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var cuerpo struct {
			ID int `json:"id"`
		}
		_ = json.NewDecoder(r.Body).Decode(&cuerpo)
		mu.Lock()
		if ids[cuerpo.ID] {
			t.Errorf("id JSON-RPC repetido: %d", cuerpo.ID)
		}
		ids[cuerpo.ID] = true
		mu.Unlock()
		fmt.Fprint(w, `{"result":{}}`)
	}))
	defer srv.Close()
	cli := nuevoCliente(srv.URL)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 25; i++ {
				if err := cli.llamarRPC("wakuext_prueba", nil); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if len(ids) != 200 {
		t.Fatalf("ids únicos: %d, quiero 200", len(ids))
	}
}
