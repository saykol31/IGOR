package files

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Repasada (medias, herramientas): la búsqueda tiene techo propio
// aunque el llamador pida un límite enorme, y al tocarlo declara
// truncado en vez de devolver miles de rutas.
func TestBuscarTechoDeResultados(t *testing.T) {
	raiz := t.TempDir()
	for i := 0; i < 1000+5; i++ {
		nombre := filepath.Join(raiz, fmt.Sprintf("foto-%04d.jpg", i))
		if err := os.WriteFile(nombre, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Buscar("foto", 100000)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rutas) > 1000 {
		t.Fatalf("búsqueda sin techo: %d rutas con límite pedido 100000", len(res.Rutas))
	}
	if !res.Truncado {
		t.Fatalf("al tocar el techo debió declararse truncado: %d rutas", len(res.Rutas))
	}
}

// Repasada: el informe de duplicados también tiene techo de
// grupos y lo declara truncado; no devuelve el árbol entero.
func TestDuplicadosTechoDeGrupos(t *testing.T) {
	raiz := t.TempDir()
	for i := 0; i < 200+5; i++ {
		contenido := []byte(fmt.Sprintf("contenido-%d", i))
		for _, sufijo := range []string{"a", "b"} {
			nombre := filepath.Join(raiz, fmt.Sprintf("dup-%04d-%s.bin", i, sufijo))
			if err := os.WriteFile(nombre, contenido, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Duplicados()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Grupos) > 200 {
		t.Fatalf("duplicados sin techo: %d grupos", len(res.Grupos))
	}
	if !res.Truncado {
		t.Fatalf("al tocar el techo de grupos debió declararse truncado: %d grupos", len(res.Grupos))
	}
}
