package communication

import (
	"path/filepath"
	"testing"
	"time"
)

// Alta 12: la confirmación es por cliente y con techo. Una
// marca enorme no borra los pendientes de nadie, y confirmar
// uno no confirma por los demás.
func TestOutboxConfirmacionPorClienteConTecho(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	for _, titulo := range []string{"uno", "dos", "tres"} {
		if _, err := ob.Guardar(Evento{Tipo: "alerta", Titulo: titulo, Cuando: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := ob.ConfirmarPara("esequiel", 1<<60); err == nil {
		t.Fatal("una marca enorme salió bien")
	}
	if err := ob.ConfirmarPara("", 2); err == nil {
		t.Fatal("confirmar sin cliente salió bien")
	}
	if err := ob.ConfirmarPara("esequiel", 2); err != nil {
		t.Fatal(err)
	}
	pend, err := ob.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 1 || pend[0].Titulo != "tres" {
		t.Fatalf("pendientes de esequiel = %v, err = %v; quiero solo «tres»", pend, err)
	}
	pend, err = ob.PendientesPara("claude", 0)
	if err != nil || len(pend) != 3 {
		t.Fatalf("pendientes de claude = %v, err = %v; quiero los tres", pend, err)
	}
	// La marca no retrocede.
	if err := ob.ConfirmarPara("esequiel", 1); err != nil {
		t.Fatal(err)
	}
	pend, err = ob.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 1 {
		t.Fatalf("la marca retrocedió: %v, err = %v", pend, err)
	}
}
