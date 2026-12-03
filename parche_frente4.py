#!/usr/bin/env python3
# Parche Frente 4 — Memoria y conocimiento
# (M-05, M-01, M-02, M-04, M-03)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en 6b6011b (Frentes 0 a 3 ya aplicados).
#
#   M-05  memory.go: el cierre de la memoria es seguro — Cerrar
#         y escribir se excluyen con una llave (la escritura en
#         curso termina; la nueva, con la memoria cerrada,
#         devuelve error en vez de enviar sobre un canal
#         cerrado) y el segundo Cerrar es inocuo (sync.Once).
#   M-01  memory/markdown.go + facts.go + lifecycle.go: la
#         memoria Markdown y la base dejan de ser extrañas.
#         MEMORY.md ENTRA: al arrancar, sus líneas-viñeta se
#         aprenden como hechos (la corrección escrita donde se
#         lee en cada arranque). El diario SALE: cada hecho
#         nuevo se anota también en memory/DAILY/<fecha>.md.
#         HOUSE/DECISIONS/EXPERIENCES/TASKS siguen siendo
#         documentos de la mano de Esequiel, no de Igor.
#   M-02  memory.go + lifecycle.go: knowledge/ se ingiere en
#         el índice FTS5 al arrancar (IndexarDocumento, con
#         renovación: reindexar sustituye el texto viejo), y
#         Buscar lo encuentra como clase «documento».
#   M-04  coordinator.go: la conversación es por canal Y
#         persona (clave canal|quien). Esequiel y Muse ya no
#         comparten historial por entrar ambos por «api».
#   M-03  brain/qwen.go + lifecycle.go: la declaración del
#         adaptador LoRA deja de ser letra muerta: la
#         configuración la parsea, la carpeta declarada se
#         resuelve en cada arranque (primer .gguf) y el
#         arranque lo rinde en la bitácora. Quien aplica el
#         adaptador al servir es llama.cpp (lo carga al
#         arrancar con --lora; verificado en la Legion:
#         /lora-adapters devuelve [] — hoy no hay ninguno);
#         Igor no sirve el modelo, pregunta.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente4.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; archivos nuevos solo si no existen o son idénticos;
# detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "internal" / "memory" / "memory.go").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "internal/memory/memory.go": [
        (
            """import (
\t"context"
\t"database/sql"
\t_ "embed"
\t"fmt"
\t"strings"
\t"sync/atomic"
\t"time"
)
""",
            """import (
\t"context"
\t"database/sql"
\t_ "embed"
\t"fmt"
\t"strings"
\t"sync"
\t"sync/atomic"
\t"time"
)
""",
        ),
        (
            """\tcola  chan peticionEscritura
\tlisto chan struct{} // se cierra cuando la escritora termina
}
""",
            """\tcola  chan peticionEscritura
\tlisto chan struct{} // se cierra cuando la escritora termina
\t// El cierre ordenado (M-05): muCierre excluye a Cerrar de
\t// las escrituras en curso, cerrado dice «ya no» a las
\t// nuevas, y cerrarUnaVez hace el segundo Cerrar inocuo.
\tmuCierre     sync.RWMutex
\tcerrado      atomic.Bool
\tcerrarUnaVez sync.Once
\terrCierre    error
\t// dirDiario es la carpeta del diario Markdown (M-01).
\tdirDiario string
}
""",
        ),
        (
            """// escribir manda una escritura a la cola única y espera su
// resultado: quien llama no toca la base, pide por canal.
func (a *Almacen) escribir(ctx context.Context, fn func(*sql.DB) error) error {
\tp := peticionEscritura{fn: fn, hecho: make(chan error, 1)}
""",
            """// escribir manda una escritura a la cola única y espera su
// resultado: quien llama no toca la base, pide por canal.
func (a *Almacen) escribir(ctx context.Context, fn func(*sql.DB) error) error {
\t// El cierre y la escritura se excluyen (M-05): mientras una
\t// escritura corre, Cerrar espera a que termine; una vez
\t// cerrado, escribir devuelve error en vez de enviar sobre
\t// un canal cerrado, que era un panic.
\ta.muCierre.RLock()
\tdefer a.muCierre.RUnlock()
\tif a.cerrado.Load() {
\t\treturn fmt.Errorf("la memoria está cerrada")
\t}
\tp := peticionEscritura{fn: fn, hecho: make(chan error, 1)}
""",
        ),
        (
            """// Cerrar agota la cola de escritura y cierra la base.
func (a *Almacen) Cerrar() error {
\tclose(a.cola)
\t<-a.listo
\treturn a.db.Close()
}
""",
            """// Cerrar agota la cola de escritura y cierra la base. Es
// seguro llamarlo dos veces y con escrituras en curso (M-05):
// el segundo Cerrar no hace nada, y las escrituras que están
// dentro terminan antes de que la cola se cierre.
func (a *Almacen) Cerrar() error {
\ta.cerrarUnaVez.Do(func() {
\t\ta.muCierre.Lock()
\t\ta.cerrado.Store(true)
\t\tclose(a.cola)
\t\ta.muCierre.Unlock()
\t\t<-a.listo
\t\ta.errCierre = a.db.Close()
\t})
\treturn a.errCierre
}
""",
        ),
        (
            """// Indexar mete un texto en el índice FTS5 para encontrarlo después.
func (a *Almacen) Indexar(ctx context.Context, clase, ref, texto string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\treturn indexarEn(ctx, db, clase, ref, texto)
\t})
}
""",
            """// Indexar mete un texto en el índice FTS5 para encontrarlo después.
func (a *Almacen) Indexar(ctx context.Context, clase, ref, texto string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\treturn indexarEn(ctx, db, clase, ref, texto)
\t})
}

// IndexarDocumento mete un documento de knowledge/ en el
// índice (M-02), con renovación: si el documento ya estaba,
// su texto viejo sale y entra el nuevo — reindexar al
// arrancar refleja la edición, no la duplica.
func (a *Almacen) IndexarDocumento(ctx context.Context, nombre, texto string) error {
\treturn a.escribir(ctx, func(db *sql.DB) error {
\t\tif _, err := db.ExecContext(ctx,
\t\t\t`DELETE FROM search_index WHERE kind = 'documento' AND ref_id = ?`, nombre); err != nil {
\t\t\treturn err
\t\t}
\t\treturn indexarEn(ctx, db, "documento", nombre, texto)
\t})
}
""",
        ),
    ],
    "internal/memory/facts.go": [
        (
            """\t\tif n, _ := res.RowsAffected(); n > 0 {
\t\t\tid, _ := res.LastInsertId()
\t\t\tif err := indexarEn(ctx, db, "hecho", fmt.Sprint(id), tema+": "+hecho); err != nil {
\t\t\t\treturn fmt.Errorf("indexar el hecho: %w", err)
\t\t\t}
\t\t}
\t\treturn nil
""",
            """\t\tif n, _ := res.RowsAffected(); n > 0 {
\t\t\tid, _ := res.LastInsertId()
\t\t\tif err := indexarEn(ctx, db, "hecho", fmt.Sprint(id), tema+": "+hecho); err != nil {
\t\t\t\treturn fmt.Errorf("indexar el hecho: %w", err)
\t\t\t}
\t\t\t// El espejo Markdown (M-01): el hecho nuevo se
\t\t\t// anota también en el diario del día, legible sin
\t\t\t// la base. El espejo no manda sobre el hecho.
\t\t\ta.anotarEnDiario(tema, hecho, fuente)
\t\t}
\t\treturn nil
""",
        ),
    ],
    "internal/memory/memory_test.go": [
        (
            """import (
\t"context"
\t"path/filepath"
\t"testing"
)
""",
            """import (
\t"context"
\t"os"
\t"path/filepath"
\t"strings"
\t"testing"
\t"time"
)
""",
        ),
        (
            """\tif tarea.Estado != TareaEnEspera {
\t\tt.Fatalf("la ejecutada huérfana debe quedar en espera, no en %q", tarea.Estado)
\t}
}
""",
            """\tif tarea.Estado != TareaEnEspera {
\t\tt.Fatalf("la ejecutada huérfana debe quedar en espera, no en %q", tarea.Estado)
\t}
}

// M-05: cerrar dos veces no es un panic, y escribir con la
// memoria cerrada es un error, no un envío a un canal muerto.
// (abrirPrueba cierra otra vez en su Cleanup: tercer Cerrar.)
func TestCerrarSeguro(t *testing.T) {
\ta := abrirPrueba(t)
\tctx := context.Background()
\tif err := a.Aprender(ctx, "cierre", "un hecho antes de cerrar", "prueba"); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := a.Cerrar(); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := a.Cerrar(); err != nil {
\t\tt.Fatalf("el segundo cierre debe ser inocuo: %v", err)
\t}
\tif err := a.Aprender(ctx, "cierre", "tras cerrar", "prueba"); err == nil {
\t\tt.Fatal("escribir tras cerrar debe devolver error")
\t}
}

// M-01 (entrada): las líneas-viñeta de MEMORY.md se aprenden
// como hechos de la casa, una sola vez aunque se reimporten.
func TestImportarMDAprendeLasLineas(t *testing.T) {
\ta := abrirPrueba(t)
\tctx := context.Background()
\truta := filepath.Join(t.TempDir(), "MEMORY.md")
\tcontenido := "# Memoria de la casa\\n\\nTexto suelto que no es un hecho.\\n\\n- la Legion vive en 192.168.1.72\\n- el puerto de Jellyfin es 8096\\n"
\tif err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
\t\tt.Fatal(err)
\t}
\tn, err := a.ImportarMD(ctx, ruta)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif n != 2 {
\t\tt.Fatalf("debían leerse 2 líneas: %d", n)
\t}
\tif _, err := a.ImportarMD(ctx, ruta); err != nil {
\t\tt.Fatal(err)
\t}
\thechos, err := a.HechosPorTema(ctx, "casa")
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif len(hechos) != 2 {
\t\tt.Fatalf("la reimportación no debe duplicar: %d hechos", len(hechos))
\t}
\tif n, err := a.ImportarMD(ctx, filepath.Join(t.TempDir(), "no-esta.md")); n != 0 || err != nil {
\t\tt.Fatalf("un MEMORY.md ausente no es error: %d, %v", n, err)
\t}
}

// M-01 (salida): el hecho nuevo aparece en el diario del día,
// una sola vez aunque se aprenda dos veces.
func TestDiarioReflejaLoAprendido(t *testing.T) {
\ta := abrirPrueba(t)
\tdir := filepath.Join(t.TempDir(), "DAILY")
\ta.FijarDiario(dir)
\tctx := context.Background()
\tfor i := 0; i < 2; i++ {
\t\tif err := a.Aprender(ctx, "casa", "el diario guarda este hecho", "prueba"); err != nil {
\t\t\tt.Fatal(err)
\t\t}
\t}
\truta := filepath.Join(dir, time.Now().UTC().Format("2006-01-02")+".md")
\tcrudo, err := os.ReadFile(ruta)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif n := strings.Count(string(crudo), "el diario guarda este hecho"); n != 1 {
\t\tt.Fatalf("el hecho debe aparecer una sola vez en el diario: %d\\n%s", n, crudo)
\t}
}

// M-02: un documento indexado se encuentra, y al reindexarlo
// el texto viejo deja de salir.
func TestIndexarDocumentoSeEncuentraYSeRenueva(t *testing.T) {
\ta := abrirPrueba(t)
\tctx := context.Background()
\tif err := a.IndexarDocumento(ctx, "guia.md", "el zorro marrón salta la cerca"); err != nil {
\t\tt.Fatal(err)
\t}
\tres, err := a.Buscar(ctx, "zorro", 5)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif len(res) != 1 || res[0].Clase != "documento" || res[0].Ref != "guia.md" {
\t\tt.Fatalf("el documento debía encontrarse: %+v", res)
\t}
\tif err := a.IndexarDocumento(ctx, "guia.md", "manual de la caldera y sus válvulas"); err != nil {
\t\tt.Fatal(err)
\t}
\tres, err = a.Buscar(ctx, "zorro", 5)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif len(res) != 0 {
\t\tt.Fatalf("el texto viejo no debe seguir saliendo: %+v", res)
\t}
\tres, err = a.Buscar(ctx, "caldera", 5)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif len(res) != 1 {
\t\tt.Fatalf("el texto nuevo debía encontrarse: %+v", res)
\t}
}
""",
        ),
    ],
    "internal/core/coordinator.go": [
        (
            """\tconversaciones  map[string]int64   // canal → conversación en curso
""",
            """\tconversaciones  map[string]int64   // canal|persona → conversación en curso (M-04)
""",
        ),
        (
            """// conversacionDe devuelve (o abre) la conversación de un canal.
func (c *Coordinador) conversacionDe(ctx context.Context, canal string) int64 {
\tc.mu.Lock()
\tdefer c.mu.Unlock()
\tif id, ok := c.conversaciones[canal]; ok {
\t\treturn id
\t}
\tid, err := c.memoria.NuevaConversacion(ctx, canal)
\tif err != nil {
\t\tc.log.Error("coordinador: abrir conversación: %v", err)
\t\treturn 0
\t}
\tc.conversaciones[canal] = id
\treturn id
}
""",
            """// conversacionDe devuelve (o abre) la conversación de un
// interlocutor en un canal (M-04): la clave es canal y
// persona. Por «api» entran Esequiel y Muse, y compartir la
// conversación mezclaba el historial reciente de uno en el
// contexto del otro; cada quien tiene la suya.
func (c *Coordinador) conversacionDe(ctx context.Context, pet Peticion) int64 {
\tclave := pet.Canal + "|" + pet.Quien
\tc.mu.Lock()
\tdefer c.mu.Unlock()
\tif id, ok := c.conversaciones[clave]; ok {
\t\treturn id
\t}
\tid, err := c.memoria.NuevaConversacion(ctx, clave)
\tif err != nil {
\t\tc.log.Error("coordinador: abrir conversación: %v", err)
\t\treturn 0
\t}
\tc.conversaciones[clave] = id
\treturn id
}
""",
        ),
        (
            """\tconvID := c.conversacionDe(ctx, pet.Canal)
""",
            """\tconvID := c.conversacionDe(ctx, pet)
""",
        ),
    ],
    "internal/core/lifecycle.go": [
        (
            """\tmem, err := memory.Abrir(cfg.RutaBaseDeDatos())
\tif err != nil {
\t\treturn nil, fmt.Errorf("abrir la memoria: %w", err)
\t}
""",
            """\tmem, err := memory.Abrir(cfg.RutaBaseDeDatos())
\tif err != nil {
\t\treturn nil, fmt.Errorf("abrir la memoria: %w", err)
\t}

\t// La memoria Markdown y el conocimiento entran al arrancar
\t// (M-01, M-02): MEMORY.md se aprende como hechos de la
\t// casa, el diario DAILY/ reflejará lo que Igor aprenda, y
\t// los documentos de knowledge/ quedan indexados para la
\t// búsqueda. Lo que Esequiel escribe a mano, Igor lo sabe.
\tmem.FijarDiario(filepath.Join(cfg.DirMemoria(), "DAILY"))
\tif n, err := mem.ImportarMD(context.Background(), filepath.Join(cfg.DirMemoria(), "MEMORY.md")); err != nil {
\t\tlog.Aviso("memoria: importar MEMORY.md: %v", err)
\t} else if n > 0 {
\t\tlog.Info("memoria: %d líneas leídas de MEMORY.md", n)
\t}
\tingerirConocimiento(context.Background(), mem, filepath.Join(cfg.BaseDir, "knowledge"), log)
""",
        ),
        (
            """\t\tcliente = brain.NuevoClienteQwen(cfgModelos)
\t\tcauce = brain.NuevoCauceSerial(cliente)
\t\tcauce.Arrancar()
\t\tcerebro = cauce
""",
            """\t\tcliente = brain.NuevoClienteQwen(cfgModelos)
\t\tcauce = brain.NuevoCauceSerial(cliente)
\t\tcauce.Arrancar()
\t\tcerebro = cauce
\t\t// El adaptador declarado se rinde en el arranque (M-03):
\t\t// la declaración ya no es letra muerta que nadie lee.
\t\tif cfgModelos.AdaptadorArchivo != "" {
\t\t\tlog.Info("adaptador LoRA: %s en %s (lo carga llama.cpp al arrancar con --lora)", cfgModelos.AdaptadorArchivo, cfgModelos.AdaptadorLoRA.Ruta)
\t\t} else {
\t\t\tlog.Info("adaptador LoRA: declarado en %s, aún sin archivo; el modo de la casa vive en los archivos", cfgModelos.AdaptadorLoRA.Ruta)
\t\t}
""",
        ),
        (
            """\tlog.Info("Igor está en pie: %d herramientas registradas", len(registro.Lista()))
\treturn ig, nil
}
""",
            """\tlog.Info("Igor está en pie: %d herramientas registradas", len(registro.Lista()))
\treturn ig, nil
}

// ingerirConocimiento mete los documentos de knowledge/ en el
// índice de búsqueda (M-02): .md y .txt, solo la primera
// planta. Sin carpeta o sin documentos, no pasa nada.
func ingerirConocimiento(ctx context.Context, mem *memory.Almacen, dir string, log *Bitacora) {
\tentradas, err := os.ReadDir(dir)
\tif err != nil {
\t\treturn
\t}
\tn := 0
\tfor _, e := range entradas {
\t\tif e.IsDir() {
\t\t\tcontinue
\t\t}
\t\tnombre := e.Name()
\t\tif !strings.HasSuffix(nombre, ".md") && !strings.HasSuffix(nombre, ".txt") {
\t\t\tcontinue
\t\t}
\t\tb, err := os.ReadFile(filepath.Join(dir, nombre))
\t\tif err != nil {
\t\t\tcontinue
\t\t}
\t\tif err := mem.IndexarDocumento(ctx, nombre, string(b)); err == nil {
\t\t\tn++
\t\t}
\t}
\tif n > 0 {
\t\tlog.Info("conocimiento: %d documentos indexados desde knowledge/", n)
\t}
}
""",
        ),
    ],
    "internal/brain/qwen.go": [
        (
            """\tContextoTokens int    `json:"contexto_tokens"`
\tKVCache        string `json:"kv_cache"`
}
""",
            """\t// AdaptadorLoRA es la declaración del adaptador de la
\t// casa (M-03): la carpeta donde vive y su nota. Igor la
\t// lee y la resuelve en cada arranque; quien lo aplica al
\t// servir es llama.cpp, que lo carga al arrancar con
\t// --lora — Igor no sirve el modelo, pregunta.
\tAdaptadorLoRA struct {
\t\tRuta string `json:"ruta"`
\t\tNota string `json:"nota"`
\t} `json:"adaptador_lora"`
\t// AdaptadorArchivo es el .gguf hallado en la carpeta
\t// declarada al cargar la configuración; vacío si la casa
\t// aún no tiene un adaptador entrenado que aplicar.
\tAdaptadorArchivo string `json:"-"`
\tContextoTokens   int    `json:"contexto_tokens"`
\tKVCache          string `json:"kv_cache"`
}
""",
        ),
        (
            """\tvar cfg ConfigModelos
\tif err := json.Unmarshal(crudo, &cfg); err != nil {
\t\treturn nil, fmt.Errorf("interpretar model-config.json: %w", err)
\t}
\treturn &cfg, nil
}
""",
            """\tvar cfg ConfigModelos
\tif err := json.Unmarshal(crudo, &cfg); err != nil {
\t\treturn nil, fmt.Errorf("interpretar model-config.json: %w", err)
\t}
\t// La declaración del adaptador se resuelve aquí (M-03): la
\t// carpeta declarada se mira en cada arranque y el primer
\t// .gguf que guarde es el adaptador de la casa. Sin archivo
\t// no hay adaptador que aplicar — y el arranque lo dice.
\tif cfg.AdaptadorLoRA.Ruta != "" {
\t\tentradas, _ := os.ReadDir(filepath.Join(dirBase, cfg.AdaptadorLoRA.Ruta))
\t\tfor _, e := range entradas {
\t\t\tif !e.IsDir() && strings.HasSuffix(e.Name(), ".gguf") {
\t\t\t\tcfg.AdaptadorArchivo = e.Name()
\t\t\t\tbreak
\t\t\t}
\t\t}
\t}
\treturn &cfg, nil
}
""",
        ),
        (
            """\treturn &ClienteQwen{
\t\tcfg:   cfg,
\t\thttp:  &http.Client{Timeout: 10 * time.Minute},
\t\torden: []Extremo{cfg.Cerebros.Principal, cfg.Cerebros.Suplente},
\t}
}
""",
            """\treturn &ClienteQwen{
\t\tcfg:   cfg,
\t\thttp:  &http.Client{Timeout: 10 * time.Minute},
\t\torden: []Extremo{cfg.Cerebros.Principal, cfg.Cerebros.Suplente},
\t}
}

// Adaptador devuelve el nombre del adaptador LoRA resuelto
// de la configuración (M-03), o "" si la casa aún no tiene
// uno entrenado.
func (c *ClienteQwen) Adaptador() string { return c.cfg.AdaptadorArchivo }
""",
        ),
    ],
}

NUEVOS = {
    "internal/memory/markdown.go": """// El puente con la memoria Markdown (M-01): MEMORY.md entra
// como hechos al arrancar y el diario DAILY/ refleja lo que
// Igor aprende. Los archivos son la cara legible de la
// memoria; la base sigue siendo la que manda al operar.
package memory

import (
\t"context"
\t"os"
\t"path/filepath"
\t"strings"
\t"time"
)

// FijarDiario fija la carpeta del diario Markdown (DAILY/):
// cada hecho nuevo se anota en el archivo de su día.
func (a *Almacen) FijarDiario(dir string) { a.dirDiario = dir }

// anotarEnDiario añade un hecho nuevo al archivo del día. Lo
// llama la escritora desde Aprender, solo para hechos que
// acaban de nacer. Un fallo del espejo no tumba el hecho: la
// base ya lo guarda, y el diario es su reflejo, no su dueño.
func (a *Almacen) anotarEnDiario(tema, hecho, fuente string) {
\tif a.dirDiario == "" {
\t\treturn
\t}
\tinstante := time.Now().UTC()
\tif err := os.MkdirAll(a.dirDiario, 0o755); err != nil {
\t\treturn
\t}
\tlinea := "- " + instante.Format("15:04") + " · " + tema + " — " + hecho
\tif fuente != "" {
\t\tlinea += " (fuente: " + fuente + ")"
\t}
\truta := filepath.Join(a.dirDiario, instante.Format("2006-01-02")+".md")
\tf, err := os.OpenFile(ruta, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
\tif err != nil {
\t\treturn
\t}
\tdefer f.Close()
\t_, _ = f.WriteString(linea + "\\n")
}

// ImportarMD aprende las líneas-viñeta (las que empiezan por
// «- ») de un archivo Markdown como hechos de la casa: lo que
// Esequiel escribe a mano en MEMORY.md, Igor lo sabe al
// arrancar — la corrección se hace permanente escribiéndola
// donde se lee en cada arranque —. Devuelve cuántas líneas se
// leyeron; reimportar no duplica (el hecho ya está). Un
// archivo ausente no es un error: la casa puede no tenerlo.
func (a *Almacen) ImportarMD(ctx context.Context, ruta string) (int, error) {
\tcrudo, err := os.ReadFile(ruta)
\tif os.IsNotExist(err) {
\t\treturn 0, nil
\t}
\tif err != nil {
\t\treturn 0, err
\t}
\tn := 0
\tfor _, linea := range strings.Split(string(crudo), "\\n") {
\t\tlinea = strings.TrimSpace(linea)
\t\tif !strings.HasPrefix(linea, "- ") {
\t\t\tcontinue
\t\t}
\t\ttexto := strings.TrimSpace(strings.TrimPrefix(linea, "- "))
\t\tif texto == "" {
\t\t\tcontinue
\t\t}
\t\tif err := a.Aprender(ctx, "casa", texto, "MEMORY.md"); err != nil {
\t\t\treturn n, err
\t\t}
\t\tn++
\t}
\treturn n, nil
}
""",
    "internal/core/conversaciones_test.go": """package core

import (
\t"context"
\t"path/filepath"
\t"testing"

\t"igor/internal/contrato"
\t"igor/internal/memory"
)

// M-04: por el mismo canal («api») entran dos personas, y
// cada una tiene SU conversación: el historial reciente de
// uno no se mezcla en el contexto del otro.
func TestConversacionPorPersonaNoPorCanal(t *testing.T) {
\tmem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tdefer mem.Cerrar()
\tc := &Coordinador{memoria: mem, conversaciones: map[string]int64{}}
\tctx := context.Background()
\tdeEsequiel := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienEsequiel})
\tdeClaude := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienMuse})
\tif deEsequiel == 0 || deClaude == 0 || deEsequiel == deClaude {
\t\tt.Fatalf("cada persona, su conversación: esequiel=%d claude=%d", deEsequiel, deClaude)
\t}
\tif otra := c.conversacionDe(ctx, Peticion{Canal: "api", Quien: contrato.QuienEsequiel}); otra != deEsequiel {
\t\tt.Fatalf("la misma persona en el mismo canal sigue en su conversación: %d != %d", otra, deEsequiel)
\t}
}
""",
    "internal/brain/qwen_test.go": """package brain

import (
\t"os"
\t"path/filepath"
\t"testing"
)

const configPrueba = `{
  "modelo": {"nombre": "Qwen3-4B", "formato": "GGUF Q4_K_M"},
  "cerebros": {
    "principal": {"maquina": "Legion", "extremo": "http://127.0.0.1:8081"},
    "suplente": {"maquina": "MSI", "extremo": "http://127.0.0.1:8080"}
  },
  "adaptador_lora": {"ruta": "models/adapters/", "nota": "el modo de la casa"},
  "contexto_tokens": 4096,
  "kv_cache": "q8_0"
}`

func escribirConfigPrueba(t *testing.T) string {
\tt.Helper()
\tbase := t.TempDir()
\tif err := os.MkdirAll(filepath.Join(base, "models", "adapters"), 0o755); err != nil {
\t\tt.Fatal(err)
\t}
\tif err := os.WriteFile(filepath.Join(base, "models", "model-config.json"), []byte(configPrueba), 0o644); err != nil {
\t\tt.Fatal(err)
\t}
\treturn base
}

// M-03: la declaración del adaptador se parsea y se resuelve:
// sin archivo en la carpeta declarada, no hay adaptador; con
// un .gguf, el arranque lo encuentra por su nombre.
func TestAdaptadorSeResuelveDeLaCarpetaDeclarada(t *testing.T) {
\tbase := escribirConfigPrueba(t)
\tcfg, err := CargarConfigModelos(base)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif cfg.AdaptadorLoRA.Ruta != "models/adapters/" {
\t\tt.Fatalf("la declaración debía parsearse: %q", cfg.AdaptadorLoRA.Ruta)
\t}
\tif cfg.AdaptadorArchivo != "" {
\t\tt.Fatalf("sin .gguf no hay adaptador: %q", cfg.AdaptadorArchivo)
\t}
\tif err := os.WriteFile(filepath.Join(base, "models", "adapters", "modo.gguf"), []byte("gguf"), 0o644); err != nil {
\t\tt.Fatal(err)
\t}
\tcfg, err = CargarConfigModelos(base)
\tif err != nil {
\t\tt.Fatal(err)
\t}
\tif cfg.AdaptadorArchivo != "modo.gguf" {
\t\tt.Fatalf("el adaptador debía resolverse: %q", cfg.AdaptadorArchivo)
\t}
\tif got := NuevoClienteQwen(cfg).Adaptador(); got != "modo.gguf" {
\t\tt.Fatalf("el cliente debía rendir el adaptador: %q", got)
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
print("Frente 4 aplicado: M-05, M-01, M-02, M-04, M-03.")
