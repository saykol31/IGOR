package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/memory"
	"igor/internal/monitor"
	"igor/internal/tools/remote"
)

// brazoMentira es el brazo de mentira de la rebanada de la
// interfaz (2026-12-15): registra cada llamada y devuelve
// lo que el guion del test preparó, errores incluidos.
// Sin guion, cada mano devuelve vacío sin error: el flujo
// decide, la mentira no inventa.
type brazoMentira struct {
	mu       sync.Mutex
	llamadas []string

	instantaneas   []string
	instantaneaPor map[string]contrato.Instantanea
	inventarios    []string
	inventarioPor  map[string]contrato.InventarioFotos
	ingresos       []string
	ingresoPor     map[string]contrato.IngresoFotos
	multimedia     []string
	multimediaPor  map[string]contrato.InventarioMultimedia
	censos         []string
	censoPor       map[string]contrato.CensoRed
	datosCorriente []byte

	buzones           []remote.BuzonCorreo
	remitentes        map[string]int
	correoLista       []remote.CorreoResumen
	archivadosUIDs    []int
	marcadosTandas    []int
	llamadasMarcar    int
	fallarMarcarDesde int
	correoLeido       remote.CorreoLeido
	correoLeidoPor    map[int]remote.CorreoLeido
	leidosUIDs        []int
	errLeerPor        map[int]error
	paquetes          []string
	servicios         []contrato.Servicio

	// recolector es el guion de RecolectorCorriendo: se
	// consume en orden; agotado, la mano no corre.
	recolector []bool

	// errPor inyecta el error de una mano por su nombre.
	errPor map[string]error
}

func (b *brazoMentira) anotar(nombre string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.llamadas = append(b.llamadas, nombre)
	return b.errPor[nombre]
}

func (b *brazoMentira) llamo(nombre string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, l := range b.llamadas {
		if l == nombre {
			return true
		}
	}
	return false
}

func (b *brazoMentira) ListarInstantaneas(ctx context.Context) ([]string, error) {
	return b.instantaneas, b.anotar("ListarInstantaneas")
}
func (b *brazoMentira) LeerInstantanea(ctx context.Context, nombre string) (contrato.Instantanea, error) {
	err := b.anotar("LeerInstantanea")
	inst, ok := b.instantaneaPor[nombre]
	if err == nil && !ok {
		err = errors.New("instantánea ilegible")
	}
	return inst, err
}
func (b *brazoMentira) ListarInventarios(ctx context.Context) ([]string, error) {
	return b.inventarios, b.anotar("ListarInventarios")
}
func (b *brazoMentira) LeerInventario(ctx context.Context, nombre string) (contrato.InventarioFotos, error) {
	err := b.anotar("LeerInventario")
	inv, ok := b.inventarioPor[nombre]
	if err == nil && !ok {
		err = errors.New("inventario ilegible")
	}
	return inv, err
}
func (b *brazoMentira) ListarIngresos(ctx context.Context) ([]string, error) {
	err := b.anotar("ListarIngresos")
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.ingresos...), err
}
func (b *brazoMentira) LeerIngreso(ctx context.Context, nombre string) (contrato.IngresoFotos, error) {
	err := b.anotar("LeerIngreso")
	ing, ok := b.ingresoPor[nombre]
	if err == nil && !ok {
		err = errors.New("ingreso ilegible")
	}
	return ing, err
}
func (b *brazoMentira) ListarMultimedia(ctx context.Context) ([]string, error) {
	return b.multimedia, b.anotar("ListarMultimedia")
}
func (b *brazoMentira) LeerMultimedia(ctx context.Context, nombre string) (contrato.InventarioMultimedia, error) {
	err := b.anotar("LeerMultimedia")
	inv, ok := b.multimediaPor[nombre]
	if err == nil && !ok {
		err = errors.New("multimedia ilegible")
	}
	return inv, err
}
func (b *brazoMentira) ListarCensos(ctx context.Context) ([]string, error) {
	return b.censos, b.anotar("ListarCensos")
}
func (b *brazoMentira) LeerCenso(ctx context.Context, nombre string) (contrato.CensoRed, error) {
	err := b.anotar("LeerCenso")
	censo, ok := b.censoPor[nombre]
	if err == nil && !ok {
		err = errors.New("censo ilegible")
	}
	return censo, err
}
func (b *brazoMentira) LeerDatosCorriente(ctx context.Context) ([]byte, error) {
	return b.datosCorriente, b.anotar("LeerDatosCorriente")
}
func (b *brazoMentira) ContarCorreo(ctx context.Context) ([]remote.BuzonCorreo, error) {
	return b.buzones, b.anotar("ContarCorreo")
}
func (b *brazoMentira) ContarRemitentes(ctx context.Context) (map[string]int, error) {
	return b.remitentes, b.anotar("ContarRemitentes")
}
func (b *brazoMentira) ListarCorreo(ctx context.Context, buzon string, limite int) ([]remote.CorreoResumen, error) {
	return b.correoLista, b.anotar("ListarCorreo")
}
func (b *brazoMentira) LeerCorreo(ctx context.Context, buzon string, uid int) (remote.CorreoLeido, error) {
	err := b.anotar("LeerCorreo")
	b.mu.Lock()
	b.leidosUIDs = append(b.leidosUIDs, uid)
	b.mu.Unlock()
	if err == nil {
		err = b.errLeerPor[uid]
	}
	if leido, ok := b.correoLeidoPor[uid]; ok {
		return leido, err
	}
	return b.correoLeido, err
}
func (b *brazoMentira) MarcarLeidoCorreo(ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error) {
	if err := b.anotar("MarcarLeidoCorreo"); err != nil {
		return nil, err
	}
	b.mu.Lock()
	b.llamadasMarcar++
	b.marcadosTandas = append(b.marcadosTandas, len(uids))
	falla := b.fallarMarcarDesde > 0 && b.llamadasMarcar >= b.fallarMarcarDesde
	b.mu.Unlock()
	if falla {
		return nil, fmt.Errorf("marcar leído falló en la Legion (simulado, tanda %d)", b.llamadasMarcar)
	}
	// Como la mano real: devuelve el lote verificado, leído.
	porUID := map[int]remote.CorreoResumen{}
	for _, correo := range b.correoLista {
		porUID[correo.UID] = correo
	}
	var marcados []remote.CorreoResumen
	for _, uid := range uids {
		correo := porUID[uid]
		correo.UID = uid
		correo.Leido = true
		marcados = append(marcados, correo)
	}
	return marcados, nil
}
func (b *brazoMentira) ArchivarCorreo(ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error) {
	if err := b.anotar("ArchivarCorreo"); err != nil {
		return nil, err
	}
	b.mu.Lock()
	b.archivadosUIDs = append(b.archivadosUIDs, uids...)
	b.mu.Unlock()
	porUID := map[int]remote.CorreoResumen{}
	for _, correo := range b.correoLista {
		porUID[correo.UID] = correo
	}
	var archivados []remote.CorreoResumen
	for _, uid := range uids {
		correo := porUID[uid]
		correo.UID = uid
		archivados = append(archivados, correo)
	}
	return archivados, nil
}
func (b *brazoMentira) ContarActualizaciones(ctx context.Context) ([]string, error) {
	return b.paquetes, b.anotar("ContarActualizaciones")
}
func (b *brazoMentira) ServiciosConVeredicto(ctx context.Context) []contrato.Servicio {
	_ = b.anotar("ServiciosConVeredicto")
	return b.servicios
}
func (b *brazoMentira) LanzarIngreso(ctx context.Context) error {
	return b.anotar("LanzarIngreso")
}
func (b *brazoMentira) LanzarInventarioFotos(ctx context.Context) error {
	return b.anotar("LanzarInventarioFotos")
}
func (b *brazoMentira) RecolectorCorriendo(ctx context.Context, ingresar bool) (bool, error) {
	err := b.anotar("RecolectorCorriendo")
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.recolector) == 0 {
		return false, err
	}
	corriendo := b.recolector[0]
	b.recolector = b.recolector[1:]
	return corriendo, err
}

// avisadorMentira guarda las alertas que el flujo difunde.
type avisadorMentira struct {
	mu      sync.Mutex
	alertas []monitor.Alerta
}

func (a *avisadorMentira) Avisar(alerta monitor.Alerta) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.alertas = append(a.alertas, alerta)
}

func (a *avisadorMentira) titulos() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var titulos []string
	for _, alerta := range a.alertas {
		titulos = append(titulos, alerta.Titulo)
	}
	return titulos
}

func (a *avisadorMentira) hay(titulo string) bool {
	for _, t := range a.titulos() {
		if strings.Contains(t, titulo) {
			return true
		}
	}
	return false
}

// coordinadorConMentira arma el coordinador mínimo de los
// flujos: brazo de mentira, memoria real en temporal,
// bitácora muda y difusor que guarda.
func coordinadorConMentira(t *testing.T, brazo *brazoMentira) (*Coordinador, *avisadorMentira) {
	t.Helper()
	mem, err := memory.Abrir(filepath.Join(t.TempDir(), "igor-test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = mem.Cerrar() })
	avisador := &avisadorMentira{}
	c := &Coordinador{
		brazo: brazo, memoria: mem,
		log: BitacoraEnMemoria(io.Discard), avisador: avisador,
		conversaciones: map[string]int64{},
	}
	return c, avisador
}

// La mentira cumple el contrato entero: si la interfaz
// crece, esto deja de compilar aquí.
var _ BrazoCasa = (*brazoMentira)(nil)

// Con la mano ya corriendo por otra vía, la orden no la
// pisa: se rechaza y no se lanza nada.
func TestEjecutarIngresoNoPisaManoCorriendo(t *testing.T) {
	brazo := &brazoMentira{recolector: []bool{true}}
	c, _ := coordinadorConMentira(t, brazo)
	err := c.EjecutarIngreso(context.Background())
	if !errors.Is(err, ErrCorridaEnCurso) {
		t.Fatalf("err = %v, quiero ErrCorridaEnCurso", err)
	}
	if brazo.llamo("LanzarIngreso") {
		t.Fatal("lanzó la mano pese a estar corriendo")
	}
	if c.corridaFotos {
		t.Fatal("la corrida quedó marcada tras el rechazo")
	}
}

// Si el lanzamiento falla, el error sube tal cual y la
// corrida se desmarca: la próxima orden puede entrar.
func TestEjecutarIngresoLanzamientoFallido(t *testing.T) {
	brazo := &brazoMentira{errPor: map[string]error{"LanzarIngreso": errors.New("ssh caído")}}
	c, _ := coordinadorConMentira(t, brazo)
	if err := c.EjecutarIngreso(context.Background()); err == nil || !strings.Contains(err.Error(), "ssh caído") {
		t.Fatalf("err = %v, quiero el del brazo", err)
	}
	if c.corridaFotos || c.cancelarCorrida != nil {
		t.Fatal("la corrida quedó marcada tras el fallo")
	}
}

// El ciclo completo con mentira: lanza, vigila las dos
// manos, procesa ingreso e inventarios y presenta la
// cuenta atada a ESTA corrida (ingreso nuevo contra la
// foto previa). La cuenta cuadra con los inventarios que
// la rodean.
func TestCicloIngresoCompletoConMentira(t *testing.T) {
	brazo := &brazoMentira{
		ingresos: []string{"ingreso-viejo.json"},
		ingresoPor: map[string]contrato.IngresoFotos{
			"ingreso-viejo.json": {Fecha: "2026-12-10T10:00:00Z", Intentadas: 1, Subidas: 1},
			"ingreso-nuevo.json": {Fecha: "2026-12-15T10:00:00Z", Intentadas: 3, Subidas: 2, YaEstaban: 1},
		},
		inventarios: []string{"inv-antes.json", "inv-despues.json"},
		inventarioPor: map[string]contrato.InventarioFotos{
			"inv-antes.json":   {Fecha: "2026-12-14T10:00:00Z", Registradas: 100, Unicas: 3},
			"inv-despues.json": {Fecha: "2026-12-15T11:00:00Z", Registradas: 102, Unicas: 0},
		},
		// EjecutarIngreso pregunta (no corre); el ciclo ve
		// la mano de ingreso (corre, para) y la del
		// inventario (corre, para).
		recolector: []bool{false, true, false, true, false},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	if err := c.EjecutarIngreso(context.Background()); err != nil {
		t.Fatal(err)
	}
	// La corrida trabaja en su goroutine: el ingreso nuevo
	// aparece en el disco mientras vigila, como en la casa.
	brazo.mu.Lock()
	brazo.ingresos = []string{"ingreso-viejo.json", "ingreso-nuevo.json"}
	brazo.mu.Unlock()

	limite := time.Now().Add(10 * time.Second)
	for time.Now().Before(limite) {
		if avisador.hay("la cuenta cuadra") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !avisador.hay("Ingreso de fotos lanzado") {
		t.Fatalf("no avisó el lanzamiento: %v", avisador.titulos())
	}
	if !avisador.hay("la cuenta cuadra") {
		t.Fatalf("la cuenta no cuadró o no llegó: %v", avisador.titulos())
	}
	if !brazo.llamo("LanzarInventarioFotos") {
		t.Fatal("no lanzó el inventario posterior")
	}
	// La corrida se desmarca al cerrar.
	corridaEnCurso := func() bool {
		c.mu.Lock()
		defer c.mu.Unlock()
		return c.corridaFotos
	}
	for time.Now().Before(limite) && corridaEnCurso() {
		time.Sleep(10 * time.Millisecond)
	}
	if corridaEnCurso() {
		t.Fatal("la corrida quedó marcada tras cerrar el ciclo")
	}
}

// Presentar la cuenta sin ingreso nuevo de esta corrida es
// NO VERIFICABLE, nunca un cuadra prestado (C-02); y sin
// ingresos en el disco se avisa el hueco, no se calla
// (medias, cero inventado, 2026-12-15).
func TestPresentarCicloNoVerificable(t *testing.T) {
	brazo := &brazoMentira{
		ingresos: []string{"ingreso-viejo.json"},
		ingresoPor: map[string]contrato.IngresoFotos{
			"ingreso-viejo.json": {Fecha: "2026-12-10T10:00:00Z", Subidas: 1},
		},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	c.presentarCiclo(context.Background(), "ingreso-viejo.json", true)
	if !avisador.hay("NO VERIFICABLE") {
		t.Fatalf("debía decir NO VERIFICABLE: %v", avisador.titulos())
	}

	brazoVacio := &brazoMentira{}
	c2, avisador2 := coordinadorConMentira(t, brazoVacio)
	c2.presentarCiclo(context.Background(), "", true)
	if !avisador2.hay("incompleto") {
		t.Fatalf("sin ingresos debía avisar el hueco: %v", avisador2.titulos())
	}
}

// ProcesarIngresos e Inventarios con mentira: cuenta lo
// nuevo, salta lo ilegible y no reprocesa lo ya procesado
// (C-01).
func TestProcesarIngresosEInventariosConMentira(t *testing.T) {
	brazo := &brazoMentira{
		ingresos: []string{"ing-1.json", "ing-roto.json"},
		ingresoPor: map[string]contrato.IngresoFotos{
			"ing-1.json": {Fecha: "2026-12-15T10:00:00Z", Subidas: 2, YaEstaban: 1},
		},
		inventarios: []string{"inv-1.json", "inv-roto.json"},
		inventarioPor: map[string]contrato.InventarioFotos{
			"inv-1.json": {Fecha: "2026-12-15T11:00:00Z", Registradas: 10, Huerfanas: 2, Unicas: 1},
		},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	ctx := context.Background()

	n, err := c.ProcesarIngresos(ctx)
	if err != nil || n != 1 {
		t.Fatalf("ProcesarIngresos = %d, %v; quiero 1", n, err)
	}
	if n, err = c.ProcesarIngresos(ctx); err != nil || n != 0 {
		t.Fatalf("segunda pasada = %d, %v; quiero 0 (C-01)", n, err)
	}
	n, err = c.ProcesarInventarios(ctx)
	if err != nil || n != 1 {
		t.Fatalf("ProcesarInventarios = %d, %v; quiero 1", n, err)
	}
	if n, err = c.ProcesarInventarios(ctx); err != nil || n != 0 {
		t.Fatalf("segunda pasada = %d, %v; quiero 0 (C-01)", n, err)
	}
	if !avisador.hay("Ingreso de fotos terminado") || !avisador.hay("Inventario de fotos listo") {
		t.Fatalf("avisos: %v", avisador.titulos())
	}
}

// Si listar falla, el procesador devuelve el error del
// brazo y no procesa nada a medias.
func TestProcesadoresErrorDelBrazo(t *testing.T) {
	brazo := &brazoMentira{errPor: map[string]error{
		"ListarIngresos": errors.New("sin ssh"), "ListarInventarios": errors.New("sin ssh"),
		"ListarInstantaneas": errors.New("sin ssh"), "ContarCorreo": errors.New("sin ssh"),
		"ContarActualizaciones": errors.New("sin ssh"),
	}}
	c, _ := coordinadorConMentira(t, brazo)
	ctx := context.Background()
	for nombre, fn := range map[string]func(context.Context) (int, error){
		"ingresos": c.ProcesarIngresos, "inventarios": c.ProcesarInventarios,
		"pendientes": c.ProcesarPendientes, "correo": c.ProcesarCorreo,
		"actualizaciones": c.ProcesarActualizaciones,
	} {
		if n, err := fn(ctx); err == nil || n != 0 {
			t.Fatalf("%s = %d, %v; quiero 0 y error", nombre, n, err)
		}
	}
}

// Correo contado por la mentira fija su parte en silencio
// (fallo de Esequiel, 2026-12-16: el conteo horario es para
// conocimiento de Igor, no anuncio cada hora); las
// actualizaciones sí avisan con los números de la mano.
func TestProcesarCorreoYActualizacionesConMentira(t *testing.T) {
	brazo := &brazoMentira{
		buzones: []remote.BuzonCorreo{
			{Usuario: "ezekiel", Total: 306, Hoy: 36, SinLeer: 136},
			{Usuario: "postmaster", Total: 8, Hoy: 4, SinLeer: 8},
		},
		paquetes: []string{"a", "b", "c"},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	ctx := context.Background()
	if n, err := c.ProcesarCorreo(ctx); err != nil || n != 1 {
		t.Fatalf("ProcesarCorreo = %d, %v", n, err)
	}
	if n, err := c.ProcesarActualizaciones(ctx); err != nil || n != 1 {
		t.Fatalf("ProcesarActualizaciones = %d, %v", n, err)
	}
	avisador.mu.Lock()
	defer avisador.mu.Unlock()
	var correo, actualizaciones string
	for _, a := range avisador.alertas {
		if a.Titulo == "Correo contado" {
			correo = a.Detalle
		}
		if a.Titulo == "Actualizaciones contadas" {
			actualizaciones = a.Detalle
		}
	}
	if correo != "" {
		t.Fatalf("el conteo de correo anunció %q; debe refrescar en silencio", correo)
	}
	if actualizaciones != "3 paquetes pendientes en la Legion" {
		t.Fatalf("detalle actualizaciones = %q", actualizaciones)
	}
}

// El túnel y la salud leen el veredicto del brazo de
// mentira tal cual; sin veredicto, el hueco se dice.
func TestTunelYSaludConMentira(t *testing.T) {
	brazo := &brazoMentira{servicios: []contrato.Servicio{
		{Nombre: "qbittorrent", Estado: "activo", Detalle: "salida 203.0.113.7"},
		{Nombre: "jellyfin", Estado: "activo"},
	}}
	c, _ := coordinadorConMentira(t, brazo)
	ctx := context.Background()
	if r := c.respuestaDeTunel(ctx); !strings.Contains(r, "203.0.113.7") {
		t.Fatalf("túnel = %q", r)
	}
	igor := &Igor{Memoria: c.memoria, Brazo: brazo}
	salud := igor.Salud(ctx)
	if !salud.MemoriaOK {
		t.Fatal("salud: la memoria viva debe decir MemoriaOK")
	}
	if len(salud.Servicios) != 2 || salud.Servicios[0].Nombre != "qbittorrent" {
		t.Fatalf("salud servicios = %+v", salud.Servicios)
	}

	sinVeredicto := &brazoMentira{}
	c2, _ := coordinadorConMentira(t, sinVeredicto)
	if r := c2.respuestaDeTunel(ctx); !strings.Contains(r, "no devolvió el veredicto") {
		t.Fatalf("túnel sin veredicto = %q", r)
	}
}
