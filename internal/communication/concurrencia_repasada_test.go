package communication

import (
	"path/filepath"
	"testing"
	"time"
)

// Frases idénticas en una sección: Decir no entra en bucle
// infinito buscando una distinta de la última.
func TestAcusesIdenticosNoCuelgan(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, "[recibo]\nSí, amo.\nSí, amo.\nSí, amo.\n"))
	if b == nil {
		t.Fatal("el banco debe cargar")
	}
	for i := 0; i < 5; i++ {
		hecho := make(chan string, 1)
		go func() { hecho <- b.Decir("recibo") }()
		select {
		case frase := <-hecho:
			if frase != "Sí, amo." {
				t.Fatalf("frase = %q", frase)
			}
		case <-time.After(2 * time.Second):
			t.Fatal("Decir se colgó con frases idénticas")
		}
	}
}

// El difusor no retiene su cerrojo durante SQLite: mientras
// Guardar espera, Suscribir/Desuscribir siguen entrando.
func TestDifusorNoRetieneCerrojoDuranteSQLite(t *testing.T) {
	ob, err := AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	d := NuevoDifusor()
	d.FijarOutbox(ob)
	ob.mu.Lock() // Guardar quedará esperando aquí
	publicado := make(chan struct{})
	go func() {
		d.Publicar(Evento{Tipo: "alerta", Titulo: "prueba"})
		close(publicado)
	}()
	time.Sleep(50 * time.Millisecond) // Publicar ya entró en Guardar
	suscrito := make(chan chan Evento, 1)
	go func() { suscrito <- d.Suscribir() }()
	select {
	case ch := <-suscrito:
		d.Desuscribir(ch)
	case <-time.After(2 * time.Second):
		ob.mu.Unlock()
		t.Fatal("Suscribir quedó bloqueado por el cerrojo del difusor durante SQLite")
	}
	ob.mu.Unlock()
	select {
	case <-publicado:
	case <-time.After(2 * time.Second):
		t.Fatal("Publicar no terminó al soltar la outbox")
	}
}
