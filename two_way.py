#!/usr/bin/env python3
# Parche two_way — el patrón de los dos carriles.
# Se aplica DESPUÉS de acuses.py (sobre 2781f27).
#
# Fallo suyo (2026-12-01): cablear el banco de acuses. El
# patrón, como quedó diseñado: carril 1, el acuse de recibo sale
# AL INSTANTE desde el banco de frases fijas (0 tokens, sin
# modelo); carril 2, la respuesta se genera por el cauce de
# siempre. La costura natural es el enrutador: está entre todos
# los canales y el coordinador, y ya tiene el difusor en la
# mano. Al entrar una petición, el enrutador sortea el acuse de
# [recibo] y lo publica como evento (tipo «acuse») ANTES de
# llamar al coordinador; el cliente que escucha /eventos lo oye
# antes de que la respuesta exista. Sin banco en memory/, no
# hay acuse y todo sigue como hoy — y el arranque lo declara.
#
# La lectura del banco corta las marcas [L]/[R] al leer: son
# procedencia, no se dicen. La rotación nunca repite la última
# frase de la sección. Las demás secciones (en-proceso,
# sin-resultado, entrega, peligro) quedan leídas y listas;
# sus ganchos son refinado posterior, no esta rebanada.
#
# Uso: python3 two_way.py <raiz-del-repo>
# Los archivos nuevos se crean solo si no existen; cada par
# old/new debe ocurrir EXACTAMENTE una vez. Si algo no cuadra,
# el script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

NUEVOS = {
    "internal/communication/acuses.go": '''// El banco de acuses: frases fijas de PERSONALITY para el
// patrón de los dos carriles. El acuse sale al instante, sin
// modelo (0 tokens); la respuesta se genera por el otro carril.
package communication

import (
	"math/rand/v2"
	"os"
	"regexp"
	"strings"
	"sync"
)

// marcaProcedencia es la marca al final de una frase del banco
// ([L — ...] literal, [R — ...] registro): es metadato del
// archivo, NO se dice. Se corta al leer.
var marcaProcedencia = regexp.MustCompile(`\\s*\\[[LR][^\\]]*\\]\\s*$`)

// BancoAcuses es el banco leído de memory/acuses_igor.txt:
// secciones de frases cortas (recibo, en-proceso, sin-resultado,
// entrega, peligro). La rotación nunca repite la última frase
// dicha de una sección, para que Igor no suene a disco rayado.
type BancoAcuses struct {
	mu        sync.Mutex
	secciones map[string][]string
	ultimas   map[string]string
}

// CargarBancoAcuses lee el banco de la ruta dada. Si el archivo
// no está o no se puede leer, devuelve nil: sin banco no hay
// acuses y el patrón de los dos carriles queda apagado — el
// hueco lo declara el arranque, no esta lectura.
func CargarBancoAcuses(ruta string) *BancoAcuses {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil
	}
	b := &BancoAcuses{
		secciones: map[string][]string{},
		ultimas:   map[string]string{},
	}
	seccion := ""
	for _, linea := range strings.Split(string(datos), "\\n") {
		linea = strings.TrimSpace(linea)
		if linea == "" || strings.HasPrefix(linea, "#") {
			continue
		}
		if strings.HasPrefix(linea, "[") && strings.HasSuffix(linea, "]") {
			seccion = strings.TrimSpace(linea[1 : len(linea)-1])
			continue
		}
		if seccion == "" {
			continue
		}
		if frase := marcaProcedencia.ReplaceAllString(linea, ""); frase != "" {
			b.secciones[seccion] = append(b.secciones[seccion], frase)
		}
	}
	if len(b.secciones) == 0 {
		return nil
	}
	return b
}

// Total cuenta las frases de todas las secciones.
func (b *BancoAcuses) Total() int {
	if b == nil {
		return 0
	}
	n := 0
	for _, frases := range b.secciones {
		n += len(frases)
	}
	return n
}

// Decir sortea una frase de la sección, sin repetir la última
// dicha de esa sección (si la sección tiene más de una). Banco
// nil o sección vacía: cadena vacía — el que llama sigue sin
// acuse, como si el patrón no existiera.
func (b *BancoAcuses) Decir(seccion string) string {
	if b == nil {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	frases := b.secciones[seccion]
	if len(frases) == 0 {
		return ""
	}
	frase := frases[rand.IntN(len(frases))]
	for len(frases) > 1 && frase == b.ultimas[seccion] {
		frase = frases[rand.IntN(len(frases))]
	}
	b.ultimas[seccion] = frase
	return frase
}
''',
    "internal/communication/acuses_test.go": '''package communication

import (
	"os"
	"path/filepath"
	"testing"
)

const bancoPrueba = `# comentario del banco
[recibo]
¡Sí, amo! [L — Igor 2008]
Enseguida, mi señor. [R]
A sus órdenes, mi señor. [R]

[peligro]
¡No, amo! ¡El cohete va a...! [L — Igor 2008, solo ante peligro]
`

func escribirBanco(t *testing.T, contenido string) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "acuses_igor.txt")
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// El banco se lee por secciones y las marcas de procedencia se
// cortan: lo que Igor dice nunca lleva el [L ...] detrás.
func TestBancoAcusesLeeYCortaMarcas(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, bancoPrueba))
	if b == nil {
		t.Fatal("el banco de prueba debe cargar")
	}
	if b.Total() != 4 {
		t.Fatalf("4 frases en total: %d", b.Total())
	}
	if frase := b.Decir("peligro"); frase != "¡No, amo! ¡El cohete va a...!" {
		t.Fatalf("la frase sale sin marca: %q", frase)
	}
	if frase := b.Decir("no-existe"); frase != "" {
		t.Fatalf("sección desconocida, cadena vacía: %q", frase)
	}
}

// La rotación nunca repite la última frase dicha de la sección.
func TestBancoAcusesNoRepiteLaUltima(t *testing.T) {
	b := CargarBancoAcuses(escribirBanco(t, bancoPrueba))
	anterior := ""
	for i := 0; i < 100; i++ {
		frase := b.Decir("recibo")
		if frase == "" {
			t.Fatal("recibo no puede salir vacío")
		}
		if frase == anterior {
			t.Fatalf("repitió la última: %q", frase)
		}
		anterior = frase
	}
}

// Sin archivo no hay banco, y el banco nil se comporta: Decir
// devuelve vacío y Total cero, para que el enrutador siga sin
// acuse como si el patrón no existiera.
func TestBancoAcusesAusente(t *testing.T) {
	if b := CargarBancoAcuses(filepath.Join(t.TempDir(), "no-esta.txt")); b != nil {
		t.Fatal("sin archivo, banco nil")
	}
	var b *BancoAcuses
	if b.Decir("recibo") != "" || b.Total() != 0 {
		t.Fatal("el banco nil calla y cuenta cero")
	}
}
''',
}

PARES = {
    "internal/communication/events.go": [
        (
            '\tTipo    string    `json:"tipo"` // alerta | trabajo | instantanea | sistema',
            '\tTipo    string    `json:"tipo"` // alerta | trabajo | instantanea | sistema | acuse',
        ),
    ],
    "internal/communication/router.go": [
        (
            """type Enrutador struct {
	coordinador *core.Coordinador
	difusor     *Difusor
}""",
            """type Enrutador struct {
	coordinador *core.Coordinador
	difusor     *Difusor
	banco       *BancoAcuses
}""",
        ),
        (
            """// Atender mueve una petición por el flujo completo y devuelve la
// respuesta para el canal.
func (e *Enrutador) Atender(ctx context.Context, p PeticionEntrante) RespuestaSaliente {
	texto, err := e.coordinador.Atender(ctx, p.ComoPeticion(), p.Texto)""",
            """// FijarBanco carga el banco de acuses del patrón de los dos
// carriles. Sin banco, Atender no acusa: responde como siempre.
func (e *Enrutador) FijarBanco(b *BancoAcuses) { e.banco = b }

// Atender mueve una petición por el flujo completo y devuelve la
// respuesta para el canal.
func (e *Enrutador) Atender(ctx context.Context, p PeticionEntrante) RespuestaSaliente {
	// Carril 1 del patrón de los dos carriles: el acuse de
	// recibo sale al instante por el difusor, desde el banco,
	// sin modelo. Carril 2: la respuesta, por el cauce de
	// siempre. El cliente que escucha eventos oye a Igor
	// acusar recibo antes de que la respuesta exista.
	if frase := e.banco.Decir("recibo"); frase != "" {
		e.difusor.Publicar(Evento{Tipo: "acuse", Titulo: frase, Detalle: "recibo"})
	}
	texto, err := e.coordinador.Atender(ctx, p.ComoPeticion(), p.Texto)""",
        ),
    ],
    "cmd/igor/main.go": [
        (
            """	"os/signal"
	"syscall\"""",
            """	"os/signal"
	"path/filepath"
	"syscall\"""",
        ),
        (
            """	enrutador := communication.NuevoEnrutador(ig.Coordinador, difusor)
	servidor := api.NuevoServidor(ig, enrutador, difusor)""",
            """	enrutador := communication.NuevoEnrutador(ig.Coordinador, difusor)
	// El banco de acuses (patrón de los dos carriles): si
	// memory/acuses_igor.txt está en la base, el enrutador acusa
	// recibo al instante por el difusor, sin pasar por el
	// modelo. Sin archivo no hay acuses, y el arranque lo dice.
	if banco := communication.CargarBancoAcuses(filepath.Join(ig.Cfg.DirMemoria(), "acuses_igor.txt")); banco != nil {
		enrutador.FijarBanco(banco)
		ig.Log.Info("banco de acuses cargado: %d frases", banco.Total())
	} else {
		ig.Log.Aviso("sin banco de acuses en memory/: los dos carriles quedan apagados")
	}
	servidor := api.NuevoServidor(ig, enrutador, difusor)""",
        ),
    ],
    "deploy/INSTALACION.md": [
        (
            "      memory/              el libro de la casa (IDENTITY, PERSONALITY, HOUSE…)",
            "      memory/              el libro de la casa (IDENTITY, PERSONALITY, HOUSE, acuses_igor…)",
        ),
    ],
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, contenido in NUEVOS.items():
        ruta = raiz / ruta_rel
        if ruta.exists():
            if ruta.read_text(encoding="utf-8") == contenido:
                print(f"ok    {ruta_rel} ya estaba, idéntico")
            else:
                print(f"FALLO {ruta_rel}: ya existe con OTRO contenido; no se pisa.")
                fallos += 1
            continue
        ruta.write_text(contenido, encoding="utf-8")
        print(f"ok    {ruta_rel} creado")
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        tocado = False
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            tocado = True
            print(f"ok    {ruta_rel} par {i}")
        if tocado and fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    if fallos:
        print(f"\n{fallos} fallos: revisar antes de seguir.")
        return 1
    print("\ntwo_way aplicado: el acuse sale por un carril, la respuesta por el otro.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
