package core

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/memory"

	_ "modernc.org/sqlite"
)

// Medias repasada 2026-12-15: numerosFieles con signo,
// multiplicidad y posición; respuesta vacía no pasa.
func TestNumerosFielesSignoPosicionVacia(t *testing.T) {
	ficha := "119 sin leer, 3 importantes, saldo -5"
	casos := []struct {
		resp string
		ok   bool
	}{
		{"Hay 119 sin leer, 3 importantes y saldo -5.", true},
		{"Hay 119 sin leer, 3 importantes y saldo 5.", false},
		{"Hay 3 sin leer y 119 importantes.", false},
		{"Hay 119 sin leer y 119 importantes.", false},
		{"", false},
		{"   ", false},
	}
	for _, c := range casos {
		if got := numerosFieles(c.resp, ficha, "¿cuántos hay?"); got != c.ok {
			t.Errorf("numerosFieles(%q)=%v, quiero %v", c.resp, got, c.ok)
		}
	}
	if numerosFieles("saldo -5", "saldo 5", "¿saldo?") {
		t.Error("signo inventado debe caer")
	}
}

// La ficha lleva la fecha del parte, no la de presentarse:
// un parte viejo se presenta viejo.
func TestFichaLlevaFechaDelParte(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "igor-test.db")
	mem, err := memory.Abrir(ruta)
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	ctx := context.Background()
	if err := mem.FijarEstado(ctx, "correo", "Correo: 307 en total, 137 sin leer."); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", "file:"+ruta)
	if err != nil {
		t.Fatal(err)
	}
	vieja := time.Date(2026, 12, 10, 8, 30, 0, 0, time.UTC)
	if _, err := db.Exec(`UPDATE estados SET actualizado=? WHERE clave='correo'`,
		vieja.Format(time.RFC3339)); err != nil {
		t.Fatal(err)
	}
	db.Close()

	c := coordinadorFichaDato(t, false)
	c.memoria = mem
	falso := &cerebroCapturador{}
	c.cerebro = falso
	pet := Peticion{Canal: "api", Quien: contrato.QuienEsequiel}
	resp, ok := c.rutaFichaDato(ctx, pet, 0, "¿cuántos correos tengo?",
		"¿cuántos correos tengo?")
	if !ok || resp == "" {
		t.Fatalf("ruta no interceptó: ok=%v resp=%q", ok, resp)
	}
	quiero := vieja.Local().Format("2006-01-02 15:04")
	if !strings.Contains(falso.sistema, quiero) {
		t.Fatalf("ficha sin fecha del parte %q; sistema:\n%s", quiero, falso.sistema)
	}
	if strings.Contains(falso.sistema, time.Now().Format("2006-01-02")) {
		t.Fatalf("ficha rejuvenecida con fecha de hoy:\n%s", falso.sistema)
	}
}

// Sin fecha registrada se dice, no se inventa la de hoy.
func TestFichaSinFechaSeDeclara(t *testing.T) {
	f := fichaComoDato("tablero", "- jellyfin: activo", time.Time{})
	if !strings.Contains(f, "sin fecha") {
		t.Fatalf("fecha cero debe declararse sin fecha: %q", f)
	}
}
