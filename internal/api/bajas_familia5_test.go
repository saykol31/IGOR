package api

// Familia 5, zona A (2026-12-15): validación y silencios de la
// API. Cada prueba nace roja contra el código del plano: lo
// inventado no entra como bueno, lo ilegible no cae al defecto
// en silencio y todo error se declara donde el cliente mira.

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/communication"
	"igor/internal/core"
	"igor/internal/jobs"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools"
)

// /estado: si el conteo falla, el estado no desaparece en
// silencio — se declara el error por estado — y sin
// herramientas la lista es [], nunca null.
func TestF5EstadoDeclaraErrorDeConteo(t *testing.T) {
	almacen, err := memory.Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	almacen.Cerrar() // el conteo fallará de verdad
	s := &Servidor{
		igor: &core.Igor{
			Memoria:      almacen,
			Cola:         jobs.NuevaCola(almacen),
			Registro:     tools.NuevoRegistro(),
			Aprobaciones: security.NuevasAprobaciones(),
		},
		difusor: communication.NuevoDifusor(),
	}
	res := httptest.NewRecorder()
	s.manejarEstado(res, httptest.NewRequest(http.MethodGet, "/estado", nil))
	if res.Code != http.StatusOK {
		t.Fatalf("/estado dio %d (%s)", res.Code, res.Body.String())
	}
	if !strings.Contains(res.Body.String(), `"herramientas":[]`) {
		t.Fatalf("sin herramientas debe salir [], no null: %s", res.Body.String())
	}
	var cuerpo struct {
		TrabajosErrores map[string]string `json:"trabajos_errores"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &cuerpo); err != nil {
		t.Fatal(err)
	}
	if len(cuerpo.TrabajosErrores) == 0 {
		t.Fatalf("el conteo falló y /estado lo escondió: %s", res.Body.String())
	}
}

// Un estado inventado no es una lista vacía con 200: es 400.
// Y el estado bueno sin tareas es [], no null.
func TestF5TrabajosEstadoInventado(t *testing.T) {
	almacen := almacenDePrueba(t)
	s := &Servidor{igor: &core.Igor{Memoria: almacen, Cola: jobs.NuevaCola(almacen)}}

	res := httptest.NewRecorder()
	s.manejarTrabajos(res, httptest.NewRequest(http.MethodGet, "/trabajos?estado=inventado", nil))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("estado inventado: %d, quiero 400 (%s)", res.Code, res.Body.String())
	}
	res = httptest.NewRecorder()
	s.manejarTrabajos(res, httptest.NewRequest(http.MethodGet, "/trabajos?estado=pendiente", nil))
	if res.Code != http.StatusOK || strings.TrimSpace(res.Body.String()) != "[]" {
		t.Fatalf("pendiente sin tareas: %d %s, quiero 200 []", res.Code, res.Body.String())
	}
}

// limite=abc no cae al defecto en silencio, ni en buscar ni
// en listar correo; un limite negativo tampoco.
func TestF5LimiteIlegible(t *testing.T) {
	almacen := almacenDePrueba(t)
	s := &Servidor{igor: &core.Igor{Memoria: almacen, Coordinador: &core.Coordinador{}}}
	for _, ruta := range []string{"/memoria/buscar?q=x&limite=abc", "/memoria/buscar?q=x&limite=-2", "/memoria/buscar?q=x&limite=0"} {
		res := httptest.NewRecorder()
		s.manejarBuscar(res, httptest.NewRequest(http.MethodGet, ruta, nil))
		if res.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d, quiero 400 (%s)", ruta, res.Code, res.Body.String())
		}
	}
	res := httptest.NewRecorder()
	s.manejarListarCorreo(res, peticionConIdentidad(http.MethodGet, "/correo/listar?buzon=ezekiel&limite=abc", core.QuienEsequiel))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("listar correo limite=abc: %d, quiero 400 (%s)", res.Code, res.Body.String())
	}
}

// uid=0 o negativo es petición mala (400), no un 502 del brazo.
func TestF5LeerCorreoUIDInvalido(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Coordinador: &core.Coordinador{}}}
	for _, uid := range []string{"0", "-3"} {
		res := httptest.NewRecorder()
		s.manejarLeerCorreo(res, peticionConIdentidad(http.MethodGet, "/correo/leer?buzon=ezekiel&uid="+uid, core.QuienEsequiel))
		if res.Code != http.StatusBadRequest {
			t.Fatalf("uid=%s: %d, quiero 400 (%s)", uid, res.Code, res.Body.String())
		}
	}
}

// Resolver con {} no es un «no» de Esequiel: sin confirmado
// expreso es 400; con confirmado:false expreso sí se resuelve
// (aquí: 404, la tarea no existe).
func TestF5ResolverExigeConfirmadoExpreso(t *testing.T) {
	almacen := almacenDePrueba(t)
	s := &Servidor{igor: &core.Igor{Memoria: almacen, Cola: jobs.NuevaCola(almacen)}}
	pet := func(cuerpo string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/trabajos/7/resolver", strings.NewReader(cuerpo))
		r.SetPathValue("id", "7")
		return r.WithContext(context.WithValue(r.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
	}
	res := httptest.NewRecorder()
	s.manejarResolverTrabajo(res, pet(`{}`))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("resolver con {}: %d, quiero 400 (%s)", res.Code, res.Body.String())
	}
	res = httptest.NewRecorder()
	s.manejarResolverTrabajo(res, pet(`{"confirmado":false}`))
	if res.Code != http.StatusNotFound {
		t.Fatalf("confirmado:false expreso debía llegar a la cola (404): %d (%s)", res.Code, res.Body.String())
	}
}

// Marcar dataset sin dataset conectado es error interno
// (500 declarado), no un 404 como si faltara la conversación.
func TestF5MarcarDatasetSinDataset(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Coordinador: &core.Coordinador{}}}
	res := httptest.NewRecorder()
	s.manejarMarcarDataset(res, peticionConIdentidad(http.MethodPost, "/dataset/marcar", core.QuienEsequiel))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("marcar sin dataset: %d, quiero 500 (%s)", res.Code, res.Body.String())
	}
}

// El esquema Bearer no distingue mayúsculas (RFC 7235), y una
// X-Igor-Key errónea no tapa un Bearer bueno: se prueban las
// credenciales presentadas. Dos buenas de identidades
// distintas a la vez son ambiguas y no autentican.
func TestF5BearerYCredencialesPresentadas(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Cfg: &core.Config{
		APIKeyEsequiel: "llave-dueno", APIKeyClaude: "llave-claude",
	}}}
	quienVisto := ""
	puerta := s.autenticar(func(w http.ResponseWriter, r *http.Request) {
		quienVisto = identidadDe(r)
		w.WriteHeader(http.StatusOK)
	})
	casos := []struct {
		nombre string
		cab    map[string]string
		quiere int
		quien  string
	}{
		{"bearer minúscula", map[string]string{"Authorization": "bearer llave-dueno"}, 200, core.QuienEsequiel},
		{"BEARER mayúscula", map[string]string{"Authorization": "BEARER llave-claude"}, 200, core.QuienMuse},
		{"X errónea no tapa Bearer bueno", map[string]string{"X-Igor-Key": "mala", "Authorization": "Bearer llave-dueno"}, 200, core.QuienEsequiel},
		{"Bearer malo no tapa X buena", map[string]string{"X-Igor-Key": "llave-dueno", "Authorization": "Bearer mala"}, 200, core.QuienEsequiel},
		{"dos buenas distintas: ambiguo", map[string]string{"X-Igor-Key": "llave-dueno", "Authorization": "Bearer llave-claude"}, 401, ""},
		{"todo malo", map[string]string{"X-Igor-Key": "mala", "Authorization": "bearer mala"}, 401, ""},
	}
	for _, c := range casos {
		quienVisto = ""
		pet := httptest.NewRequest(http.MethodGet, "/estado", nil)
		for k, v := range c.cab {
			pet.Header.Set(k, v)
		}
		res := httptest.NewRecorder()
		puerta(res, pet)
		if res.Code != c.quiere || quienVisto != c.quien {
			t.Errorf("%s: %d quien=%q, quiero %d quien=%q (%s)", c.nombre, res.Code, quienVisto, c.quiere, c.quien, res.Body.String())
		}
	}
}

// Un nombre de solo espacios no es un nombre, ni al crear ni
// al revocar.
func TestF5LlaveNombreSoloEspacios(t *testing.T) {
	almacen := almacenDePrueba(t)
	s := &Servidor{igor: &core.Igor{Memoria: almacen, Log: core.BitacoraEnMemoria(io.Discard)}}
	pet := func(ruta, cuerpo string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, ruta, strings.NewReader(cuerpo))
		return r.WithContext(context.WithValue(r.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
	}
	res := httptest.NewRecorder()
	s.manejarCrearLlave(res, pet("/llaves", `{"nombre":"   ","quien":"esequiel"}`))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("crear con nombre de espacios: %d, quiero 400 (%s)", res.Code, res.Body.String())
	}
	res = httptest.NewRecorder()
	s.manejarRevocarLlave(res, pet("/llaves/revocar", `{"nombre":"  "}`))
	if res.Code != http.StatusBadRequest {
		t.Fatalf("revocar con nombre de espacios: %d, quiero 400 (%s)", res.Code, res.Body.String())
	}
}

// Sin Memoria conectada, administrar llaves declara 500; no
// revienta con un nil.
func TestF5LlavesSinMemoria(t *testing.T) {
	s := &Servidor{igor: &core.Igor{Log: core.BitacoraEnMemoria(io.Discard)}}
	pet := func(metodo, ruta, cuerpo string) *http.Request {
		var r *http.Request
		if cuerpo == "" {
			r = httptest.NewRequest(metodo, ruta, nil)
		} else {
			r = httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
		}
		return r.WithContext(context.WithValue(r.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
	}
	for _, c := range []struct {
		nombre  string
		manejar func(http.ResponseWriter, *http.Request)
		pet     *http.Request
	}{
		{"crear", s.manejarCrearLlave, pet(http.MethodPost, "/llaves", `{"nombre":"telefono","quien":"esequiel"}`)},
		{"listar", s.manejarListarLlaves, pet(http.MethodGet, "/llaves", "")},
		{"revocar", s.manejarRevocarLlave, pet(http.MethodPost, "/llaves/revocar", `{"nombre":"telefono"}`)},
	} {
		res := httptest.NewRecorder()
		c.manejar(res, c.pet)
		if res.Code != http.StatusInternalServerError {
			t.Errorf("%s sin Memoria: %d, quiero 500 (%s)", c.nombre, res.Code, res.Body.String())
		}
	}
}

// Duplicar el nombre es conflicto (409); un fallo interno de
// la base al crear no se disfraza de conflicto: es 500.
func TestF5CrearLlaveDuplicadaVsErrorInterno(t *testing.T) {
	almacen, err := memory.Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	s := &Servidor{igor: &core.Igor{Memoria: almacen, Log: core.BitacoraEnMemoria(io.Discard)}}
	pet := func(nombre string) *http.Request {
		r := httptest.NewRequest(http.MethodPost, "/llaves",
			strings.NewReader(`{"nombre":"`+nombre+`","quien":"esequiel"}`))
		return r.WithContext(context.WithValue(r.Context(), claveContexto{}, identidad{Quien: core.QuienEsequiel}))
	}
	res := httptest.NewRecorder()
	s.manejarCrearLlave(res, pet("telefono"))
	if res.Code != http.StatusCreated {
		t.Fatalf("crear: %d (%s)", res.Code, res.Body.String())
	}
	res = httptest.NewRecorder()
	s.manejarCrearLlave(res, pet("telefono"))
	if res.Code != http.StatusConflict {
		t.Fatalf("duplicada: %d, quiero 409 (%s)", res.Code, res.Body.String())
	}
	almacen.Cerrar()
	res = httptest.NewRecorder()
	s.manejarCrearLlave(res, pet("otro"))
	if res.Code != http.StatusInternalServerError {
		t.Fatalf("base caída al crear: %d, quiero 500, no 409 (%s)", res.Code, res.Body.String())
	}
}

// --- WebSocket ---

// leerTramaCrudaServidor lee una trama del servidor con su
// código de operación y su cuerpo.
func leerTramaCrudaServidor(t *testing.T, lector *bufio.Reader) (byte, []byte) {
	t.Helper()
	cab, err := lector.ReadByte()
	if err != nil {
		t.Fatalf("leyendo trama del servidor: %v", err)
	}
	op := cab & 0x0f
	b2, err := lector.ReadByte()
	if err != nil {
		t.Fatal(err)
	}
	longitud := int64(b2 & 0x7f)
	switch longitud {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(lector, ext[:]); err != nil {
			t.Fatal(err)
		}
		longitud = int64(ext[0])<<8 | int64(ext[1])
	case 127:
		t.Fatal("trama del servidor demasiado larga para la prueba")
	}
	datos := make([]byte, longitud)
	if _, err := io.ReadFull(lector, datos); err != nil {
		t.Fatal(err)
	}
	return op, datos
}

// conectarEventosF5 levanta servirEventos sobre un tubo y
// devuelve el extremo cliente con su lector.
func conectarEventosF5(t *testing.T, s *Servidor, ruta string) (net.Conn, *bufio.Reader, chan struct{}) {
	t.Helper()
	servidor, cliente := net.Pipe()
	pet := peticionConIdentidad(http.MethodGet, ruta, core.QuienEsequiel)
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.servirEventos(pet, servidor, bufio.NewReader(servidor))
	}()
	_ = cliente.SetDeadline(time.Now().Add(3 * time.Second))
	t.Cleanup(func() { cliente.Close() })
	return cliente, bufio.NewReader(cliente), hecho
}

// Violaciones del cliente cierran con su código RFC, no en
// silencio: binario 1003 (no se lee como texto), UTF-8
// inválido en texto 1007, trama enorme 1009, continuación
// sin mensaje 1002.
func TestF5WSCierresConCodigo(t *testing.T) {
	grande := []byte{0x81, 0xFF}                       // texto, máscara + longitud de 64 bits
	grande = append(grande, 0, 0, 0, 0, 0, 0x20, 0, 0) // 2 MiB declarados
	grande = append(grande, 0x11, 0x22, 0x33, 0x44)    // máscara, sin cuerpo
	casos := []struct {
		nombre string
		trama  []byte
		codigo int
	}{
		{"binario no es texto", tramaCliente(true, 0x2, []byte(`{"texto":"hola"}`)), 1003},
		{"utf8 inválido", tramaCliente(true, 0x1, []byte{0xFF, 0xFE, 'h'}), 1007},
		{"trama enorme", grande, 1009},
		{"continuación sin mensaje", tramaCliente(true, 0x0, []byte("huerfana")), 1002},
		{"datos dentro de fragmentado", append(tramaCliente(false, 0x1, []byte("ho")), tramaCliente(true, 0x1, []byte("la"))...), 1002},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			s := &Servidor{difusor: communication.NuevoDifusor()}
			cliente, lector, _ := conectarEventosF5(t, s, "/eventos")
			go func() { _, _ = cliente.Write(c.trama) }()
			op, datos := leerTramaCrudaServidor(t, lector)
			if op != 0x8 {
				t.Fatalf("op = %d (%s), quiero cierre 0x8 con código %d", op, datos, c.codigo)
			}
			if len(datos) < 2 || int(datos[0])<<8|int(datos[1]) != c.codigo {
				t.Fatalf("cierre = %v, quiero código %d", datos, c.codigo)
			}
		})
	}
}

// Un mensaje con texto Y confirmar_hasta hace las dos cosas:
// confirma y atiende el texto (antes el texto se descartaba).
func TestF5WSTextoConConfirmarSeAtiende(t *testing.T) {
	ob, err := communication.AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	difusor := communication.NuevoDifusor()
	difusor.FijarOutbox(ob)
	difusor.Publicar(communication.Evento{Tipo: "alerta", Titulo: "viejo"})

	coord := core.NuevoCoordinador(&core.Config{BaseDir: t.TempDir()},
		core.BitacoraEnMemoria(io.Discard), almacenDePrueba(t), nil, nil, nil, nil, nil)
	s := &Servidor{difusor: difusor, enrutador: communication.NuevoEnrutador(coord, difusor)}
	cliente, lector, _ := conectarEventosF5(t, s, "/eventos?desde=0")
	// Primero la reposición del evento 1.
	op, datos := leerTramaCrudaServidor(t, lector)
	if op != 0x1 || !strings.Contains(string(datos), `"viejo"`) {
		t.Fatalf("reposición: op=%d %s", op, datos)
	}
	go func() {
		_, _ = cliente.Write(tramaCliente(true, 0x1, []byte(`{"id":"p1","texto":"hola","confirmar_hasta":1}`)))
	}()
	// Puede venir un acuse antes; la respuesta lleva id p1.
	for i := 0; i < 5; i++ {
		op, datos = leerTramaCrudaServidor(t, lector)
		if op == 0x1 && strings.Contains(string(datos), `"id":"p1"`) {
			return // el texto se atendió
		}
	}
	t.Fatalf("el texto con confirmar_hasta se descartó; última trama: op=%d %s", op, datos)
}

// Los silencios del WS se declaran como evento de error:
// confirmar fuera de la outbox, desde ilegible, reposición
// que falla y mensaje JSON ilegible.
func TestF5WSErroresSeDeclaran(t *testing.T) {
	esperaError := func(t *testing.T, lector *bufio.Reader) {
		t.Helper()
		op, datos := leerTramaCrudaServidor(t, lector)
		if op != 0x1 || !strings.Contains(string(datos), `"tipo":"error"`) {
			t.Fatalf("esperaba evento de error declarado: op=%d %s", op, datos)
		}
	}

	t.Run("confirmar fuera de la outbox", func(t *testing.T) {
		ob, err := communication.AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
		if err != nil {
			t.Fatal(err)
		}
		defer ob.Cerrar()
		difusor := communication.NuevoDifusor()
		difusor.FijarOutbox(ob)
		s := &Servidor{difusor: difusor}
		cliente, lector, _ := conectarEventosF5(t, s, "/eventos")
		go func() {
			_, _ = cliente.Write(tramaCliente(true, 0x1, []byte(`{"confirmar_hasta":999}`)))
		}()
		esperaError(t, lector)
	})

	t.Run("desde ilegible", func(t *testing.T) {
		s := &Servidor{difusor: communication.NuevoDifusor()}
		_, lector, _ := conectarEventosF5(t, s, "/eventos?desde=abc")
		esperaError(t, lector)
	})

	t.Run("reposición que falla", func(t *testing.T) {
		ob, err := communication.AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
		if err != nil {
			t.Fatal(err)
		}
		ob.Cerrar()
		difusor := communication.NuevoDifusor()
		difusor.FijarOutbox(ob)
		s := &Servidor{difusor: difusor}
		_, lector, _ := conectarEventosF5(t, s, "/eventos?desde=0")
		esperaError(t, lector)
	})

	t.Run("json ilegible", func(t *testing.T) {
		s := &Servidor{difusor: communication.NuevoDifusor()}
		cliente, lector, _ := conectarEventosF5(t, s, "/eventos")
		go func() {
			_, _ = cliente.Write(tramaCliente(true, 0x1, []byte(`{roto`)))
		}()
		esperaError(t, lector)
	})
}
