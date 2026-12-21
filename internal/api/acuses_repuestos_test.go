package api

import (
	"bufio"
	"encoding/json"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"igor/internal/communication"
	"igor/internal/core"
)

// La reposición marca cada evento como repuesto y drena
// todos los lotes en la misma conexión: la marca puede
// avanzar sin reconectar una vez por cada mil acuses.
func TestReposicionMarcaRepuestoYDrenaLotes(t *testing.T) {
	ob, err := communication.AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	difusor := communication.NuevoDifusor()
	difusor.FijarOutbox(ob)
	for i := 0; i < 1001; i++ {
		difusor.Publicar(communication.Evento{Tipo: "acuse", Titulo: "viejo"})
	}
	s := &Servidor{difusor: difusor}
	servidor, cliente := net.Pipe()
	defer cliente.Close()
	pet := peticionConIdentidad(http.MethodGet, "/eventos?desde=0", core.QuienEsequiel)
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.servirEventos(pet, servidor, bufio.NewReader(servidor))
	}()
	lector := bufio.NewReader(cliente)
	_ = cliente.SetReadDeadline(time.Now().Add(10 * time.Second))
	for i := 1; i <= 1001; i++ {
		var ev communication.Evento
		if err := json.Unmarshal(leerTramaServidor(t, lector), &ev); err != nil {
			t.Fatal(err)
		}
		if ev.ID != int64(i) || !ev.Repuesto {
			t.Fatalf("repuesto %d = %+v", i, ev)
		}
	}
	difusor.Publicar(communication.Evento{Tipo: "alerta", Titulo: "nuevo"})
	var ev communication.Evento
	if err := json.Unmarshal(leerTramaServidor(t, lector), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.ID != 1002 || ev.Repuesto {
		t.Fatalf("en vivo = %+v, no debe venir marcado repuesto", ev)
	}
	cliente.Close()
	select {
	case <-hecho:
	case <-time.After(2 * time.Second):
		t.Fatal("servirEventos no cerró")
	}
}
