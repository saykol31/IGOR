package memory

import (
	"context"
	"database/sql"
	"testing"
	"time"
)

// G: la comprobación de época y la escritura son un solo
// acto. La escritura queda encolada detrás de otra que
// ocupa el cauce; mientras espera, el cercado sube por
// encima de su época; al llegar su turno, el mensaje NO
// aterriza. Con la comprobación fuera del encargo, esta
// misma escena dejaba el mensaje dentro.
func TestEpocaSeCompruebaDentroDelEncargo(t *testing.T) {
	a := abrirPrueba(t)
	ctx := context.Background()
	conv, err := a.NuevaConversacion(ctx, "prueba|g")
	if err != nil {
		t.Fatal(err)
	}
	// El cauce se ocupa con una escritura que no suelta
	// hasta que la prueba lo diga.
	ocupando := make(chan struct{})
	soltar := make(chan struct{})
	go func() {
		_ = a.escribir(ctx, func(db *sql.DB) error {
			close(ocupando)
			<-soltar
			return nil
		})
	}()
	<-ocupando
	// La escritura cercada se encola detrás.
	resultado := make(chan error, 1)
	go func() {
		_, err := a.AnotarMensajeConEpoca(ctx, 1, conv, "igor", "palabras del cerebro vigente al comprobar")
		resultado <- err
	}()
	// Tiempo a que se encole, y el cercado sube.
	time.Sleep(100 * time.Millisecond)
	a.FijarEpocaMinima(2)
	close(soltar)
	if err := <-resultado; err == nil {
		t.Fatal("la escritura con época vieja debió ser rechazada al llegar su turno")
	}
	msgs, err := a.UltimosMensajes(ctx, conv, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("el mensaje de la época relevada no debió aterrizar: %v", msgs)
	}
}
