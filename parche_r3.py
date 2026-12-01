#!/usr/bin/env python3
# Parche R-3 — Blindaje: SSH sin inyección y con huella
# (plan_rebanadas_revision.md). Se aplica DESPUÉS de parche_r2.py.
#
# 1) tools/remote/snapshots.go: el nombre de instantánea se valida
#    contra el formato exacto que genera la casa
#    (instantanea-AAAAMMDD-HHMMSS.json, el de NombreInstantanea):
#    lista blanca de caracteres y forma. Nada de texto libre en el
#    comando remoto.
# 2) tools/remote/ssh.go: fuera StrictHostKeyChecking=accept-new.
#    La huella SHA256 esperada vive en la configuración
#    (IGOR_SSH_HUELLA, la de HOUSE.md) y se comprueba ANTES de
#    conectar contra el known_hosts PROPIO de Igor
#    (IGOR_SSH_KNOWN_HOSTS; por defecto data/known_hosts de la
#    base); ssh corre en modo estricto contra ese archivo. Sin
#    huella fijada no hay SSH.
# 3) tools/remote/remote.go + core/lifecycle.go: los dos campos
#    nuevos del Brazo y su cableado por entorno.
# 4) tools/remote/remote_test.go (archivo nuevo): pruebas de la
#    lista blanca y de la huella.
#
# Uso: python3 parche_r3.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "internal/tools/remote/remote.go": [
        (
            """\t// Local indica que las instantáneas se leen del disco local
\t// (cuando Igor corre en la misma máquina que el recolector).
\tLocal bool
}""",
            """\t// Local indica que las instantáneas se leen del disco local
\t// (cuando Igor corre en la misma máquina que el recolector).
\tLocal bool
\t// HuellaSSH es la huella SHA256 esperada de la llave de la
\t// máquina destino (la de HOUSE.md): sin ella no hay SSH (R-3).
\tHuellaSSH string
\t// ArchivoHosts es el known_hosts PROPIO de Igor: la llave de
\t// la Legion entra ahí una vez, verificada contra la huella, y
\t// ssh comprueba contra ese archivo en modo estricto.
\tArchivoHosts string
}""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """import (
\t"context"
\t"fmt"
\t"os"
\t"strings"
""",
            """import (
\t"context"
\t"fmt"
\t"os"
\t"path/filepath"
\t"strings"
""",
        ),
        (
            """\tbrazo := &remote.Brazo{
\t\tDestinoSSH:      os.Getenv("IGOR_SSH_DESTINO"),
\t\tDirInstantaneas: getenv("IGOR_INSTANTANEAS_DIR", "/Igor/instantaneas"),
\t\tLocal:           os.Getenv("IGOR_INSTANTANEAS_LOCAL") == "1",
\t}""",
            """\tbrazo := &remote.Brazo{
\t\tDestinoSSH:      os.Getenv("IGOR_SSH_DESTINO"),
\t\tDirInstantaneas: getenv("IGOR_INSTANTANEAS_DIR", "/Igor/instantaneas"),
\t\tLocal:           os.Getenv("IGOR_INSTANTANEAS_LOCAL") == "1",
\t\tHuellaSSH:       os.Getenv("IGOR_SSH_HUELLA"),
\t\tArchivoHosts:    getenv("IGOR_SSH_KNOWN_HOSTS", filepath.Join(cfg.BaseDir, "data", "known_hosts")),
\t}""",
        ),
    ],
    "internal/tools/remote/ssh.go": [
        (
            """import (
\t"context"
\t"fmt"
\t"os/exec"
\t"strings"
\t"time"
)""",
            """import (
\t"context"
\t"crypto/sha256"
\t"encoding/base64"
\t"fmt"
\t"os"
\t"os/exec"
\t"strings"
\t"time"
)""",
        ),
        (
            """// EjecutarSSH corre un comando en la máquina destino con la llave
// del sistema (BatchMode: nunca pide contraseña por el camino;
// si la llave no entra, falla y se anota). Esta función es la
// mano; quién la deja moverse es la puerta de seguridad, un piso
// más arriba.
func (b *Brazo) EjecutarSSH(ctx context.Context, comando string) (string, error) {
\tif b.DestinoSSH == "" {
\t\treturn "", fmt.Errorf("sin destino SSH configurado")
\t}
\tif strings.TrimSpace(comando) == "" {
\t\treturn "", fmt.Errorf("comando vacío")
\t}
\tctx2, cancelar := context.WithTimeout(ctx, 2*time.Minute)
\tdefer cancelar()
\tcmd := exec.CommandContext(ctx2, "ssh",
\t\t"-o", "BatchMode=yes",
\t\t"-o", "ConnectTimeout=10",
\t\t"-o", "StrictHostKeyChecking=accept-new",
\t\tb.DestinoSSH, comando)""",
            """// verificarHuella comprueba, antes de abrir ssh, que la llave
// guardada en el known_hosts propio de Igor para la máquina
// destino tiene EXACTAMENTE la huella fijada en la configuración
// (la de HOUSE.md). La identidad de la máquina se verifica antes
// de conectar, no en la primera visita (R-3): sin huella fijada,
// sin archivo o sin casar, no hay SSH.
func (b *Brazo) verificarHuella() error {
\tif b.HuellaSSH == "" {
\t\treturn fmt.Errorf("sin huella SSH fijada (IGOR_SSH_HUELLA): no se sale sin identidad verificada")
\t}
\tif b.ArchivoHosts == "" {
\t\treturn fmt.Errorf("sin known_hosts propio configurado (IGOR_SSH_KNOWN_HOSTS)")
\t}
\tcrudo, err := os.ReadFile(b.ArchivoHosts)
\tif err != nil {
\t\treturn fmt.Errorf("leer el known_hosts propio: %w", err)
\t}
\tmaquina := b.DestinoSSH
\tif i := strings.LastIndex(maquina, "@"); i >= 0 {
\t\tmaquina = maquina[i+1:]
\t}
\tesperada := strings.TrimRight(b.HuellaSSH, "=")
\tfor _, linea := range strings.Split(string(crudo), "\\n") {
\t\tlinea = strings.TrimSpace(linea)
\t\tif linea == "" || strings.HasPrefix(linea, "#") || strings.HasPrefix(linea, "@") {
\t\t\tcontinue
\t\t}
\t\tcampos := strings.Fields(linea)
\t\tif len(campos) < 3 {
\t\t\tcontinue
\t\t}
\t\t// campos[0]: las máquinas de la línea, separadas por
\t\t// comas; campos[2]: la llave pública en base64.
\t\tcoincide := false
\t\tfor _, m := range strings.Split(campos[0], ",") {
\t\t\tif m == maquina {
\t\t\t\tcoincide = true
\t\t\t}
\t\t}
\t\tif !coincide {
\t\t\tcontinue
\t\t}
\t\tllave, err := base64.StdEncoding.DecodeString(campos[2])
\t\tif err != nil {
\t\t\tcontinue
\t\t}
\t\tsuma := sha256.Sum256(llave)
\t\thuella := strings.TrimRight("SHA256:"+base64.StdEncoding.EncodeToString(suma[:]), "=")
\t\tif huella == esperada {
\t\t\treturn nil
\t\t}
\t}
\treturn fmt.Errorf("la llave de %s en el known_hosts propio no tiene la huella fijada: conexión rechazada", maquina)
}

// EjecutarSSH corre un comando en la máquina destino con la llave
// del sistema (BatchMode: nunca pide contraseña por el camino;
// si la llave no entra, falla y se anota). Antes de conectar
// verifica la huella de la máquina contra la fijada (R-3) y ssh
// comprueba en modo estricto contra el known_hosts propio. Esta
// función es la mano; quién la deja moverse es la puerta de
// seguridad, un piso más arriba.
func (b *Brazo) EjecutarSSH(ctx context.Context, comando string) (string, error) {
\tif b.DestinoSSH == "" {
\t\treturn "", fmt.Errorf("sin destino SSH configurado")
\t}
\tif strings.TrimSpace(comando) == "" {
\t\treturn "", fmt.Errorf("comando vacío")
\t}
\tif err := b.verificarHuella(); err != nil {
\t\treturn "", err
\t}
\tctx2, cancelar := context.WithTimeout(ctx, 2*time.Minute)
\tdefer cancelar()
\tcmd := exec.CommandContext(ctx2, "ssh",
\t\t"-o", "BatchMode=yes",
\t\t"-o", "ConnectTimeout=10",
\t\t"-o", "StrictHostKeyChecking=yes",
\t\t"-o", "UserKnownHostsFile="+b.ArchivoHosts,
\t\t"-o", "GlobalKnownHostsFile=/dev/null",
\t\tb.DestinoSSH, comando)""",
        ),
    ],
    "internal/tools/remote/snapshots.go": [
        (
            """// ListarInstantaneas devuelve los nombres disponibles, de la más
// vieja a la más nueva.""",
            """// NombreInstantaneaValido dice si el nombre es EXACTAMENTE el
// que genera la casa: instantanea-AAAAMMDD-HHMMSS.json, con
// dígitos y un solo guion en su sitio (R-3). El nombre entra en
// un comando remoto: la lista blanca es la única puerta, y
// ningún texto libre llega al intérprete de la Legion.
func NombreInstantaneaValido(nombre string) bool {
\tconst sufijo = ".json"
\tif !strings.HasPrefix(nombre, prefijoInstantanea) || !strings.HasSuffix(nombre, sufijo) {
\t\treturn false
\t}
\tcuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoInstantanea), sufijo)
\tif len(cuerpo) != 15 || cuerpo[8] != '-' {
\t\treturn false
\t}
\tfor i := 0; i < len(cuerpo); i++ {
\t\tif i == 8 {
\t\t\tcontinue
\t\t}
\t\tif cuerpo[i] < '0' || cuerpo[i] > '9' {
\t\t\treturn false
\t\t}
\t}
\treturn true
}

// ListarInstantaneas devuelve los nombres disponibles, de la más
// vieja a la más nueva.""",
        ),
        (
            """\t\t\tif strings.HasPrefix(e.Name(), prefijoInstantanea) && strings.HasSuffix(e.Name(), ".json") {""",
            """\t\t\tif NombreInstantaneaValido(e.Name()) {""",
        ),
        (
            """\t\t\tif strings.HasPrefix(linea, prefijoInstantanea) && strings.HasSuffix(linea, ".json") {""",
            """\t\t\tif NombreInstantaneaValido(linea) {""",
        ),
        (
            """\tif filepath.Base(nombre) != nombre || !strings.HasPrefix(nombre, prefijoInstantanea) {
\t\treturn contrato.Instantanea{}, fmt.Errorf("nombre de instantánea no válido: %s", nombre)
\t}""",
            """\tif !NombreInstantaneaValido(nombre) {
\t\treturn contrato.Instantanea{}, fmt.Errorf("nombre de instantánea no válido: %s", nombre)
\t}""",
        ),
    ],
}

NUEVOS = {
    "internal/tools/remote/remote_test.go": '''package remote

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// R-3: el nombre válido es el que genera la casa, ni uno más.
func TestNombreInstantaneaValido(t *testing.T) {
	generado := NombreInstantanea("2026-11-30T19:15:00Z")
	if generado != "instantanea-20261130-191500.json" {
		t.Fatalf("el generador cambió de forma: %s", generado)
	}
	if !NombreInstantaneaValido(generado) {
		t.Fatal("el nombre que genera la casa debe ser válido")
	}
	// La inyección muere en la lista blanca: metacaracteres,
	// espacios, rutas y formas casi buenas no pasan.
	malos := []string{
		"instantanea-20261130-191500;id.json",
		"instantanea-20261130-191500 $(id).json",
		"instantanea-20261130-191500`.json",
		"../instantanea-20261130-191500.json",
		"instantanea-2026-11-30-191500.json",
		"instantanea-20261130-19150.json",
		"instantanea-2026113O-191500.json",
		"instantanea-20261130-191500.json.bak",
		"otra-20261130-191500.json",
	}
	for _, m := range malos {
		if NombreInstantaneaValido(m) {
			t.Fatalf("nombre que no debía pasar: %q", m)
		}
	}
}

// R-3: la huella manda — sin fijar no hay salida; con otra llave
// en el archivo, tampoco.
func TestVerificarHuella(t *testing.T) {
	llave := []byte("llave-publica-de-prueba")
	suma := sha256.Sum256(llave)
	huella := "SHA256:" + strings.TrimRight(base64.StdEncoding.EncodeToString(suma[:]), "=")
	dir := t.TempDir()
	archivo := filepath.Join(dir, "known_hosts")
	linea := "omv ssh-ed25519 " + base64.StdEncoding.EncodeToString(llave) + "\\n"
	if err := os.WriteFile(archivo, []byte(linea), 0o600); err != nil {
		t.Fatal(err)
	}
	b := &Brazo{DestinoSSH: "igor@omv", HuellaSSH: huella, ArchivoHosts: archivo}
	if err := b.verificarHuella(); err != nil {
		t.Fatalf("la huella correcta debe pasar: %v", err)
	}
	b.HuellaSSH = "SHA256:otrahuella"
	if err := b.verificarHuella(); err == nil {
		t.Fatal("una huella distinta debe rechazar la conexión")
	}
	b.HuellaSSH = ""
	if err := b.verificarHuella(); err == nil {
		t.Fatal("sin huella fijada no hay SSH")
	}
}
''',
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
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
    for ruta_rel, contenido in NUEVOS.items():
        ruta = raiz / ruta_rel
        if ruta.exists():
            if ruta.read_text(encoding="utf-8") == contenido:
                print(f"ok    {ruta_rel} (nuevo, ya estaba idéntico)")
            else:
                print(f"FALLO {ruta_rel}: ya existe con otro contenido")
                fallos += 1
        else:
            ruta.write_text(contenido, encoding="utf-8")
            print(f"ok    {ruta_rel} (nuevo, creado)")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-3 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
