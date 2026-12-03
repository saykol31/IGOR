#!/usr/bin/env python3
# Parche Frente 5 — Jaula y herramientas (S-07, T-01, T-02, T-03)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en 42b3d90 (Frentes 0 a 4 ya aplicados).
#
#   S-07  files.go: la jaula resuelve enlaces simbólicos
#         (EvalSymlinks en los dos lados de la comparación;
#         la ruta que aún no existe se juzga por su ancestro
#         real). Un enlace plantado dentro de la raíz y
#         apuntando fuera ya no pasa.
#   T-01  ssh.go + remote.go + lifecycle.go: el canal SSH va
#         cercado — sin reenvío de agente ni X11, sin túneles
#         (ClearAllForwardings) — y con llave DEDICADA de Igor
#         cuando se configura IGOR_SSH_LLAVE (IdentitiesOnly):
#         ya no sale con la identidad general del usuario. La
#         shell sigue siendo general a propósito: su
#         contención es la puerta de arriba (Frente 1: la
#         clave de aprobación ES el comando, con verificación).
#   T-02  tool.go + registry.go y los registros: capa de
#         validación. Cada herramienta declara su esquema
#         (ArgumentoSpec: nombre, tipo, opcional) y el registro
#         comprueba ANTES de despachar: el argumento ausente o
#         de otro tipo es un error con nombre, no un cero en
#         silencio dentro de la herramienta.
#   T-03  websocket.go: el protocolo se completa — mensajes
#         fragmentados que se reensamblan, ping contestado con
#         pong del mismo cuerpo, cierre contestado con cierre,
#         ping de mantenimiento cada minuto y plazo de lectura
#         de tres minutos sin tramas.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente5.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "tools" / "tool.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/tools/tool.go": [
        (
            """import "context"
""",
            """import (
\t"context"
\t"fmt"
)
""",
        ),
        (
            """// Logico devuelve un argumento como booleano.
func (a Argumentos) Logico(clave string) bool {
\tv, _ := a[clave].(bool)
\treturn v
}
""",
            """// Logico devuelve un argumento como booleano.
func (a Argumentos) Logico(clave string) bool {
\tv, _ := a[clave].(bool)
\treturn v
}

// Los tipos de argumento que el esquema sabe comprobar (T-02).
const (
\tArgTexto  = "texto"
\tArgEntero = "entero"
\tArgLogico = "logico"
)

// ArgumentoSpec declara un argumento de una herramienta: su
// nombre, su tipo y si puede faltar. Es el esquema de la capa
// de validación: lo que la herramienta necesita, dicho una
// vez en su registro.
type ArgumentoSpec struct {
\tNombre   string
\tTipo     string
\tOpcional bool
}

// Validar comprueba los argumentos contra el esquema: el que
// falta o llega con otro tipo es un error con nombre, no un
// cero en silencio (T-02). Los argumentos no declarados no se
// tocan: el esquema declara lo que la herramienta necesita,
// no todo lo que puede llegar.
func (a Argumentos) Validar(esquema []ArgumentoSpec) error {
\tfor _, spec := range esquema {
\t\tv, presente := a[spec.Nombre]
\t\tif !presente {
\t\t\tif spec.Opcional {
\t\t\t\tcontinue
\t\t\t}
\t\t\treturn fmt.Errorf("falta el argumento %q", spec.Nombre)
\t\t}
\t\tswitch spec.Tipo {
\t\tcase ArgTexto:
\t\t\tif _, ok := v.(string); !ok {
\t\t\t\treturn fmt.Errorf("el argumento %q debe ser texto", spec.Nombre)
\t\t\t}
\t\tcase ArgEntero:
\t\t\tswitch v.(type) {
\t\t\tcase int, int64, float64:
\t\t\tdefault:
\t\t\t\treturn fmt.Errorf("el argumento %q debe ser un número", spec.Nombre)
\t\t\t}
\t\tcase ArgLogico:
\t\t\tif _, ok := v.(bool); !ok {
\t\t\t\treturn fmt.Errorf("el argumento %q debe ser verdadero o falso", spec.Nombre)
\t\t\t}
\t\t}
\t}
\treturn nil
}
""",
        ),
        (
            """type HerramientaFunc struct {
\tNombreH      string
\tDescripcionH string
\tPermisoH     Permiso
\tFuncion      func(ctx context.Context, args Argumentos) (Resultado, error)
}
""",
            """type HerramientaFunc struct {
\tNombreH      string
\tDescripcionH string
\tPermisoH     Permiso
\tArgumentosH  []ArgumentoSpec
\tFuncion      func(ctx context.Context, args Argumentos) (Resultado, error)
}
""",
        ),
        (
            """func (h HerramientaFunc) Nombre() string      { return h.NombreH }
func (h HerramientaFunc) Descripcion() string { return h.DescripcionH }
func (h HerramientaFunc) Permiso() Permiso    { return h.PermisoH }
""",
            """func (h HerramientaFunc) Nombre() string           { return h.NombreH }
func (h HerramientaFunc) Descripcion() string      { return h.DescripcionH }
func (h HerramientaFunc) Permiso() Permiso         { return h.PermisoH }
func (h HerramientaFunc) Esquema() []ArgumentoSpec { return h.ArgumentosH }
""",
        ),
    ],
    "internal/tools/registry.go": [
        (
            """func (r *Registro) Ejecutar(ctx context.Context, nombre string, args Argumentos) (Resultado, error) {
\th, ok := r.Obtener(nombre)
\tif !ok {
\t\treturn Resultado{}, fmt.Errorf("herramienta desconocida: %s", nombre)
\t}
\treturn h.Ejecutar(ctx, args)
}
""",
            """func (r *Registro) Ejecutar(ctx context.Context, nombre string, args Argumentos) (Resultado, error) {
\th, ok := r.Obtener(nombre)
\tif !ok {
\t\treturn Resultado{}, fmt.Errorf("herramienta desconocida: %s", nombre)
\t}
\t// La capa de validación (T-02): si la herramienta declara
\t// su esquema, los argumentos se comprueban antes de
\t// despachar. Un plan con argumentos ausentes o de otro
\t// tipo falla aquí, nombrando el argumento, en vez de
\t// degradar a ceros dentro de la herramienta.
\tif conEsquema, ok := h.(interface{ Esquema() []ArgumentoSpec }); ok {
\t\tif err := args.Validar(conEsquema.Esquema()); err != nil {
\t\t\treturn Resultado{}, fmt.Errorf("%s: %w", nombre, err)
\t\t}
\t}
\treturn h.Ejecutar(ctx, args)
}
""",
        ),
    ],
    "internal/tools/files/files.go": [
        (
            """// Permitida dice si una ruta cae dentro de alguna raíz permitida.
func (r Raices) Permitida(ruta string) bool {
\tlimpia, err := filepath.Abs(ruta)
\tif err != nil {
\t\treturn false
\t}
\tfor _, raiz := range r {
\t\traizLimpia, err := filepath.Abs(raiz)
\t\tif err != nil {
\t\t\tcontinue
\t\t}
\t\tif limpia == raizLimpia || strings.HasPrefix(limpia, raizLimpia+string(filepath.Separator)) {
\t\t\treturn true
\t\t}
\t}
\treturn false
}
""",
            """// Permitida dice si una ruta cae dentro de alguna raíz
// permitida, resolviendo los enlaces simbólicos (S-07): la
// comparación se hace sobre la ruta REAL de los dos lados, no
// sobre su escritura. Un enlace plantado dentro de la raíz y
// apuntando fuera ya no pasa la jaula, ni él ni lo que cuelga
// de él.
func (r Raices) Permitida(ruta string) bool {
\treal, err := resolverReal(ruta)
\tif err != nil {
\t\treturn false
\t}
\tfor _, raiz := range r {
\t\traizReal, err := resolverReal(raiz)
\t\tif err != nil {
\t\t\tcontinue
\t\t}
\t\tif real == raizReal || strings.HasPrefix(real, raizReal+string(filepath.Separator)) {
\t\t\treturn true
\t\t}
\t}
\treturn false
}

// resolverReal devuelve la ruta absoluta con los enlaces
// resueltos. Si la ruta aún no existe (una escritura nueva),
// se resuelve el ancestro existente más cercano y se
// reengancha el resto: el destino se juzga por dónde cae de
// verdad, no por cómo se escribe.
func resolverReal(ruta string) (string, error) {
\tabs, err := filepath.Abs(ruta)
\tif err != nil {
\t\treturn "", err
\t}
\tif real, err := filepath.EvalSymlinks(abs); err == nil {
\t\treturn real, nil
\t}
\tactual := abs
\tvar resto []string
\tfor {
\t\tpadre := filepath.Dir(actual)
\t\tif padre == actual {
\t\t\treturn abs, nil
\t\t}
\t\tresto = append([]string{filepath.Base(actual)}, resto...)
\t\tactual = padre
\t\tif real, err := filepath.EvalSymlinks(actual); err == nil {
\t\t\tpartes := append([]string{real}, resto...)
\t\t\treturn filepath.Join(partes...), nil
\t\t}
\t}
}
""",
        ),
        (
            """\t\tDescripcionH: "Metadatos de un archivo o directorio (argumento: ruta).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Metadatos de un archivo o directorio (argumento: ruta).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
""",
        ),
        (
            """\t\tDescripcionH: "Busca archivos por nombre bajo una raíz (argumentos: raiz, patron).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Busca archivos por nombre bajo una raíz (argumentos: raiz, patron).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH: []tools.ArgumentoSpec{
\t\t\t{Nombre: "raiz", Tipo: tools.ArgTexto},
\t\t\t{Nombre: "patron", Tipo: tools.ArgTexto},
\t\t},
""",
        ),
        (
            """\t\tDescripcionH: "Informe de archivos duplicados bajo una raíz (argumento: raiz). Solo informa: borrar es otra decisión.",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Informe de archivos duplicados bajo una raíz (argumento: raiz). Solo informa: borrar es otra decisión.",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "raiz", Tipo: tools.ArgTexto}},
""",
        ),
    ],
    "internal/tools/remote/remote.go": [
        (
            """\tArchivoHosts string
}
""",
            """\tArchivoHosts string
\t// LlaveSSH es la llave privada DEDICADA de Igor (T-01):
\t// cuando está configurada (IGOR_SSH_LLAVE), ssh sale solo
\t// con ella (IdentitiesOnly), no con la identidad general
\t// del usuario del sistema.
\tLlaveSSH string
}
""",
        ),
        (
            """\t\tDescripcionH: "Lee una instantánea por su nombre de archivo (argumento: nombre).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Lee una instantánea por su nombre de archivo (argumento: nombre).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "nombre", Tipo: tools.ArgTexto}},
""",
        ),
        (
            """\t\tDescripcionH: "Ejecuta un comando en la Legion por SSH (argumento: comando). Nivel destructivo: solo con aprobación expresa de Esequiel para ese comando.",
\t\tPermisoH:     tools.PermisoDestructivo,
""",
            """\t\tDescripcionH: "Ejecuta un comando en la Legion por SSH (argumento: comando). Nivel destructivo: solo con aprobación expresa de Esequiel para ese comando.",
\t\tPermisoH:     tools.PermisoDestructivo,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "comando", Tipo: tools.ArgTexto}},
""",
        ),
    ],
    "internal/tools/remote/ssh.go": [
        (
            """// EjecutarSSH corre un comando en la máquina destino con la llave
// del sistema (BatchMode: nunca pide contraseña por el camino;
// si la llave no entra, falla y se anota). Antes de conectar
""",
            """// EjecutarSSH corre un comando en la máquina destino (BatchMode:
// nunca pide contraseña por el camino; si la llave no entra,
// falla y se anota). El canal va cercado (T-01): sin reenvío
// de agente ni de X11, sin túneles, y con la llave dedicada
// de Igor cuando está configurada. Antes de conectar
""",
        ),
        (
            """\tcmd := exec.CommandContext(ctx2, "ssh",
\t\t"-o", "BatchMode=yes",
\t\t"-o", "ConnectTimeout=10",
\t\t"-o", "StrictHostKeyChecking=yes",
\t\t"-o", "UserKnownHostsFile="+b.ArchivoHosts,
\t\t"-o", "GlobalKnownHostsFile=/dev/null",
\t\tb.DestinoSSH, comando)
""",
            """\targs := []string{
\t\t"-o", "BatchMode=yes",
\t\t"-o", "ConnectTimeout=10",
\t\t"-o", "StrictHostKeyChecking=yes",
\t\t"-o", "UserKnownHostsFile=" + b.ArchivoHosts,
\t\t"-o", "GlobalKnownHostsFile=/dev/null",
\t\t"-o", "ForwardAgent=no",
\t\t"-o", "ForwardX11=no",
\t\t"-o", "ClearAllForwardings=yes",
\t}
\tif b.LlaveSSH != "" {
\t\targs = append(args, "-i", b.LlaveSSH, "-o", "IdentitiesOnly=yes")
\t}
\targs = append(args, b.DestinoSSH, comando)
\tcmd := exec.CommandContext(ctx2, "ssh", args...)
""",
        ),
    ],
    "internal/tools/storage/storage.go": [
        (
            """\t\tDescripcionH: "Espacio total, libre y usado de una ruta montada (argumento: ruta).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Espacio total, libre y usado de una ruta montada (argumento: ruta).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "ruta", Tipo: tools.ArgTexto}},
""",
        ),
        (
            """\t\tDescripcionH: "Salud SMART de un disco (argumentos: disco, p. ej. /dev/sda; sat: true si va tras puente USB/SATA).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Salud SMART de un disco (argumentos: disco, p. ej. /dev/sda; sat: true si va tras puente USB/SATA).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH: []tools.ArgumentoSpec{
\t\t\t{Nombre: "disco", Tipo: tools.ArgTexto},
\t\t\t{Nombre: "sat", Tipo: tools.ArgLogico, Opcional: true},
\t\t},
""",
        ),
    ],
    "internal/tools/services/services.go": [
        (
            """\t\tDescripcionH: "Estado de una unidad de systemd (argumento: unidad).",
\t\tPermisoH:     tools.PermisoLectura,
""",
            """\t\tDescripcionH: "Estado de una unidad de systemd (argumento: unidad).",
\t\tPermisoH:     tools.PermisoLectura,
\t\tArgumentosH:  []tools.ArgumentoSpec{{Nombre: "unidad", Tipo: tools.ArgTexto}},
""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\t\tArchivoHosts:    getenv("IGOR_SSH_KNOWN_HOSTS", filepath.Join(cfg.BaseDir, "data", "known_hosts")),
\t}
""",
            """\t\tArchivoHosts:    getenv("IGOR_SSH_KNOWN_HOSTS", filepath.Join(cfg.BaseDir, "data", "known_hosts")),
\t\tLlaveSSH:        os.Getenv("IGOR_SSH_LLAVE"),
\t}
""",
        ),
    ],
    "internal/api/websocket.go": [
        (
            """import (
\t"bufio"
\t"crypto/sha1"
\t"encoding/base64"
\t"encoding/binary"
\t"encoding/json"
\t"fmt"
\t"io"
\t"net"
\t"net/http"
\t"strings"

\t"igor/internal/communication"
)
""",
            """import (
\t"bufio"
\t"crypto/sha1"
\t"encoding/base64"
\t"encoding/binary"
\t"encoding/json"
\t"fmt"
\t"io"
\t"net"
\t"net/http"
\t"strings"
\t"time"

\t"igor/internal/communication"
)
""",
        ),
        (
            """// WebSocket mínimo (RFC 6455) para el flujo 2: Igor empuja sus
// eventos al cliente conectado y acepta peticiones por el mismo
// cauce. Solo tramas de texto, sin fragmentación: lo que Igor
// dice cabe en una trama, y lo que no cabe no es un evento.
const guiaWS = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
""",
            """// WebSocket (RFC 6455) para el flujo 2: Igor empuja sus
// eventos al cliente conectado y acepta peticiones por el
// mismo cauce. El protocolo va completo (T-03): los mensajes
// fragmentados se reensamblan, el ping se contesta con pong,
// el cierre se contesta con cierre, un ping de mantenimiento
// sale cada minuto y hay un plazo de lectura: una conexión
// sin ni una trama en tres minutos se da por muerta.
const guiaWS = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const plazoLecturaWS = 3 * time.Minute
""",
        ),
        (
            """\t// Escritor único: los eventos salen por una goroutine y las
\t// respuestas de petición por otra vía — ambas pasan por este
\t// canal de salida para no pisarse las tramas.
\tsalida := make(chan []byte, 32)
\tdone := make(chan struct{})
\tdefer close(done)
\tgo func() {
\t\tfor {
\t\t\tselect {
\t\t\tcase b := <-salida:
\t\t\t\tif err := escribirTrama(conn, b); err != nil {
\t\t\t\t\treturn
\t\t\t\t}
\t\t\tcase <-done:
\t\t\t\treturn
\t\t\t}
\t\t}
\t}()
\tgo func() {
\t\tfor ev := range canal {
\t\t\tb, _ := json.Marshal(ev)
\t\t\tselect {
\t\t\tcase salida <- b:
\t\t\tcase <-done:
\t\t\t\treturn
\t\t\t}
\t\t}
\t}()

\t// Lectura: peticiones del cliente en tramas de texto.
\tfor {
\t\ttexto, err := leerTrama(lector)
\t\tif err != nil {
\t\t\treturn
\t\t}
""",
            """\t// Escritor único: todo lo que sale — eventos, respuestas,
\t// pongs, cierres y el ping de mantenimiento — pasa por
\t// este canal para no pisarse las tramas.
\tsalida := make(chan tramaWS, 32)
\tdone := make(chan struct{})
\tdefer close(done)
\tgo func() {
\t\tpulso := time.NewTicker(time.Minute)
\t\tdefer pulso.Stop()
\t\tfor {
\t\t\tselect {
\t\t\tcase t := <-salida:
\t\t\t\tif err := escribirTramaOp(conn, t.op, t.datos); err != nil {
\t\t\t\t\treturn
\t\t\t\t}
\t\t\tcase <-pulso.C:
\t\t\t\tif err := escribirTramaOp(conn, 0x9, nil); err != nil {
\t\t\t\t\treturn
\t\t\t\t}
\t\t\tcase <-done:
\t\t\t\treturn
\t\t\t}
\t\t}
\t}()
\tgo func() {
\t\tfor ev := range canal {
\t\t\tb, _ := json.Marshal(ev)
\t\t\tselect {
\t\t\tcase salida <- tramaWS{op: 0x1, datos: b}:
\t\t\tcase <-done:
\t\t\t\treturn
\t\t\t}
\t\t}
\t}()

\t// Las respuestas de control (pong, cierre) salen por el
\t// mismo escritor único que todo lo demás.
\tresponder := func(op byte, datos []byte) {
\t\tselect {
\t\tcase salida <- tramaWS{op: op, datos: datos}:
\t\tcase <-done:
\t\t}
\t}

\t// Lectura: peticiones del cliente en mensajes de texto.
\t// Cada mensaje renueva el plazo de lectura.
\tfor {
\t\t_ = conn.SetReadDeadline(time.Now().Add(plazoLecturaWS))
\t\ttexto, err := leerMensaje(lector, responder)
\t\tif err != nil {
\t\t\treturn
\t\t}
""",
        ),
        (
            """\t\tb, _ := json.Marshal(resp)
\t\tselect {
\t\tcase salida <- b:
\t\tcase <-done:
\t\t\treturn
\t\t}
\t}
}
""",
            """\t\tb, _ := json.Marshal(resp)
\t\tselect {
\t\tcase salida <- tramaWS{op: 0x1, datos: b}:
\t\tcase <-done:
\t\t\treturn
\t\t}
\t}
}
""",
        ),
        (
            """// escribirTrama escribe una trama de texto sin enmascarar (servidor).
func escribirTrama(conn net.Conn, datos []byte) error {
\tvar cabecera []byte
\tswitch {
\tcase len(datos) < 126:
\t\tcabecera = []byte{0x81, byte(len(datos))}
\tcase len(datos) < 65536:
\t\tcabecera = []byte{0x81, 126, byte(len(datos) >> 8), byte(len(datos))}
\tdefault:
\t\tcabecera = make([]byte, 10)
\t\tcabecera[0] = 0x81
\t\tcabecera[1] = 127
\t\tbinary.BigEndian.PutUint64(cabecera[2:], uint64(len(datos)))
\t}
\tif _, err := conn.Write(cabecera); err != nil {
\t\treturn err
\t}
\t_, err := conn.Write(datos)
\treturn err
}
""",
            """// tramaWS es una trama lista para salir: su código de
// operación (texto, ping, pong, cierre) y su cuerpo.
type tramaWS struct {
\top    byte
\tdatos []byte
}

// escribirTramaOp escribe una trama sin enmascarar (servidor)
// con el código de operación dado.
func escribirTramaOp(conn net.Conn, op byte, datos []byte) error {
\tprimero := 0x80 | op
\tvar cabecera []byte
\tswitch {
\tcase len(datos) < 126:
\t\tcabecera = []byte{primero, byte(len(datos))}
\tcase len(datos) < 65536:
\t\tcabecera = []byte{primero, 126, byte(len(datos) >> 8), byte(len(datos))}
\tdefault:
\t\tcabecera = make([]byte, 10)
\t\tcabecera[0] = primero
\t\tcabecera[1] = 127
\t\tbinary.BigEndian.PutUint64(cabecera[2:], uint64(len(datos)))
\t}
\tif _, err := conn.Write(cabecera); err != nil {
\t\treturn err
\t}
\t_, err := conn.Write(datos)
\treturn err
}
""",
        ),
        (
            """// leerTrama lee una trama del cliente (siempre enmascarada) y
// devuelve su texto. Las tramas de control se atienden en sitio.
func leerTrama(lector *bufio.Reader) ([]byte, error) {
\tfor {
\t\tcab, err := lector.ReadByte()
\t\tif err != nil {
\t\t\treturn nil, err
\t\t}
\t\top := cab & 0x0f
\t\tb2, err := lector.ReadByte()
\t\tif err != nil {
\t\t\treturn nil, err
\t\t}
\t\tenmascarada := b2&0x80 != 0
\t\tlongitud := uint64(b2 & 0x7f)
\t\tswitch longitud {
\t\tcase 126:
\t\t\tvar ext [2]byte
\t\t\tif _, err := io.ReadFull(lector, ext[:]); err != nil {
\t\t\t\treturn nil, err
\t\t\t}
\t\t\tlongitud = uint64(binary.BigEndian.Uint16(ext[:]))
\t\tcase 127:
\t\t\tvar ext [8]byte
\t\t\tif _, err := io.ReadFull(lector, ext[:]); err != nil {
\t\t\t\treturn nil, err
\t\t\t}
\t\t\tlongitud = binary.BigEndian.Uint64(ext[:])
\t\t}
\t\tvar mascara [4]byte
\t\tif enmascarada {
\t\t\tif _, err := io.ReadFull(lector, mascara[:]); err != nil {
\t\t\t\treturn nil, err
\t\t\t}
\t\t}
\t\tif longitud > 1<<20 {
\t\t\treturn nil, fmt.Errorf("trama demasiado grande")
\t\t}
\t\tdatos := make([]byte, longitud)
\t\tif _, err := io.ReadFull(lector, datos); err != nil {
\t\t\treturn nil, err
\t\t}
\t\tif enmascarada {
\t\t\tfor i := range datos {
\t\t\t\tdatos[i] ^= mascara[i%4]
\t\t\t}
\t\t}
\t\tswitch op {
\t\tcase 0x8: // cierre
\t\t\treturn nil, io.EOF
\t\tcase 0x9, 0xA: // ping / pong: se ignoran en esta capa mínima
\t\t\tcontinue
\t\tcase 0x1, 0x2: // texto / binario
\t\t\treturn datos, nil
\t\tdefault:
\t\t\tcontinue
\t\t}
\t}
}
""",
            """// leerUnaTrama lee UNA trama física del cliente (siempre
// enmascarada): devuelve si es la última de su mensaje, su
// código de operación y su cuerpo ya desenmascarado.
func leerUnaTrama(lector *bufio.Reader) (bool, byte, []byte, error) {
\tcab, err := lector.ReadByte()
\tif err != nil {
\t\treturn false, 0, nil, err
\t}
\tfin := cab&0x80 != 0
\top := cab & 0x0f
\tb2, err := lector.ReadByte()
\tif err != nil {
\t\treturn false, 0, nil, err
\t}
\tenmascarada := b2&0x80 != 0
\tlongitud := uint64(b2 & 0x7f)
\tswitch longitud {
\tcase 126:
\t\tvar ext [2]byte
\t\tif _, err := io.ReadFull(lector, ext[:]); err != nil {
\t\t\treturn false, 0, nil, err
\t\t}
\t\tlongitud = uint64(binary.BigEndian.Uint16(ext[:]))
\tcase 127:
\t\tvar ext [8]byte
\t\tif _, err := io.ReadFull(lector, ext[:]); err != nil {
\t\t\treturn false, 0, nil, err
\t\t}
\t\tlongitud = binary.BigEndian.Uint64(ext[:])
\t}
\tvar mascara [4]byte
\tif enmascarada {
\t\tif _, err := io.ReadFull(lector, mascara[:]); err != nil {
\t\t\treturn false, 0, nil, err
\t\t}
\t}
\tif longitud > 1<<20 {
\t\treturn false, 0, nil, fmt.Errorf("trama demasiado grande")
\t}
\tdatos := make([]byte, longitud)
\tif _, err := io.ReadFull(lector, datos); err != nil {
\t\treturn false, 0, nil, err
\t}
\tif enmascarada {
\t\tfor i := range datos {
\t\t\tdatos[i] ^= mascara[i%4]
\t\t}
\t}
\treturn fin, op, datos, nil
}

// leerMensaje lee un mensaje completo del cliente (T-03): las
// tramas fragmentadas se reensamblan, el ping se contesta con
// pong por el respondedor y el cierre se contesta con cierre
// y termina la lectura. Un mensaje entero no pasa de 1 MiB.
func leerMensaje(lector *bufio.Reader, responder func(op byte, datos []byte)) ([]byte, error) {
\tvar mensaje []byte
\tenCurso := false
\tfor {
\t\tfin, op, datos, err := leerUnaTrama(lector)
\t\tif err != nil {
\t\t\treturn nil, err
\t\t}
\t\tswitch op {
\t\tcase 0x8: // cierre: se contesta con cierre y se acaba
\t\t\tif responder != nil {
\t\t\t\tresponder(0x8, datos)
\t\t\t}
\t\t\treturn nil, io.EOF
\t\tcase 0x9: // ping: pong con el mismo cuerpo (RFC 6455)
\t\t\tif responder != nil {
\t\t\t\tresponder(0xA, datos)
\t\t\t}
\t\tcase 0xA: // pong: señal de vida; nada que hacer
\t\tcase 0x1, 0x2: // texto / binario
\t\t\tif enCurso {
\t\t\t\treturn nil, fmt.Errorf("trama de datos dentro de un mensaje fragmentado")
\t\t\t}
\t\t\tif fin {
\t\t\t\treturn datos, nil
\t\t\t}
\t\t\tenCurso = true
\t\t\tmensaje = append(mensaje[:0], datos...)
\t\tcase 0x0: // continuación
\t\t\tif !enCurso {
\t\t\t\treturn nil, fmt.Errorf("continuación sin mensaje en curso")
\t\t\t}
\t\t\tmensaje = append(mensaje, datos...)
\t\t\tif len(mensaje) > 1<<20 {
\t\t\t\treturn nil, fmt.Errorf("mensaje demasiado grande")
\t\t\t}
\t\t\tif fin {
\t\t\t\treturn mensaje, nil
\t\t\t}
\t\tdefault:
\t\t\t// Códigos desconocidos: se ignoran.
\t\t}
\t}
}
""",
        ),
    ],
}

NUEVOS = {
    "internal/tools/registry_test.go": """package tools

import (
\t"context"
\t"strings"
\t"testing"
)

// T-02: la herramienta que declara su esquema no se ejecuta
// con argumentos ausentes o de otro tipo: el registro los
// rechaza antes de despachar, nombrando el argumento.
func TestRegistroValidaElEsquema(t *testing.T) {
\tr := NuevoRegistro()
\tr.DebeRegistrar(HerramientaFunc{
\t\tNombreH: "prueba.hacer",
\t\tArgumentosH: []ArgumentoSpec{
\t\t\t{Nombre: "comando", Tipo: ArgTexto},
\t\t\t{Nombre: "veces", Tipo: ArgEntero, Opcional: true},
\t\t},
\t\tFuncion: func(_ context.Context, args Argumentos) (Resultado, error) {
\t\t\treturn Resultado{Texto: "hecho: " + args.Texto("comando")}, nil
\t\t},
\t})
\tctx := context.Background()
\tif _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{}); err == nil || !strings.Contains(err.Error(), "comando") {
\t\tt.Fatalf("sin el argumento requerido debía fallar nombrándolo: %v", err)
\t}
\tif _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": 42}); err == nil {
\t\tt.Fatal("con el argumento de otro tipo debía fallar")
\t}
\tif _, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": "ls", "veces": "tres"}); err == nil {
\t\tt.Fatal("el opcional, si viene, también debe casar con su tipo")
\t}
\tres, err := r.Ejecutar(ctx, "prueba.hacer", Argumentos{"comando": "ls"})
\tif err != nil || res.Texto != "hecho: ls" {
\t\tt.Fatalf("con los argumentos en regla debía ejecutarse: %v %q", err, res.Texto)
\t}
}
""",
    "internal/tools/files/jaula_test.go": """package files

import (
\t"os"
\t"path/filepath"
\t"testing"
)

// S-07: un enlace simbólico plantado dentro de la raíz y
// apuntando fuera NO pasa la jaula, ni él ni lo que cuelga de
// él; lo real de dentro sí pasa, y una ruta aún no creada se
// juzga por su ancestro real.
func TestJaulaContraEnlaces(t *testing.T) {
\tbase := t.TempDir()
\traiz := filepath.Join(base, "raiz")
\tfuera := filepath.Join(base, "fuera")
\tif err := os.MkdirAll(raiz, 0o755); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := os.MkdirAll(fuera, 0o755); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := os.WriteFile(filepath.Join(raiz, "real.txt"), []byte("dentro"), 0o644); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := os.WriteFile(filepath.Join(fuera, "secreto.txt"), []byte("fuera"), 0o644); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := os.Symlink(fuera, filepath.Join(raiz, "enlace")); err != nil {
\t\tt.Fatal(err)
\t}
\traices := Raices{raiz}
\tif !raices.Permitida(filepath.Join(raiz, "real.txt")) {
\t\tt.Fatal("lo real de dentro debe pasar")
\t}
\tif raices.Permitida(filepath.Join(raiz, "enlace")) {
\t\tt.Fatal("el enlace que apunta fuera no debe pasar")
\t}
\tif raices.Permitida(filepath.Join(raiz, "enlace", "secreto.txt")) {
\t\tt.Fatal("lo que cuelga del enlace tampoco debe pasar")
\t}
\tif !raices.Permitida(filepath.Join(raiz, "nuevo.txt")) {
\t\tt.Fatal("una ruta nueva bajo la raíz debe pasar: se juzga por su ancestro")
\t}
\tif raices.Permitida(filepath.Join(fuera, "secreto.txt")) {
\t\tt.Fatal("lo de fuera no debe pasar")
\t}
}
""",
    "internal/api/websocket_test.go": """package api

import (
\t"bufio"
\t"bytes"
\t"io"
\t"testing"
)

// tramaCliente construye una trama de cliente (enmascarada)
// para las pruebas del lector.
func tramaCliente(fin bool, op byte, datos []byte) []byte {
\tvar b []byte
\tprimero := op
\tif fin {
\t\tprimero |= 0x80
\t}
\tb = append(b, primero)
\tmascara := [4]byte{0x11, 0x22, 0x33, 0x44}
\tif len(datos) < 126 {
\t\tb = append(b, 0x80|byte(len(datos)))
\t} else {
\t\tb = append(b, 0x80|126, byte(len(datos)>>8), byte(len(datos)))
\t}
\tb = append(b, mascara[:]...)
\tfor i, d := range datos {
\t\tb = append(b, d^mascara[i%4])
\t}
\treturn b
}

// T-03: un mensaje fragmentado se reensambla entero, y un
// ping en medio se contesta con un pong del mismo cuerpo.
func TestLeerMensajeFragmentadoYPing(t *testing.T) {
\tvar crudo []byte
\tcrudo = append(crudo, tramaCliente(false, 0x1, []byte("hola "))...)
\tcrudo = append(crudo, tramaCliente(true, 0x9, []byte("hb"))...)
\tcrudo = append(crudo, tramaCliente(true, 0x0, []byte("mundo"))...)
\tvar pongs [][]byte
\tresponder := func(op byte, datos []byte) {
\t\tif op == 0xA {
\t\t\tpongs = append(pongs, datos)
\t\t}
\t}
\tmsg, err := leerMensaje(bufio.NewReader(bytes.NewReader(crudo)), responder)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif string(msg) != "hola mundo" {
\t\tt.Fatalf("el mensaje debía reensamblarse: %q", msg)
\t}
\tif len(pongs) != 1 || string(pongs[0]) != "hb" {
\t\tt.Fatalf("el ping debía contestarse con un pong del mismo cuerpo: %v", pongs)
\t}
}

// T-03: el cierre se contesta con cierre y termina la lectura.
func TestLeerMensajeCierre(t *testing.T) {
\tcrudo := tramaCliente(true, 0x8, []byte{})
\tcierres := 0
\tresponder := func(op byte, _ []byte) {
\t\tif op == 0x8 {
\t\t\tcierres++
\t\t}
\t}
\t_, err := leerMensaje(bufio.NewReader(bytes.NewReader(crudo)), responder)
\tif err != io.EOF {
\t\tt.Fatalf("el cierre debía terminar con EOF: %v", err)
\t}
\tif cierres != 1 {
\t\tt.Fatalf("el cierre debía contestarse con cierre: %d", cierres)
\t}
}
""",
}


def traducir(texto: str, crlf: bool) -> str:
    return texto.replace("\n", "\r\n") if crlf else texto


def aplicar(ruta_rel: str, pares) -> None:
    ruta = RAIZ / ruta_rel
    crudo = ruta.read_bytes()
    crlf = b"\r\n" in crudo
    texto = crudo.decode("utf-8")
    for old, new in pares:
        o, n = traducir(old, crlf), traducir(new, crlf)
        veces = texto.count(o)
        if veces != 1:
            sys.exit(f"ERROR en {ruta_rel}: un par ancla {veces} veces (esperado: 1). Nada aplicado en este archivo.")
        texto = texto.replace(o, n)
    ruta.write_bytes(texto.encode("utf-8"))
    print(f"OK  {ruta_rel} ({len(pares)} pares)")


def crear_nuevos() -> None:
    for ruta_rel, contenido in NUEVOS.items():
        ruta = RAIZ / ruta_rel
        if ruta.exists():
            if ruta.read_bytes() == contenido.encode("utf-8"):
                print(f"OK  {ruta_rel} (ya existía, idéntico)")
                continue
            sys.exit(f"ERROR: {ruta_rel} ya existe con otro contenido. Nada creado.")
        ruta.write_bytes(contenido.encode("utf-8"))
        print(f"OK  {ruta_rel} (nuevo)")


for ruta_rel, pares in PARES.items():
    aplicar(ruta_rel, pares)
crear_nuevos()
print("Frente 5 aplicado: S-07, T-01, T-02, T-03.")
