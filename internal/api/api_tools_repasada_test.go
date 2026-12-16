package api

// Medias de la repasada (frente API, 2026-12-15): llaves con
// nombre sin llaves de configuración, /estado topado sin
// declarar, ingreso que ignoraba el bool de Consumir,
// exportar RAA sin exigir a Esequiel, servidor sin plazos y
// WS que duplicaba al suscribir antes de reponer.

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"igor/internal/communication"
	"igor/internal/core"
	"igor/internal/jobs"
	"igor/internal/memory"
	"igor/internal/security"
	"igor/internal/tools"
)

func almacenDePrueba(t *testing.T) *memory.Almacen {
	t.Helper()
	almacen, err := memory.Abrir(filepath.Join(t.TempDir(), "mem.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { almacen.Cerrar() })
	return almacen
}

func peticionConIdentidad(metodo, ruta, quien string) *http.Request {
	pet := httptest.NewRequest(metodo, ruta, nil)
	return pet.WithContext(context.WithValue(pet.Context(), claveContexto{}, identidad{Quien: quien}))
}

// Media 1: sin llaves en config, una llave con nombre viva
// autentica (antes: 503 y la llave quedaba muerta). Una
// desconocida con llaves vivas es 401, y sin ninguna llave
// viva en ninguna parte la API declara 503.
func TestLlaveConNombreSinLlavesDeConfig(t *testing.T) {
	almacen := almacenDePrueba(t)
	if err := almacen.CrearLlave(context.Background(), "telefono", core.QuienEsequiel, memory.HuellaLlave("llave-telefono")); err != nil {
		t.Fatal(err)
	}
	s := &Servidor{igor: &core.Igor{Cfg: &core.Config{}, Memoria: almacen}}
	quienVisto := ""
	puerta := s.autenticar(func(w http.ResponseWriter, r *http.Request) {
		quienVisto = identidadDe(r)
		w.WriteHeader(http.StatusOK)
	})

	pet := httptest.NewRequest(http.MethodGet, "/estado", nil)
	pet.Header.Set("X-Igor-Key", "llave-telefono")
	res := httptest.NewRecorder()
	puerta(res, pet)
	if res.Code != http.StatusOK || quienVisto != core.QuienEsequiel {
		t.Fatalf("la llave con nombre debía entrar sin llaves de config: %d, quien=%q (%s)", res.Code, quienVisto, res.Body.String())
	}

	pet = httptest.NewRequest(http.MethodGet, "/estado", nil)
	pet.Header.Set("X-Igor-Key", "desconocida")
	res = httptest.NewRecorder()
	puerta(res, pet)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("desconocida habiendo llave viva: %d, quiero 401 (%s)", res.Code, res.Body.String())
	}

	// Sin ninguna llave viva: 503 declarado, no 401 ni puerta abierta.
	vacio := &Servidor{igor: &core.Igor{Cfg: &core.Config{}, Memoria: almacenDePrueba(t)}}
	puertaVacia := vacio.autenticar(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	pet = httptest.NewRequest(http.MethodGet, "/estado", nil)
	pet.Header.Set("X-Igor-Key", "lo-que-sea")
	res = httptest.NewRecorder()
	puertaVacia(res, pet)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("sin llaves en ninguna parte: %d, quiero 503 declarado (%s)", res.Code, res.Body.String())
	}
}

// Media 2: /estado cuenta trabajos con tope 50; la respuesta
// declara el tope y qué estados quedaron truncados. Con 51
// pendientes el conteo sigue en 50 pero truncado=true; con
// exactamente 50 no hay truncamiento que declarar.
func TestEstadoDeclaraTruncado(t *testing.T) {
	for _, caso := range []struct {
		n        int
		truncado bool
	}{
		{51, true},
		{50, false},
	} {
		almacen := almacenDePrueba(t)
		for i := 0; i < caso.n; i++ {
			if _, err := almacen.CrearTarea(context.Background(), fmt.Sprintf("tarea %d", i), ""); err != nil {
				t.Fatal(err)
			}
		}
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
			t.Fatalf("n=%d: /estado dio %d (%s)", caso.n, res.Code, res.Body.String())
		}
		var cuerpo struct {
			Trabajos         map[string]int  `json:"trabajos"`
			TrabajosTope     int             `json:"trabajos_tope"`
			TrabajosTruncado map[string]bool `json:"trabajos_truncado"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &cuerpo); err != nil {
			t.Fatal(err)
		}
		if cuerpo.Trabajos[memory.TareaPendiente] != 50 {
			t.Fatalf("n=%d: conteo pendiente = %d, quiero el tope 50", caso.n, cuerpo.Trabajos[memory.TareaPendiente])
		}
		if cuerpo.TrabajosTope != 50 {
			t.Fatalf("n=%d: trabajos_tope = %d, quiero 50 declarado", caso.n, cuerpo.TrabajosTope)
		}
		if cuerpo.TrabajosTruncado[memory.TareaPendiente] != caso.truncado {
			t.Fatalf("n=%d: truncado pendiente = %v, quiero %v", caso.n, cuerpo.TrabajosTruncado[memory.TareaPendiente], caso.truncado)
		}
	}
}

// brazoIngresoMentira cumple BrazoCasa por incrustación y
// solo responde las manos del ingreso; alLanzar corre dentro
// del lanzamiento, como correría un consumidor concurrente.
type brazoIngresoMentira struct {
	core.BrazoCasa
	mu           sync.Mutex
	lanzamientos int
	alLanzar     func()
	errLanzar    error
}

func (b *brazoIngresoMentira) ListarIngresos(context.Context) ([]string, error) {
	return nil, nil
}

func (b *brazoIngresoMentira) RecolectorCorriendo(context.Context, bool) (bool, error) {
	return false, nil
}

func (b *brazoIngresoMentira) LanzarIngreso(context.Context) error {
	b.mu.Lock()
	b.lanzamientos++
	b.mu.Unlock()
	if b.alLanzar != nil {
		b.alLanzar()
	}
	return b.errLanzar
}

func servidorIngreso(t *testing.T, brazo *brazoIngresoMentira, aprobaciones *security.Aprobaciones) *Servidor {
	t.Helper()
	coord := core.NuevoCoordinador(
		&core.Config{BaseDir: t.TempDir()},
		core.BitacoraEnMemoria(io.Discard),
		nil, nil, nil, nil, brazo, nil)
	t.Cleanup(func() { coord.CancelarIngreso() })
	return &Servidor{igor: &core.Igor{Coordinador: coord, Aprobaciones: aprobaciones}}
}

// Media 3: la aprobación se consume ANTES de ejecutar y su
// bool manda. Durante el lanzamiento ya no queda aprobación
// libre que otro consumidor pueda gastar (antes: seguía
// vigente durante la ejecución y el bool se ignoraba).
func TestIngresoConsumeAntesDeEjecutar(t *testing.T) {
	aprobaciones := security.NuevasAprobaciones()
	aprobaciones.Conceder(accionIngresos, claveEjecutarIngreso, "ingreso de prueba")
	consumidaDurante := true
	brazo := &brazoIngresoMentira{alLanzar: func() {
		consumidaDurante = aprobaciones.Consumir(accionIngresos, claveEjecutarIngreso, core.QuienEsequiel)
	}}
	s := servidorIngreso(t, brazo, aprobaciones)
	res := httptest.NewRecorder()
	s.manejarEjecutarIngreso(res, peticionConIdentidad(http.MethodPost, "/ingresos/ejecutar", core.QuienEsequiel))
	if res.Code != http.StatusAccepted {
		t.Fatalf("ingreso aprobado: %d (%s)", res.Code, res.Body.String())
	}
	if brazo.lanzamientos != 1 {
		t.Fatalf("lanzamientos = %d, quiero 1", brazo.lanzamientos)
	}
	if consumidaDurante {
		t.Fatal("durante la ejecución la aprobación seguía libre: doble gasto posible")
	}
	if aprobaciones.Vigente(accionIngresos, claveEjecutarIngreso, core.QuienEsequiel) {
		t.Fatal("la aprobación debía quedar consumida tras lanzar")
	}
}

// Media 3 (guarda R-2): sin aprobación no se ejecuta nada, y
// si el lanzamiento falla la aprobación no se quema.
func TestIngresoSinAprobacionNoEjecutaYFalloNoQuema(t *testing.T) {
	aprobaciones := security.NuevasAprobaciones()
	brazo := &brazoIngresoMentira{}
	s := servidorIngreso(t, brazo, aprobaciones)
	res := httptest.NewRecorder()
	s.manejarEjecutarIngreso(res, peticionConIdentidad(http.MethodPost, "/ingresos/ejecutar", core.QuienEsequiel))
	if res.Code != http.StatusForbidden || brazo.lanzamientos != 0 {
		t.Fatalf("sin aprobación: %d, lanzamientos=%d; quiero 403 y 0", res.Code, brazo.lanzamientos)
	}

	aprobaciones.Conceder(accionIngresos, claveEjecutarIngreso, "ingreso de prueba")
	brazo.errLanzar = errors.New("ssh caído")
	res = httptest.NewRecorder()
	s.manejarEjecutarIngreso(res, peticionConIdentidad(http.MethodPost, "/ingresos/ejecutar", core.QuienEsequiel))
	if res.Code != http.StatusBadGateway {
		t.Fatalf("lanzamiento fallido: %d (%s)", res.Code, res.Body.String())
	}
	if !aprobaciones.Vigente(accionIngresos, claveEjecutarIngreso, core.QuienEsequiel) {
		t.Fatal("un lanzamiento que no arrancó quemó la aprobación (R-2)")
	}
}

// Media 4: exportar RAA exige a Esequiel; la delegación de
// Muse (y el sistema) reciben 403 antes de tocar el libro.
func TestExportarRAAExigeEsequiel(t *testing.T) {
	t.Setenv("IGOR_LIBRO_RAA", filepath.Join(t.TempDir(), "libro.db"))
	t.Setenv("IGOR_RAA_EXPORT_DIR", filepath.Join(t.TempDir(), "export"))
	s := &Servidor{igor: &core.Igor{}}
	for _, quien := range []string{core.QuienMuse, core.QuienSistema} {
		res := httptest.NewRecorder()
		s.manejarExportarRAA(res, peticionConIdentidad(http.MethodPost, "/dataset/raa/exportar", quien))
		if res.Code != http.StatusForbidden {
			t.Fatalf("exportar RAA como %s: %d, quiero 403 (%s)", quien, res.Code, res.Body.String())
		}
	}
	res := httptest.NewRecorder()
	s.manejarExportarRAA(res, peticionConIdentidad(http.MethodPost, "/dataset/raa/exportar", core.QuienEsequiel))
	if res.Code == http.StatusForbidden {
		t.Fatalf("Esequiel no debe recibir 403 exportando RAA: %s", res.Body.String())
	}
}

// Media 5: el servidor lleva plazos de cabecera, lectura e
// inactividad. WriteTimeout queda a cero a propósito: las
// peticiones que piensan y los procesados tardan lo que
// tardan, y el WS pone su propio plazo por trama.
func TestServidorConPlazos(t *testing.T) {
	s := NuevoServidor(&core.Igor{Cfg: &core.Config{}}, nil, nil)
	if s.http.ReadHeaderTimeout <= 0 {
		t.Fatal("ReadHeaderTimeout sin fijar")
	}
	if s.http.ReadTimeout <= 0 {
		t.Fatal("ReadTimeout sin fijar")
	}
	if s.http.IdleTimeout <= 0 {
		t.Fatal("IdleTimeout sin fijar")
	}
	if s.http.WriteTimeout != 0 {
		t.Fatalf("WriteTimeout = %v; debe quedar a cero para no matar respuestas largas ni el WS", s.http.WriteTimeout)
	}
}

// leerTramaServidor lee una trama de texto del servidor
// (sin máscara) y devuelve su cuerpo.
func leerTramaServidor(t *testing.T, lector *bufio.Reader) []byte {
	t.Helper()
	cab, err := lector.ReadByte()
	if err != nil {
		t.Fatal(err)
	}
	if cab&0x0f != 0x1 {
		t.Fatalf("trama no de texto: op %d", cab&0x0f)
	}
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
		t.Fatal("trama demasiado larga para la prueba")
	}
	datos := make([]byte, longitud)
	if _, err := io.ReadFull(lector, datos); err != nil {
		t.Fatal(err)
	}
	return datos
}

// Media 6 (guarda de integración): lo pendiente se repone
// una vez y lo que llega en vivo después también, sin
// duplicados en la costura.
func TestEventosReposicionSinDuplicar(t *testing.T) {
	ob, err := communication.AbrirOutbox(filepath.Join(t.TempDir(), "outbox.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer ob.Cerrar()
	difusor := communication.NuevoDifusor()
	difusor.FijarOutbox(ob)
	difusor.Publicar(communication.Evento{Tipo: "alerta", Titulo: "viejo"})

	s := &Servidor{difusor: difusor}
	servidor, cliente := net.Pipe()
	defer cliente.Close()
	pet := peticionConIdentidad(http.MethodGet, "/eventos?desde=0", core.QuienEsequiel)
	hecho := make(chan struct{})
	go func() {
		defer close(hecho)
		s.servirEventos(pet, servidor, bufio.NewReader(servidor))
	}()

	lector := bufio.NewReader(cliente)
	_ = cliente.SetReadDeadline(time.Now().Add(3 * time.Second))
	var ev communication.Evento
	if err := json.Unmarshal(leerTramaServidor(t, lector), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.ID != 1 || ev.Titulo != "viejo" {
		t.Fatalf("reposición = %+v, quiero el evento 1", ev)
	}
	difusor.Publicar(communication.Evento{Tipo: "alerta", Titulo: "nuevo"})
	if err := json.Unmarshal(leerTramaServidor(t, lector), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.ID != 2 || ev.Titulo != "nuevo" {
		t.Fatalf("en vivo = %+v, quiero el evento 2 sin duplicar el 1", ev)
	}
	// Nada más en la costura: un duplicado llegaría enseguida.
	_ = cliente.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	if _, err := lector.ReadByte(); err == nil {
		t.Fatal("llegó una trama de más: duplicado en la reposición")
	}
	cliente.Close()
	select {
	case <-hecho:
	case <-time.After(2 * time.Second):
		t.Fatal("servirEventos no cerró con el cliente")
	}
}

// Media 6: el bombeo en vivo descarta lo que la reposición
// ya entregó (ID <= hastaRepuesto): un evento publicado
// entre la suscripción y la consulta de pendientes viaja
// por los dos cauces y debe salir una sola vez. Lo no
// persistido (ID 0) nunca estuvo en la reposición y pasa.
func TestBombeoEnVivoDescartaRepuestos(t *testing.T) {
	canal := make(chan communication.Evento, 4)
	salida := make(chan tramaWS, 4)
	done := make(chan struct{})
	salidaMuerta := make(chan struct{})
	go bombearEnVivo(canal, salida, done, salidaMuerta, 1)
	canal <- communication.Evento{ID: 1, Tipo: "alerta", Titulo: "ya repuesto"}
	canal <- communication.Evento{ID: 0, Tipo: "alerta", Titulo: "sin persistir"}
	canal <- communication.Evento{ID: 2, Tipo: "alerta", Titulo: "nuevo"}
	close(canal)

	var titulos []string
	limite := time.After(2 * time.Second)
	for len(titulos) < 2 {
		select {
		case trama := <-salida:
			var ev communication.Evento
			if err := json.Unmarshal(trama.datos, &ev); err != nil {
				t.Fatal(err)
			}
			titulos = append(titulos, ev.Titulo)
		case <-limite:
			t.Fatalf("salieron %v, quiero [sin persistir nuevo]", titulos)
		}
	}
	if titulos[0] != "sin persistir" || titulos[1] != "nuevo" {
		t.Fatalf("salieron %v, quiero [sin persistir nuevo] sin el repuesto", titulos)
	}
	select {
	case trama := <-salida:
		t.Fatalf("trama de más: %s", trama.datos)
	case <-time.After(200 * time.Millisecond):
	}
}
