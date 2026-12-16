package core

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/memory"
	"igor/internal/tools/remote"
)

// Cobertura de los sitios críticos que mutator no
// ejecutaba (347 sin cobertura, 2026-12-15): puerta de
// correo, configuración y llaves, captura de dictado,
// arrendamiento, identidad, dataset y guardas sin brazo.

func coordinadorCobertura(t *testing.T) *Coordinador {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { mem.Cerrar() })
	return &Coordinador{
		log:            BitacoraEnMemoria(nil),
		memoria:        mem,
		identidad:      "Soy Igor.",
		conversaciones: map[string]int64{},
	}
}

func TestTechoPresupuesto(t *testing.T) {
	if (Presupuesto{}).Techo("memoria") != 0 {
		t.Fatal("sin regiones el techo es cero")
	}
	p := Presupuesto{Regiones: map[string]int{"memoria": 1920}}
	if p.Techo("memoria") != 1920 || p.Techo("otra") != 0 {
		t.Fatal("techo nombrado sí, región ausente cero")
	}
}

func TestCargarConfiguracion(t *testing.T) {
	if _, err := Cargar(t.TempDir()); err == nil {
		t.Fatal("sin config.json debe fallar")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{roto"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Cargar(dir); err == nil {
		t.Fatal("config.json ilegible debe fallar")
	}
	// Vacío: valores por defecto de la casa.
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IGOR_API_KEY_ESEQUIEL", "")
	t.Setenv("IGOR_API_KEY_CLAUDE", "")
	cfg, err := Cargar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servidor.Escucha != "127.0.0.1:8471" || cfg.Datos.Directorio != "data" ||
		cfg.Datos.BaseDeDatos != filepath.Join("data", "igor.db") || cfg.BaseDir != dir {
		t.Fatalf("defectos mal resueltos: %+v", cfg)
	}
	if cfg.APIKeyEsequiel != "" || cfg.APIKeyClaude != "" {
		t.Fatal("sin entorno ni archivo local no hay llaves")
	}
	// Explícito manda sobre defecto; la base cuelga del
	// directorio nombrado, no de «data».
	if err := os.WriteFile(filepath.Join(dir, "config.json"),
		[]byte(`{"servidor":{"escucha":"0.0.0.0:9000"},"datos":{"directorio":"almacen"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = Cargar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Servidor.Escucha != "0.0.0.0:9000" || cfg.Datos.BaseDeDatos != filepath.Join("almacen", "igor.db") {
		t.Fatalf("explícito no mandó: %+v", cfg)
	}
}

func TestCargarLlavesEntornoYLocal(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.local.json"),
		[]byte(`{"api_key_esequiel":"local-e","api_key_claude":"local-c"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	// Solo local: cada identidad se resuelve por separado.
	t.Setenv("IGOR_API_KEY_ESEQUIEL", "")
	t.Setenv("IGOR_API_KEY_CLAUDE", "")
	cfg, err := Cargar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKeyEsequiel != "local-e" || cfg.APIKeyClaude != "local-c" {
		t.Fatal("el archivo local debió llenar ambas llaves")
	}
	// Entorno manda en su identidad; la otra sigue del local.
	t.Setenv("IGOR_API_KEY_ESEQUIEL", "entorno-e")
	cfg, err = Cargar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.APIKeyEsequiel != "entorno-e" || cfg.APIKeyClaude != "local-c" {
		t.Fatal("entorno manda por identidad, sin pisar la otra")
	}
	// Local ilegible se dice, no se traga (repasada 2026-12-15).
	if err := os.WriteFile(filepath.Join(dir, "config.local.json"), []byte("{roto"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IGOR_API_KEY_ESEQUIEL", "")
	if _, err = Cargar(dir); err == nil {
		t.Fatal("local ilegible debía detener la carga diciéndolo")
	}
}

// La puerta del correo: sin brazo nada; con brazo, sin
// autorización declarada ni marcar ni archivar corren.
func TestPuertaCorreoManos(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	if _, err := c.ListarCorreoManos(ctx, "ezekiel", 5, QuienEsequiel); err == nil {
		t.Fatal("listar sin brazo debe fallar")
	}
	if _, err := c.LeerCorreoManos(ctx, "ezekiel", 1, QuienEsequiel); err == nil {
		t.Fatal("leer sin brazo debe fallar")
	}
	if _, err := c.MarcarLeidoManos(ctx, "ezekiel", []int{1}, QuienEsequiel, "fallo"); err == nil {
		t.Fatal("marcar sin brazo debe fallar")
	}
	if _, err := c.ArchivarManos(ctx, "ezekiel", []int{1}, QuienEsequiel, "fallo"); err == nil {
		t.Fatal("archivar sin brazo debe fallar")
	}
	c.brazo = &remote.Brazo{}
	for _, autorizacion := range []string{"", "   "} {
		if _, err := c.MarcarLeidoManos(ctx, "ezekiel", []int{1}, QuienEsequiel, autorizacion); err == nil ||
			!strings.Contains(err.Error(), "fallo por lote") {
			t.Fatalf("marcar sin autorización debió negarse: %v", err)
		}
		if _, err := c.ArchivarManos(ctx, "ezekiel", []int{1}, QuienEsequiel, autorizacion); err == nil ||
			!strings.Contains(err.Error(), "fallo por lote") {
			t.Fatalf("archivar sin autorización debió negarse: %v", err)
		}
	}
}

func TestClasesRemitentes(t *testing.T) {
	dir := t.TempDir()
	imp, ruido, err := clasesRemitentes(dir)
	if err == nil || len(imp) != 0 || len(ruido) != 0 {
		t.Fatal("sin libreta: clases vacías y error declarado, no todos desconocidos en silencio")
	}
	contenido := "# Remitentes\n\n## Importantes\n- smart-tag.net\n\n## Ruido\n- spam.example.com\n\n## Otros\n- suelto.example.org\n"
	if err := os.WriteFile(filepath.Join(dir, "REMITENTES.md"), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, ruido, err = clasesRemitentes(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !imp["smart-tag.net"] || !ruido["spam.example.com"] {
		t.Fatalf("secciones mal leídas: %v %v", imp, ruido)
	}
	if imp["suelto.example.org"] || ruido["suelto.example.org"] {
		t.Fatal("sección no nombrada no clasifica")
	}
}

// Captura: solo el dueño, propone sin escribir, el «bien»
// escribe y limpia, el «no» descarta sin escribir.
func TestCapturarDictadoCompleto(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	hecho := "Atlas es el servidor futuro de Igor, con una RTX 3090 de 24 GB."
	if _, ok := c.capturarDictado(ctx, Peticion{Quien: "claude"}, hecho, strings.ToLower(hecho)); ok {
		t.Fatal("el dictado de otro no se captura")
	}
	resp, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel}, hecho, strings.ToLower(hecho))
	if !ok || !strings.Contains(resp, "¿Lo guardo") {
		t.Fatalf("debió proponer: %q %v", resp, ok)
	}
	propuesta, err := c.memoria.Estado(ctx, clavePropuestaNota)
	if err != nil || !strings.Contains(propuesta, hecho) {
		t.Fatalf("la propuesta debió quedar viva: %q %v", propuesta, err)
	}
	// Texto ajeno con propuesta viva no la traga ni la borra.
	if _, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel}, "revisa la casa", "revisa la casa"); ok {
		t.Fatal("texto ajeno no confirma ni descarta")
	}
	if propuesta, _ = c.memoria.Estado(ctx, clavePropuestaNota); !strings.Contains(propuesta, hecho) {
		t.Fatal("la propuesta debió seguir viva")
	}
	resp, ok = c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel}, "bien", "bien")
	if !ok || !strings.HasPrefix(resp, "Guardado.") {
		t.Fatalf("el bien debió guardar: %q %v", resp, ok)
	}
	if propuesta, _ = c.memoria.Estado(ctx, clavePropuestaNota); propuesta != "" {
		t.Fatal("guardada la propuesta, la clave se limpia")
	}
	// Segunda vuelta: el «no» descarta sin guardar.
	if _, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel}, hecho, strings.ToLower(hecho)); !ok {
		t.Fatal("debió proponer otra vez")
	}
	resp, ok = c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel}, "no", "no")
	if !ok || !strings.Contains(resp, "Descartado") {
		t.Fatalf("el no debió descartar: %q %v", resp, ok)
	}
	if propuesta, _ = c.memoria.Estado(ctx, clavePropuestaNota); propuesta != "" {
		t.Fatal("descartada la propuesta, la clave se limpia")
	}
}

func TestLiberarArrendamiento(t *testing.T) {
	a := NuevoArrendamiento()
	epoca, ok := a.Reclamar("msi", time.Minute)
	if !ok {
		t.Fatal("reclamo inicial")
	}
	a.Liberar("legion", epoca)
	if titular, _ := a.Titular(); titular != "msi" {
		t.Fatal("otro titular no libera lo ajeno")
	}
	a.Liberar("msi", epoca+1)
	if titular, _ := a.Titular(); titular != "msi" {
		t.Fatal("época falsa no libera")
	}
	if a.Latido("legion", epoca, time.Minute) {
		t.Fatal("latido de otro titular no renueva")
	}
	a.Liberar("msi", epoca)
	if titular, _ := a.Titular(); titular != "" || a.Vigente(epoca) {
		t.Fatal("liberado, no queda titular ni vigencia")
	}
}

func TestIdentidadYPersonalidad(t *testing.T) {
	dir := t.TempDir()
	if id := leerIdentidad(dir); !strings.Contains(id, "mayordomo") {
		t.Fatalf("sin archivos, identidad por defecto: %q", id)
	}
	perfil := "# Perfil\n\n## Historia\nsecreto largo\n\n## Estilo\nconcreto y conciso\n\n## Otra\nfuera\n"
	extracto := extractoPersonalidad(perfil)
	if !strings.Contains(extracto, "concreto y conciso") || strings.Contains(extracto, "secreto") ||
		strings.Contains(extracto, "fuera") {
		t.Fatalf("extracto mal cortado: %q", extracto)
	}
	if extractoPersonalidad("sin secciones") != "sin secciones" {
		t.Fatal("sin secciones operativas, el perfil entero")
	}
	if err := os.WriteFile(filepath.Join(dir, "IDENTITY.md"), []byte("Soy Igor."), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "PERSONALITY.md"), []byte(perfil), 0o644); err != nil {
		t.Fatal(err)
	}
	id := leerIdentidad(dir)
	if !strings.Contains(id, "Soy Igor.") || !strings.Contains(id, "concreto") {
		t.Fatalf("identidad compuesta mal: %q", id)
	}
}

func TestMarcarParaDataset(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	if _, _, err := c.MarcarParaDataset(ctx, "api", QuienEsequiel); err == nil {
		t.Fatal("sin dataset conectado debe fallar")
	}
	ds, err := memory.AbrirDataset(filepath.Join(t.TempDir(), "dataset.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	c.dataset = ds
	if _, _, err := c.MarcarParaDataset(ctx, "api", QuienEsequiel); err == nil {
		t.Fatal("sin conversación no hay nada que marcar")
	}
	clave := "api|" + QuienEsequiel
	conv, err := c.memoria.NuevaConversacion(ctx, clave)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.memoria.AnotarMensaje(ctx, conv, "usuario", "pregunta suelta"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := c.MarcarParaDataset(ctx, "api", QuienEsequiel); err == nil {
		t.Fatal("intercambio incompleto no se marca")
	}
	if _, err := c.memoria.AnotarMensaje(ctx, conv, "igor", "respuesta buena"); err != nil {
		t.Fatal(err)
	}
	ejemplo, agregado, err := c.MarcarParaDataset(ctx, "api", QuienEsequiel)
	if err != nil || !agregado {
		t.Fatalf("debió marcar el par completo: %v %v", agregado, err)
	}
	if ejemplo.Peticion != "pregunta suelta" || ejemplo.Respuesta != "respuesta buena" ||
		ejemplo.Origen != "marcada" {
		t.Fatalf("par mal leído: %+v", ejemplo)
	}
}

// Guardas sin brazo: cada procesador se niega con nombre,
// ninguno inventa un parte.
func TestProcesadoresSinBrazo(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	if _, err := c.ProcesarActualizaciones(ctx); err == nil {
		t.Fatal("actualizaciones sin brazo")
	}
	if _, err := c.ProcesarCenso(ctx); err == nil {
		t.Fatal("censo sin brazo")
	}
	if _, err := c.ProcesarCensos(ctx); err == nil {
		t.Fatal("censos sin brazo")
	}
	if _, err := c.ProcesarCorreo(ctx); err == nil {
		t.Fatal("correo sin brazo")
	}
	if _, err := c.ProcesarMultimedia(ctx); err == nil {
		t.Fatal("multimedia sin brazo")
	}
	if _, err := c.ProcesarConsumo(ctx); err == nil {
		t.Fatal("consumo sin brazo")
	}
	if _, err := c.ProcesarPendientes(ctx); err == nil {
		t.Fatal("pendientes sin brazo")
	}
	if _, err := c.ProcesarInventarios(ctx); err == nil {
		t.Fatal("inventarios sin brazo")
	}
	if _, err := c.ProcesarIngresos(ctx); err == nil {
		t.Fatal("ingresos sin brazo")
	}
	if resp := c.respuestaDeTunel(ctx); !strings.Contains(resp, "no está configurado") {
		t.Fatalf("túnel sin brazo dice el hueco: %q", resp)
	}
}

// Estados de vigía: ida y vuelta por memoria, y estado
// ilegible degrada a vacío sin romper.
func TestEstadosVigiaIdaYVuelta(t *testing.T) {
	ctx := context.Background()
	c := coordinadorCobertura(t)
	if e := c.cargarEstadoVigiaCorreo(ctx); e.Propuestas == nil || len(e.Propuestas) != 0 {
		t.Fatal("sin estado, propuestas vacías no nulas")
	}
	c.guardarEstadoVigiaCorreo(ctx, estadoVigiaCorreo{
		Propuestas: map[string]propuestaRemitente{"spam.example.com": {}},
	})
	if e := c.cargarEstadoVigiaCorreo(ctx); len(e.Propuestas) != 1 {
		t.Fatalf("ida y vuelta correo: %+v", e)
	}
	if err := c.memoria.FijarEstado(ctx, "vigia-correo", "{roto"); err != nil {
		t.Fatal(err)
	}
	if e := c.cargarEstadoVigiaCorreo(ctx); e.Propuestas == nil {
		t.Fatal("estado ilegible degrada a mapa vacío")
	}
	c.guardarEstadoVigiaPartes(ctx, estadoVigiaPartes{
		Propuestas: map[string]propuestaParte{"consumo": {}},
	})
	if e := c.cargarEstadoVigiaPartes(ctx); len(e.Propuestas) != 1 {
		t.Fatalf("ida y vuelta partes: %+v", e)
	}
	if err := c.memoria.FijarEstado(ctx, "vigia-partes", `{"propuestas":null}`); err != nil {
		t.Fatal(err)
	}
	if e := c.cargarEstadoVigiaPartes(ctx); e.Propuestas == nil {
		t.Fatal("propuestas nulas se reponen como mapa vacío")
	}
}
