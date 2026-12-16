package communication

import (
	"path/filepath"
	"testing"
	"time"
)

// TestOutboxCircuito: guardar, reponer lo pendiente, confirmar
// por marca y comprobar que lo confirmado ya no se repone; la
// base sobrevive a un cierre y reapertura con los ID creciendo.
func TestOutboxCircuito(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "outbox.db")
	ob, err := AbrirOutbox(ruta)
	if err != nil {
		t.Fatalf("AbrirOutbox: %v", err)
	}
	for _, titulo := range []string{"uno", "dos", "tres"} {
		if _, err := ob.Guardar(Evento{Tipo: "alerta", Titulo: titulo, Cuando: time.Now()}); err != nil {
			t.Fatalf("Guardar: %v", err)
		}
	}
	pend, err := ob.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 3 {
		t.Fatalf("Pendientes(0) = %d, err = %v; quiero 3", len(pend), err)
	}
	if pend[0].ID != 1 || pend[1].ID != 2 || pend[2].ID != 3 {
		t.Fatalf("IDs = %d,%d,%d; quiero 1,2,3", pend[0].ID, pend[1].ID, pend[2].ID)
	}
	if pend[0].Titulo != "uno" || pend[0].Cuando.IsZero() {
		t.Fatalf("el evento volvió mal: %+v", pend[0])
	}
	if err := ob.ConfirmarPara("esequiel", 2); err != nil {
		t.Fatalf("Confirmar: %v", err)
	}
	pend, err = ob.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 1 || pend[0].Titulo != "tres" {
		t.Fatalf("tras confirmar 2, pendientes = %v, err = %v; quiero solo «tres»", pend, err)
	}
	pend, err = ob.PendientesPara("esequiel", 2)
	if err != nil || len(pend) != 1 {
		t.Fatalf("Pendientes(2) = %d, err = %v; quiero 1", len(pend), err)
	}
	if err := ob.Cerrar(); err != nil {
		t.Fatalf("Cerrar: %v", err)
	}

	ob, err = AbrirOutbox(ruta)
	if err != nil {
		t.Fatalf("reabrir: %v", err)
	}
	defer ob.Cerrar()
	id, err := ob.Guardar(Evento{Tipo: "sistema", Titulo: "cuatro", Cuando: time.Now()})
	if err != nil || id != 4 {
		t.Fatalf("el ID tras reabrir = %d, err = %v; quiero 4", id, err)
	}
}

// TestDifusorConOutbox: publicar con outbox asigna el ID antes de
// repartir, y lo publicado queda pendiente de confirmar.
func TestDifusorConOutbox(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatalf("AbrirOutbox: %v", err)
	}
	defer ob.Cerrar()
	d := NuevoDifusor()
	d.FijarOutbox(ob)
	canal := d.Suscribir()
	defer d.Desuscribir(canal)
	d.Publicar(Evento{Tipo: "acuse", Titulo: "Sí, amo.", PeticionID: "p-1"})
	ev := <-canal
	if ev.ID != 1 || ev.PeticionID != "p-1" {
		t.Fatalf("el evento repartido = %+v; quiero ID 1 y petición p-1", ev)
	}
	pend, err := d.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 1 {
		t.Fatalf("Pendientes = %d, err = %v; quiero 1", len(pend), err)
	}
	if err := d.ConfirmarPara("esequiel", 1); err != nil {
		t.Fatalf("Confirmar: %v", err)
	}
	pend, _ = d.PendientesPara("esequiel", 0)
	if len(pend) != 0 {
		t.Fatalf("tras confirmar, pendientes = %d; quiero 0", len(pend))
	}
}

// TestDifusorSinOutbox: sin outbox el difusor reparte como antes
// y las operaciones de la outbox son gestos vacíos, no errores.
func TestDifusorSinOutbox(t *testing.T) {
	d := NuevoDifusor()
	canal := d.Suscribir()
	defer d.Desuscribir(canal)
	d.Publicar(Evento{Tipo: "alerta", Titulo: "sin persistir"})
	ev := <-canal
	if ev.ID != 0 {
		t.Fatalf("sin outbox el ID = %d; quiero 0", ev.ID)
	}
	if pend, err := d.PendientesPara("esequiel", 0); err != nil || pend != nil {
		t.Fatalf("Pendientes sin outbox = %v, %v; quiero nil, nil", pend, err)
	}
	if err := d.ConfirmarPara("esequiel", 5); err != nil {
		t.Fatalf("Confirmar sin outbox: %v", err)
	}
}
