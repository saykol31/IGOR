package communication

import (
	"path/filepath"
	"testing"
	"time"
)

// Familia 8 zona A: reponer tiene límite por llamada; el
// resto sale en la siguiente reposición tras confirmar.
func TestOutboxReposicionConLimite(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	tx, err := ob.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 1005; i++ {
		if _, err := tx.Exec(`INSERT INTO outbox (tipo, titulo, cuando)
			VALUES ('alerta', 'e', ?)`, time.Now().Format(time.RFC3339Nano)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	pend, err := ob.PendientesPara("esequiel", 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(pend) != 1000 {
		t.Fatalf("reposición sin límite: %d eventos, quiero 1000", len(pend))
	}
	if pend[0].ID != 1 || pend[len(pend)-1].ID != 1000 {
		t.Fatalf("lote mal cortado: %d..%d", pend[0].ID, pend[len(pend)-1].ID)
	}
	if err := ob.ConfirmarPara("esequiel", 1000); err != nil {
		t.Fatal(err)
	}
	pend, err = ob.PendientesPara("esequiel", 0)
	if err != nil || len(pend) != 5 || pend[0].ID != 1001 {
		t.Fatalf("segundo lote: %d eventos err=%v", len(pend), err)
	}
}

// Reponer no cuenta intentos antes de entregar: mirar los
// pendientes no es un intento de entrega.
func TestOutboxReponerNoCuentaIntentos(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	if _, err := ob.Guardar(Evento{Tipo: "alerta", Titulo: "uno",
		Cuando: time.Now()}); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, err := ob.PendientesPara("esequiel", 0); err != nil {
			t.Fatal(err)
		}
	}
	var intentos int
	if err := ob.db.QueryRow(`SELECT intentos FROM outbox WHERE id=1`).Scan(&intentos); err != nil {
		t.Fatal(err)
	}
	if intentos != 0 {
		t.Fatalf("intentos contados antes de entregar: %d", intentos)
	}
}

// Fecha ilegible no se disfraza de tiempo cero: error.
func TestOutboxFechaIlegibleEsError(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	if _, err := ob.db.Exec(`INSERT INTO outbox (tipo, titulo, cuando)
		VALUES ('alerta', 'roto', 'no-es-una-fecha')`); err != nil {
		t.Fatal(err)
	}
	pend, err := ob.PendientesPara("esequiel", 0)
	if err == nil {
		t.Fatalf("fecha ilegible pasó como cero: %+v", pend)
	}
}

// Confirmar una marca menor no mueve la marca ni su cuando;
// confirmar una mayor sí actualiza ambos.
func TestOutboxMarcaMenorNoActualizaCuando(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	for i := 0; i < 3; i++ {
		if _, err := ob.Guardar(Evento{Tipo: "alerta", Titulo: "e",
			Cuando: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	if err := ob.ConfirmarPara("esequiel", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := ob.db.Exec(`UPDATE outbox_confirmaciones
		SET cuando='2000-01-01T00:00:00Z' WHERE cliente='esequiel'`); err != nil {
		t.Fatal(err)
	}
	if err := ob.ConfirmarPara("esequiel", 1); err != nil {
		t.Fatal(err)
	}
	var hasta int64
	var cuando string
	if err := ob.db.QueryRow(`SELECT hasta, cuando FROM outbox_confirmaciones
		WHERE cliente='esequiel'`).Scan(&hasta, &cuando); err != nil {
		t.Fatal(err)
	}
	if hasta != 2 || cuando != "2000-01-01T00:00:00Z" {
		t.Fatalf("marca menor movió la confirmación: hasta=%d cuando=%q", hasta, cuando)
	}
	if err := ob.ConfirmarPara("esequiel", 3); err != nil {
		t.Fatal(err)
	}
	if err := ob.db.QueryRow(`SELECT hasta, cuando FROM outbox_confirmaciones
		WHERE cliente='esequiel'`).Scan(&hasta, &cuando); err != nil {
		t.Fatal(err)
	}
	if hasta != 3 || cuando == "2000-01-01T00:00:00Z" {
		t.Fatalf("marca mayor no actualizó: hasta=%d cuando=%q", hasta, cuando)
	}
}
