package core

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/tools/remote"
)

// La cirugía del reloj para Jellyfin (2026-12-05): el
// contenido del catálogo se responde del parte vigente,
// por la médula; la línea del servicio se dice tal cual;
// y el ciclo que fija el parte lo refresca en cada
// pasada, como el de fotos tras su cirugía.

func coordinadorConParteMultimedia(t *testing.T, cerebro *cerebroCapturador) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	if err := mem.FijarEstado(context.Background(), "multimedia",
		"Multimedia en Jellyfin — parte vigente del inventario del 2026-12-01: 850 películas, 40 series con 900 episodios, 0 canciones y 12 otros vídeos."); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
	}
	if cerebro != nil {
		c.cerebro = cerebro
	}
	return c
}

// Rebanada 3 (2026-12-14): parte-estado sube como
// ficha-dato y el motor lo dice con sus palabras.
func TestParteMultimediaRespondeConFichaDato(t *testing.T) {
	falso := &cerebroCapturador{}
	c := coordinadorConParteMultimedia(t, falso)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cuántas películas hay en jellyfin?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("con motor, responde el motor desde la ficha: %q", resp)
	}
	if !strings.Contains(falso.sistema, "850 películas") {
		t.Fatalf("la ficha multimedia con su número exacto debe subir al motor: %q", falso.sistema)
	}
}

func TestSinParteMultimediaRespondeDeScript(t *testing.T) {
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	c := &Coordinador{
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
	}
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿qué series hay en jellyfin?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, "Aún no hay un parte vigente del multimedia") {
		t.Fatalf("sin parte, la verdad de script: %q", resp)
	}
}

func TestPreguntaDeMultimediaClasifica(t *testing.T) {
	for _, q := range []string{
		"¿cuántas películas hay en jellyfin?",
		"¿qué series tiene jellyfin?",
		"¿cuántos episodios hay en el multimedia?",
		"¿qué hay en la biblioteca de jellyfin?",
	} {
		if !preguntaDeMultimedia(q) {
			t.Errorf("debía clasificar como multimedia: %q", q)
		}
	}
	for _, q := range []string{
		"¿está jellyfin arriba?",
		"¿cómo está jellyfin?",
		"¿cuál es la ip de jellyfin?",
		"¿cómo está la casa?",
	} {
		if preguntaDeMultimedia(q) {
			t.Errorf("no debía clasificar como multimedia: %q", q)
		}
	}
}

// Rebanada 3 (2026-12-14): la línea de Jellyfin sube
// como ficha-dato del tablero; ya no se enseña cruda
// con motor presente.
func TestLineaJellyfinSubeComoFichaDato(t *testing.T) {
	llamadas := 0
	falso := &cerebroCapturador{}
	c := coordinadorConTablero(t, falso, &llamadas)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿cómo está jellyfin?")
	if err != nil {
		t.Fatal(err)
	}
	if resp != "Son las tres." {
		t.Fatalf("con motor, responde el motor desde la ficha: %q", resp)
	}
	if !strings.Contains(falso.sistema, "- jellyfin: activo — responde") {
		t.Fatalf("la línea medida de Jellyfin debe subir al motor: %q", falso.sistema)
	}
}

func TestTextoParteMultimedia(t *testing.T) {
	inv := contrato.InventarioMultimedia{
		Fecha: "2026-12-01T19:59:05-06:00", Peliculas: 850, Series: 40,
		Episodios: 900, Canciones: 0, Videos: 12,
		Bibliotecas: []contrato.BibliotecaJellyfin{
			{Nombre: "Peliculas", Tipo: "movies", Elementos: 850},
			{Nombre: "Series", Tipo: "tvshows", Elementos: 940},
		},
	}
	s := textoParteMultimedia(inv)
	for _, cacho := range []string{"2026-12-01", "850 películas", "40 series", "900 episodios", "«Peliculas»", "940 elementos"} {
		if !strings.Contains(s, cacho) {
			t.Errorf("al parte le falta %q: %s", cacho, s)
		}
	}
}

func TestProcesarMultimediaRefijaElParte(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	inv := contrato.InventarioMultimedia{
		Fecha: "2026-12-05T18:30:00-06:00", Maquina: "omv",
		Peliculas: 850, Series: 40, Episodios: 900,
		Bibliotecas: []contrato.BibliotecaJellyfin{
			{Nombre: "Peliculas", Tipo: "movies", Elementos: 850},
		},
	}
	datos, err := json.Marshal(inv)
	if err != nil {
		t.Fatal(err)
	}
	nombre := "multimedia-20261205-183000.json"
	if err := os.WriteFile(filepath.Join(dir, nombre), datos, 0o644); err != nil {
		t.Fatal(err)
	}
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer mem.Cerrar()
	if err := mem.MarcarProcesado(ctx, "multimedia", nombre); err != nil {
		t.Fatal(err)
	}
	c := &Coordinador{
		memoria:        mem,
		log:            BitacoraEnMemoria(nil),
		brazo:          &remote.Brazo{Local: true, DirInstantaneas: dir},
		conversaciones: map[string]int64{},
	}
	if _, err := c.ProcesarMultimedia(ctx); err != nil {
		t.Fatal(err)
	}
	parte, err := mem.Estado(ctx, "multimedia")
	if err != nil {
		t.Fatal(err)
	}
	if parte != textoParteMultimedia(inv) {
		t.Fatalf("el parte debió refijarse del inventario ya procesado:\n%q", parte)
	}
}
