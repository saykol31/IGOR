package files

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// Familia 7 (bajas): la raíz «/» cubre a sus hijos; antes el
// prefijo «//» dejaba fuera todo lo que cuelga de la raíz del
// sistema.
func TestJaulaRaizBarraCubreHijos(t *testing.T) {
	raices := Raices{"/"}
	if !raices.Permitida("/etc") {
		t.Fatal("la raíz / debe cubrir /etc")
	}
	acc, err := raices.Abrir("/etc")
	if err != nil {
		t.Fatalf("abrir /etc bajo la raíz /: %v", err)
	}
	defer acc.Cerrar()
	if acc.Rel != "etc" || acc.Base != "/etc" {
		t.Fatalf("acceso bajo /: Rel=%q Base=%q", acc.Rel, acc.Base)
	}
	if got := acc.Mostrar("etc/hostname"); got != "/etc/hostname" {
		t.Fatalf("Mostrar bajo /: %q", got)
	}
}

// Familia 7: la ruta vacía no es el directorio de trabajo, ni
// como ruta pedida ni como raíz permitida.
func TestJaulaRutaVaciaNoEsCwd(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if (Raices{wd}).Permitida("") {
		t.Fatal("la ruta vacía no debe pasar como si fuera el cwd")
	}
	if acc, err := (Raices{wd}).Abrir(""); err == nil {
		acc.Cerrar()
		t.Fatal("abrir la ruta vacía debió ser error, no el cwd")
	}
	if (Raices{""}).Permitida(filepath.Join(wd, "algo.txt")) {
		t.Fatal("una raíz vacía no debe conceder el cwd")
	}
}

// Familia 7: con dos raíces, la segunda también abre, y una
// hermana con el mismo prefijo de texto no pasa.
func TestJaulaSegundaRaiz(t *testing.T) {
	base := t.TempDir()
	uno := filepath.Join(base, "uno")
	dos := filepath.Join(base, "dos")
	hermana := filepath.Join(base, "uno2")
	for _, d := range []string{uno, dos, hermana} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	objetivo := filepath.Join(dos, "foto.jpg")
	if err := os.WriteFile(objetivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	raices := Raices{uno, dos}
	if !raices.Permitida(objetivo) {
		t.Fatal("lo que cae en la segunda raíz debe pasar")
	}
	acc, err := raices.Abrir(objetivo)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	if acc.Rel != "foto.jpg" {
		t.Fatalf("Rel en la segunda raíz: %q", acc.Rel)
	}
	if raices.Permitida(filepath.Join(hermana, "foto.jpg")) {
		t.Fatal("uno2 no cae en uno: el prefijo de texto no es la jaula")
	}
}

// Familia 7: Mostrar recorta por segmento, no por prefijo de
// texto: «foto2» no cuelga de «foto».
func TestMostrarRecortaPorSegmentoNoPorPrefijo(t *testing.T) {
	acc := &Acceso{Rel: "foto", Base: "/casa/foto"}
	casos := map[string]string{
		"foto":        "/casa/foto",
		"foto/a.jpg":  "/casa/foto/a.jpg",
		"foto2/b.jpg": "/casa/foto2/b.jpg",
		"otra/c.jpg":  "/casa/otra/c.jpg",
		".":           "/casa",
	}
	for camino, esperado := range casos {
		if got := acc.Mostrar(camino); got != esperado {
			t.Errorf("Mostrar(%q) = %q, esperado %q", camino, got, esperado)
		}
	}
	raiz := &Acceso{Rel: ".", Base: "/casa"}
	if got := raiz.Mostrar("foto/a.jpg"); got != "/casa/foto/a.jpg" {
		t.Errorf("Mostrar desde la raíz: %q", got)
	}
	if got := raiz.Mostrar("."); got != "/casa" {
		t.Errorf("Mostrar la raíz misma: %q", got)
	}
}

// Familia 7: el patrón vacío no casa con todo: es error.
func TestBuscarPatronVacioEsError(t *testing.T) {
	raiz := t.TempDir()
	if err := os.WriteFile(filepath.Join(raiz, "foto.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	if _, err := acc.Buscar("", 10); err == nil {
		t.Fatal("buscar con patrón vacío debió ser error, no casar todo")
	}
}

// Familia 7: un enlace roto o que escapa no sale como hallazgo
// y se cuenta; el enlace a un archivo real de dentro sí sale, y
// el enlace a un directorio no sale como archivo.
func TestBuscarEnlaceRotoNoSaleYSeCuenta(t *testing.T) {
	base := t.TempDir()
	raiz := filepath.Join(base, "raiz")
	fuera := filepath.Join(base, "fuera")
	if err := os.MkdirAll(filepath.Join(raiz, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(fuera, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "real-foto.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fuera, "secreto.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	enlaces := map[string]string{
		"roto-foto.jpg":   "no-existe.jpg",
		"fuera-foto.jpg":  filepath.Join(fuera, "secreto.jpg"),
		"dentro-foto.jpg": "real-foto.jpg",
		"dir-foto":        "sub",
	}
	for nombre, destino := range enlaces {
		if err := os.Symlink(destino, filepath.Join(raiz, nombre)); err != nil {
			t.Fatal(err)
		}
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Buscar("foto", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rutas) != 2 {
		t.Fatalf("solo el real y el enlace de dentro: %v", res.Rutas)
	}
	for _, ruta := range res.Rutas {
		if strings.Contains(ruta, "roto") || strings.Contains(ruta, "fuera") || strings.Contains(ruta, "dir-foto") {
			t.Fatalf("enlace roto/fuera/directorio en los hallazgos: %v", res.Rutas)
		}
	}
	if res.Ilegibles != 2 {
		t.Fatalf("roto y fuera se cuentan ilegibles: %+v", res)
	}
}

// Familia 7: llegar justo al límite no es truncar; truncado es
// que quede otro hallazgo sin mirar.
func TestBuscarLimiteExactoNoTrunca(t *testing.T) {
	raiz := t.TempDir()
	for _, n := range []string{"a-foto.jpg", "b-foto.jpg"} {
		if err := os.WriteFile(filepath.Join(raiz, n), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Buscar("foto", 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Rutas) != 2 || res.Truncado {
		t.Fatalf("límite exacto no trunca: %+v", res)
	}
}

// Familia 7: sin hallazgos, «rutas» es [] y no null.
func TestBuscarSinResultadosRutasNoNulas(t *testing.T) {
	raiz := t.TempDir()
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	res, err := acc.Buscar("foto", 10)
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(crudo), `"rutas":[]`) {
		t.Fatalf("rutas sin hallazgos debe ser []: %s", crudo)
	}
}

// Familia 7: los archivos de cero bytes se excluyen de los
// grupos, pero contados, no en silencio; y «grupos» sin grupos
// es [] y no null.
func TestDuplicadosVaciosSeCuentan(t *testing.T) {
	raiz := t.TempDir()
	for _, n := range []string{"a.bin", "b.bin", "c.bin"} {
		if err := os.WriteFile(filepath.Join(raiz, n), nil, 0o644); err != nil {
			t.Fatal(err)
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
	if len(res.Grupos) != 0 {
		t.Fatalf("cero bytes no es grupo recuperable: %+v", res.Grupos)
	}
	if res.VaciosOmitidos != 3 {
		t.Fatalf("los vacíos se excluyeron sin contar: %+v", res)
	}
	crudo, err := json.Marshal(res)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(crudo), `"grupos":[]`) {
		t.Fatalf("grupos sin grupos debe ser []: %s", crudo)
	}
}

// Familia 7: si el archivo cambió entre el paseo y el hash, el
// hash del contenido nuevo no vale para el tamaño viejo; el
// intacto sí hashea.
func TestDuplicadosHashDeArchivoCambiadoNoVale(t *testing.T) {
	raiz := t.TempDir()
	ruta := filepath.Join(raiz, "a.bin")
	if err := os.WriteFile(ruta, []byte("contenido"), 0o644); err != nil {
		t.Fatal(err)
	}
	esperado, err := os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	acc, err := Raices{raiz}.Abrir(raiz)
	if err != nil {
		t.Fatal(err)
	}
	defer acc.Cerrar()
	h, _, err := acc.hashArchivo("a.bin", esperado)
	if err != nil {
		t.Fatalf("el intacto hashea: %v", err)
	}
	suma := sha256.Sum256([]byte("contenido"))
	if h != hex.EncodeToString(suma[:]) {
		t.Fatalf("hash del intacto: %s", h)
	}
	// Cambió de tamaño entre el paseo y el hash.
	if err := os.WriteFile(ruta, []byte("contenido distinto y más largo"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := acc.hashArchivo("a.bin", esperado); !errors.Is(err, errArchivoCambiado) {
		t.Fatalf("cambiado de tamaño debió declararse cambiado: %v", err)
	}
	// Mismo tamaño, otro contenido y otra modificación.
	esperado, err = os.Stat(ruta)
	if err != nil {
		t.Fatal(err)
	}
	mismo := []byte("contenido distinto y más largX")
	if err := os.WriteFile(ruta, mismo, 0o644); err != nil {
		t.Fatal(err)
	}
	despues := esperado.ModTime().Add(time.Hour)
	if err := os.Chtimes(ruta, despues, despues); err != nil {
		t.Fatal(err)
	}
	if _, _, err := acc.hashArchivo("a.bin", esperado); !errors.Is(err, errArchivoCambiado) {
		t.Fatalf("cambiado con el mismo tamaño debió declararse cambiado: %v", err)
	}
}

// Familia 7: el recorte de grupos es por recuperable, no por
// orden de hash: el grupo grande no se queda fuera porque su
// hash ordene el último.
func TestDuplicadosRecortePorRecuperable(t *testing.T) {
	raiz := t.TempDir()
	var grande string
	var hashGrande string
	for i := 0; ; i++ {
		grande = strings.Repeat(fmt.Sprintf("grande-%d-", i), 8000)
		suma := sha256.Sum256([]byte(grande))
		hashGrande = hex.EncodeToString(suma[:])
		if hashGrande > "f000" {
			break
		}
	}
	pequenos := []string{}
	for i := 0; len(pequenos) < 201; i++ {
		contenido := fmt.Sprintf("contenido-%d", i)
		suma := sha256.Sum256([]byte(contenido))
		if hex.EncodeToString(suma[:]) < hashGrande {
			pequenos = append(pequenos, contenido)
		}
	}
	for i, contenido := range pequenos {
		for _, sufijo := range []string{"a", "b"} {
			nombre := filepath.Join(raiz, fmt.Sprintf("dup-%03d-%s.bin", i, sufijo))
			if err := os.WriteFile(nombre, []byte(contenido), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, sufijo := range []string{"a", "b"} {
		nombre := filepath.Join(raiz, "grande-"+sufijo+".bin")
		if err := os.WriteFile(nombre, []byte(grande), 0o644); err != nil {
			t.Fatal(err)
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
	if len(res.Grupos) != 200 || !res.Truncado {
		t.Fatalf("techo de grupos declarado: %d grupos, truncado=%v", len(res.Grupos), res.Truncado)
	}
	if res.Grupos[0].Hash != hashGrande {
		t.Fatalf("el grupo de mayor recuperable va primero y no se recorta: primero=%s grande=%s",
			res.Grupos[0].Hash, hashGrande)
	}
	if res.Grupos[0].Recuperable != uint64(len(grande)) {
		t.Fatalf("recuperable del grupo grande: %d, esperado %d", res.Grupos[0].Recuperable, len(grande))
	}
}

// Familia 7: dos sparse idénticos no liberan su tamaño lógico:
// lo asignado en disco es cero.
func TestDuplicadosSparseNoSobreestima(t *testing.T) {
	raiz := t.TempDir()
	for _, n := range []string{"a.bin", "b.bin"} {
		f, err := os.Create(filepath.Join(raiz, n))
		if err != nil {
			t.Fatal(err)
		}
		if err := f.Truncate(1024 * 1024); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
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
	if len(res.Grupos) != 1 {
		t.Fatalf("el par sparse es un grupo: %+v", res.Grupos)
	}
	if res.Grupos[0].Recuperable != 0 {
		t.Fatalf("sparse: recuperable %d, esperado 0 (nada asignado)", res.Grupos[0].Recuperable)
	}
}

// Familia 7: sparse contra copia escrita de los mismos ceros:
// quedarse con el sparse libera lo asignado a la copia.
func TestDuplicadosSparseContraEscrito(t *testing.T) {
	raiz := t.TempDir()
	f, err := os.Create(filepath.Join(raiz, "sparse.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(1024 * 1024); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(raiz, "escrito.bin"), make([]byte, 1024*1024), 0o644); err != nil {
		t.Fatal(err)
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
	if len(res.Grupos) != 1 || res.Grupos[0].Recuperable != 1024*1024 {
		t.Fatalf("sparse contra escrito: %+v", res.Grupos)
	}
}
