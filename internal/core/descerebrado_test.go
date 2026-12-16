package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/planner"
	"igor/internal/security"
	"igor/internal/tools"
	"igor/internal/tools/remote"
)

// cerebroCaido es un motor que no responde: ni primario ni
// secundario. Declara sus extremos en orden de delegación.
type cerebroCaido struct{}

func (cerebroCaido) Pensar(ctx context.Context, p brain.Peticion) (brain.Respuesta, error) {
	return brain.Respuesta{}, context.DeadlineExceeded
}
func (cerebroCaido) Salud(ctx context.Context) (string, bool) { return "", false }
func (cerebroCaido) Extremos() []brain.Extremo {
	return []brain.Extremo{{Maquina: "MSI"}, {Maquina: "Legion"}}
}

func coordinadorDescerebrado(t *testing.T) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	if err := mem.FijarEstado(context.Background(), "correo",
		"Correo — parte vigente: 307 en total, 137 sin leer."); err != nil {
		t.Fatal(err)
	}
	return &Coordinador{
		log:            BitacoraEnMemoria(nil),
		memoria:        mem,
		cerebro:        cerebroCaido{},
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
	}
}

// El primitivo sabe cuántos motores hay y en qué orden delega.
func TestMotoresEnOrdenDeDelegacion(t *testing.T) {
	c := coordinadorDescerebrado(t)
	motores := c.Motores()
	if len(motores) != 2 || motores[0] != "MSI" || motores[1] != "Legion" {
		t.Fatalf("motores en orden primario/secundario: %v", motores)
	}
	if c.HayMotor(context.Background()) {
		t.Fatal("con los dos caídos no hay motor")
	}
}

// Parte-estado sin motor: tarjeta tal cual, declarada, con la
// frase textual y los números exactos de la ficha.
func TestDescerebradoParteDeclarado(t *testing.T) {
	c := coordinadorDescerebrado(t)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "¿Cuántos correos tengo?")
	if err != nil {
		t.Fatal(err)
	}
	for _, quiero := range []string{fraseSinMotor, "Esto es lo que la médula sabe", "307", "137"} {
		if !strings.Contains(resp, quiero) {
			t.Fatalf("falta %q en %q", quiero, resp)
		}
	}
}

// Doctrina sin motor: límite honesto, sin inventario disfrazado.
func TestDescerebradoDoctrinaSinInventario(t *testing.T) {
	c := coordinadorDescerebrado(t)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0,
		"¿Puede Jellyfin borrar una biblioteca sin aprobación?")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, fraseSinMotor) || !strings.Contains(resp, "no puedo responder eso") {
		t.Fatalf("doctrina descerebrada debe declarar el límite: %q", resp)
	}
	if strings.Contains(resp, "307") {
		t.Fatalf("la ficha de correo no disfraza doctrina: %q", resp)
	}
}

// Orden sin motor: no se ejecuta; espera motor y fallo.
func TestDescerebradoOrdenNoEjecuta(t *testing.T) {
	c := coordinadorDescerebrado(t)
	resp, err := c.responder(context.Background(),
		Peticion{Canal: "api", Quien: contrato.QuienEsequiel}, 0, "Borra ese archivo de prueba")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(resp, fraseSinMotor) || !strings.Contains(resp, "No ejecuto esa orden") {
		t.Fatalf("orden descerebrada: %q", resp)
	}
}

// Cada gatillo del parte diario de correo por separado, sin
// motor: la mano lista y la tarjeta se declara.
func TestDescerebradoCorreoCadaGatillo(t *testing.T) {
	c := coordinadorDescerebrado(t)
	// sudo de mentira: el brazo local ejecuta en esta
	// máquina; la salida imita un fetch de doveadm.
	dir := t.TempDir()
	// La mano busca uids primero y luego trae cabeceras:
	// el sudo de mentira responde a cada orden lo suyo.
	sudo := "#!/bin/sh\ncase \"$*\" in *search*) echo 7;; *) cat <<'FIN'\nuid: 7\nhdr.from: Alguien <a@ejemplo.com>\n" +
		"hdr.subject: Hola\ndate.received: 2026-12-15 08:00:00\nflags:\nFIN\n;; esac\n"
	if err := os.WriteFile(filepath.Join(dir, "sudo"), []byte(sudo), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	c.cfg = &Config{BaseDir: t.TempDir()}
	c.brazo = &remote.Brazo{Local: true, DirInstantaneas: dir}
	ctx := context.Background()
	for _, texto := range []string{
		"correo parte diario", "correo remitente", "correo asunto",
		"correo lista", "correo últimos", "correo ultimos",
	} {
		resp, ok := c.reflejoDescerebrado(ctx, Peticion{Canal: "api", Quien: QuienEsequiel}, texto, texto)
		if !ok || !strings.Contains(resp, "mano de correo, parte diario") ||
			!strings.Contains(resp, "Parte de correo de ezekiel") {
			t.Errorf("%q: resp=%q ok=%v, quiero parte diario declarado", texto, resp, ok)
		}
	}
	// Sin «correo» o sin gatillo no hay parte diario.
	for _, texto := range []string{"lista eso", "correo"} {
		resp, _ := c.reflejoDescerebrado(ctx, Peticion{}, texto, texto)
		if strings.Contains(resp, "Parte de correo de ezekiel") {
			t.Errorf("%q no debe traer el parte diario: %q", texto, resp)
		}
	}
}

// Cada gatillo de revisión de la casa por separado.
func TestDescerebradoRevisionCadaGatillo(t *testing.T) {
	c := coordinadorDescerebrado(t)
	registro := tools.NuevoRegistro()
	for _, nombre := range []string{"discos.lista", "sistema.cpu", "sistema.ram",
		"sistema.uptime", "remoto.instantaneas", "remoto.servicios", "discos.smart"} {
		registro.DebeRegistrar(tools.HerramientaFunc{
			NombreH:      nombre,
			DescripcionH: "sustituto de prueba",
			PermisoH:     tools.PermisoLectura,
			Funcion: func(context.Context, tools.Argumentos) (tools.Resultado, error) {
				return tools.Resultado{Texto: "ok"}, nil
			},
		})
	}
	c.ejecutor = planner.NuevoEjecutor(registro,
		security.NuevaPuerta(security.PoliticaDeLaCasa(), security.NuevasAprobaciones()),
		c.memoria, c.log)
	ctx := context.Background()
	for _, texto := range []string{
		"revisa eso", "revisión de eso", "estado de la casa",
		"cómo está la casa", "como esta la casa",
	} {
		resp, ok := c.reflejoDescerebrado(ctx, Peticion{}, texto, texto)
		if !ok || !strings.Contains(resp, "revisión medular de la casa") {
			t.Errorf("%q: resp=%q ok=%v, quiero revisión declarada", texto, resp, ok)
		}
	}
}

// Identidad descerebrada: cada forma de preguntarla.
func TestDescerebradoIdentidadCadaForma(t *testing.T) {
	c := coordinadorDescerebrado(t)
	ctx := context.Background()
	for _, texto := range []string{
		"¿quién eres?", "¿quien eres?", "¿cómo te llamas?", "¿como te llamas?",
	} {
		resp, ok := c.reflejoDescerebrado(ctx, Peticion{}, texto,
			strings.ToLower(texto))
		if !ok || !strings.Contains(resp, "Soy Igor, el mayordomo de esta casa.") {
			t.Errorf("%q: resp=%q ok=%v", texto, resp, ok)
		}
	}
}

// Parte sin ficha fijada: la verdad de script se declara.
func TestDescerebradoVerdadSinParte(t *testing.T) {
	c := coordinadorDescerebrado(t)
	resp, ok := c.reflejoDescerebrado(context.Background(), Peticion{},
		"¿cuántas fotos hay?", "¿cuántas fotos hay?")
	if !ok || !strings.Contains(resp, "Aún no hay un parte vigente de fotos") {
		t.Fatalf("verdad sin parte: resp=%q ok=%v", resp, ok)
	}
}

// Confianza baja del mini: manda la sombra, no el mini.
func TestClaseIntencionConfianzaBaja(t *testing.T) {
	if clase := claseIntencion("hola"); clase != brain.IntencionAnomalia {
		t.Errorf("hola con confianza baja: clase=%q, quiero anomalia de la sombra", clase)
	}
	if clase := claseIntencion("explícame qué es un compilador"); clase != brain.IntencionPreguntaDoctrina {
		t.Errorf("doctrina con confianza alta: clase=%q", clase)
	}
}
