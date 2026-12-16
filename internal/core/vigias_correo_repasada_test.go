package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"igor/internal/contrato"
	"igor/internal/tools/remote"
)

// Medias de la repasada (2026-12-15), familia vigías/correo:
// cada test amarra un hueco que la primera pasada no vio.

// El parte diario lista 1000 y presentaba los conteos de esa
// muestra como totales de la bandeja. Con más de 1000, el
// truncado se declara y el sin-leer sale de la cuenta exacta
// de la mano, no de la muestra.
func TestParteDiarioDeclaraTruncadoYUsaCuentaExacta(t *testing.T) {
	hoy := time.Now().Format("2006-01-02")
	var lista []remote.CorreoResumen
	for i := 0; i < 1001; i++ {
		lista = append(lista, remote.CorreoResumen{
			UID: 2000 - i, De: "alguien@ejemplo.com", Asunto: "hola",
			Fecha: hoy + " 10:00:00", Dominio: "ejemplo.com",
		})
	}
	brazo := &brazoMentira{
		correoLista: lista,
		buzones:     []remote.BuzonCorreo{{Usuario: "ezekiel", Total: 1500, Hoy: 1200, SinLeer: 1400}},
	}
	c, _ := coordinadorConMentira(t, brazo)
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "memory"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "memory", "REMITENTES.md"),
		[]byte("## Importantes\n- ejemplo.com\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	c.cfg = &Config{BaseDir: dir}
	parte, err := c.ParteDiarioCorreo(context.Background(), "ezekiel", QuienEsequiel)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(parte, "1400 sin leer") {
		t.Errorf("el sin-leer debe ser la cuenta exacta de la mano (1400), no la de la muestra:\n%s", parte[:400])
	}
	if !strings.Contains(strings.ToLower(parte), "muestra") &&
		!strings.Contains(strings.ToLower(parte), "truncad") {
		t.Errorf("el truncado a 1000 debe declararse:\n%s", parte[:400])
	}
}

// La propuesta de captura no caducaba ni ataba canal: un
// «bien» días después, en otro canal, guardaba el hecho.
func TestPropuestaCapturaCaducaYExigeCanal(t *testing.T) {
	ctx := context.Background()
	hecho := "Atlas es el servidor futuro de la casa con la tarjeta grande"
	c, _ := coordinadorConMentira(t, &brazoMentira{})
	if _, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel, Canal: "telefono"},
		hecho, strings.ToLower(hecho)); !ok {
		t.Fatal("el dictado debió proponerse")
	}
	// Otro canal: el «bien» no confirma esta propuesta.
	if resp, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel, Canal: "api"},
		"bien", "bien"); ok && strings.Contains(resp, "Guardado") {
		t.Fatalf("un «bien» de otro canal guardó la propuesta: %q", resp)
	}
	if propuesta, _ := c.memoria.Estado(ctx, clavePropuestaNota); propuesta == "" {
		t.Fatal("la propuesta debió seguir viva tras el «bien» de otro canal")
	}
	// Caducada: propuesta vieja escrita a mano con fecha de ayer.
	vieja := fmt.Sprintf(`{"hecho":%q,"canal":"telefono","fecha":%q}`,
		hecho, time.Now().Add(-24*time.Hour).UTC().Format(time.RFC3339))
	if err := c.memoria.FijarEstado(ctx, clavePropuestaNota, vieja); err != nil {
		t.Fatal(err)
	}
	resp, ok := c.capturarDictado(ctx, Peticion{Quien: QuienEsequiel, Canal: "telefono"},
		"bien", "bien")
	if ok && strings.Contains(resp, "Guardado") {
		t.Fatalf("una propuesta caducada se guardó: %q", resp)
	}
	if propuesta, _ := c.memoria.Estado(ctx, clavePropuestaNota); propuesta != "" {
		t.Errorf("la propuesta caducada debió limpiarse, queda %q", propuesta)
	}
}

// Libreta ilegible = todos desconocidos: sin HOUSE.md el
// vigía de red alertaba contra toda la casa y borraba lo
// aprendido; sin REMITENTES.md el de correo proponía a
// todos. Ilegible es hueco: no se juzga ni se marca.
func TestLibretaIlegibleNoJuzga(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir() // sin HOUSE.md ni REMITENTES.md
	brazo := &brazoMentira{
		censos: []string{"censo-1.json"},
		censoPor: map[string]contrato.CensoRed{
			"censo-1.json": {Fecha: "2026-12-15T10:00:00-06:00", Total: 1,
				Dispositivos: []contrato.DispositivoRed{
					{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"}}},
		},
		remitentes: map[string]int{"nuevo.example.com": 9},
	}
	c, avisador := coordinadorConMentira(t, brazo)
	// Dos rondas: ni a la segunda puede alertar sin libreta.
	c.rondaRed(ctx, dir)
	c.rondaRed(ctx, dir)
	c.rondaCorreo(ctx, dir)
	if len(avisador.alertas) != 0 {
		t.Fatalf("sin libreta no se juzga; alertas: %v", avisador.titulos())
	}
	if est := c.cargarEstadoRed(ctx); est.UltimoCenso != "" {
		t.Errorf("el censo quedó marcado juzgado sin libreta: %q", est.UltimoCenso)
	}
	if est := c.cargarEstadoVigiaCorreo(ctx); len(est.Propuestas) != 0 {
		t.Errorf("propuestas sin libreta: %v", est.Propuestas)
	}
}

// El mismo aparato dos veces en un censo contaba como dos
// censos seguidos: alerta al instante, sin segunda vista.
func TestDuplicadoEnMismoCensoNoAlerta(t *testing.T) {
	est := estadoRed{
		Aprendidas: map[string]string{},
		Pendientes: map[string]sospechosoRed{},
		Alertados:  map[string]string{},
	}
	d := contrato.DispositivoRed{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"}
	censo := contrato.CensoRed{Fecha: "2026-12-15T10:00:00-06:00",
		Dispositivos: []contrato.DispositivoRed{d, d}}
	if alertas := clasificarCenso(censo, nil, &est); len(alertas) != 0 {
		t.Fatalf("duplicado en el mismo censo alertó al instante: %v", alertas)
	}
	if len(est.Pendientes) != 1 {
		t.Fatalf("debe quedar un pendiente, hay %d", len(est.Pendientes))
	}
}

// El parte vigente dependía del orden de la lista: el último
// nombre mandaba, viniera como viniera. Manda el más nuevo.
func TestParteVigenteNoDependeDelOrden(t *testing.T) {
	ctx := context.Background()
	brazo := &brazoMentira{
		censos: []string{"censo-2026-12-15.json", "censo-2026-12-10.json"},
		censoPor: map[string]contrato.CensoRed{
			"censo-2026-12-15.json": {Fecha: "2026-12-15T10:00:00-06:00", Total: 7},
			"censo-2026-12-10.json": {Fecha: "2026-12-10T10:00:00-06:00", Total: 3},
		},
		inventarios: []string{"inv-2026-12-15.json", "inv-2026-12-10.json"},
		inventarioPor: map[string]contrato.InventarioFotos{
			"inv-2026-12-15.json": {Fecha: "2026-12-15T10:00:00Z", Registradas: 102},
			"inv-2026-12-10.json": {Fecha: "2026-12-10T10:00:00Z", Registradas: 100},
		},
	}
	c, _ := coordinadorConMentira(t, brazo)
	if _, err := c.ProcesarCenso(ctx); err != nil {
		t.Fatal(err)
	}
	if parte, _ := c.memoria.Estado(ctx, "censo"); !strings.Contains(parte, "2026-12-15") {
		t.Errorf("el parte de censo vigente no es el más nuevo: %q", parte)
	}
	if _, err := c.ProcesarInventarios(ctx); err != nil {
		t.Fatal(err)
	}
	if parte, _ := c.memoria.Estado(ctx, "fotos"); !strings.Contains(parte, "102 registradas") {
		t.Errorf("el parte de fotos vigente no es el más nuevo: %q", parte)
	}
}

// Túnel activo sin IP en el detalle: no se afirma la salida.
func TestTunelActivoSinIPNoAfirma(t *testing.T) {
	brazo := &brazoMentira{servicios: []contrato.Servicio{
		{Nombre: "qbittorrent", Estado: "activo", Detalle: "contenedores en pie"},
	}}
	c, _ := coordinadorConMentira(t, brazo)
	resp := c.respuestaDeTunel(context.Background())
	if strings.Contains(resp, "sale por el túnel Proton") {
		t.Fatalf("afirmó la salida sin IP medida: %q", resp)
	}
}

// Lease caducado: ni el latido revive ni el mismo titular
// renueva con la misma época; la época sube y cerca al zombi.
func TestLeaseCaducadoNoReviveConLaMismaEpoca(t *testing.T) {
	a := NuevoArrendamiento()
	epoca, ok := a.Reclamar("msi", 20*time.Millisecond)
	if !ok {
		t.Fatal("primer reclamo debió entrar")
	}
	// Renovación en vivo conserva la época.
	if e2, ok := a.Reclamar("msi", 20*time.Millisecond); !ok || e2 != epoca {
		t.Fatalf("renovación en vivo: época %d ok %v, quiero %d", e2, ok, epoca)
	}
	time.Sleep(40 * time.Millisecond)
	if a.Latido("msi", epoca, time.Minute) {
		t.Fatal("el latido revivió un arrendamiento caducado")
	}
	e3, ok := a.Reclamar("msi", time.Minute)
	if !ok || e3 <= epoca {
		t.Fatalf("reclamo tras caducar: época %d ok %v, quiero > %d", e3, ok, epoca)
	}
	if a.Vigente(epoca) {
		t.Fatal("la época vieja sigue vigente: el zombi no quedó cercado")
	}
	if !a.Vigente(e3) {
		t.Fatal("la época nueva debe estar vigente")
	}
}

// Contador: la revisión manda sobre el orden del archivo y
// una magnitud absurda no entra como kWh del día.
func TestFilasCrudasRevisionYTecho(t *testing.T) {
	crudo := []byte(
		"'x,12/14/2026,12/15/2026 10:00:00,1,2,30.5'\n" +
			"'x,12/14/2026,12/14/2026 09:00:00,1,2,99.9'\n" +
			"'x,12/13/2026,12/14/2026 09:00:00,1,2,99999'\n" +
			"'x,12/12/2026,12/13/2026 09:00:00,1,2,499'\n")
	filas := filasCrudas(crudo)
	if filas["2026-12-14"] != "30.5" {
		t.Errorf("la revisión más nueva debe mandar, quedó %q", filas["2026-12-14"])
	}
	if _, ok := filas["2026-12-13"]; ok {
		t.Errorf("99999 kWh en un día entró como fila: %q", filas["2026-12-13"])
	}
	if filas["2026-12-12"] != "499" {
		t.Errorf("499 kWh (bajo el techo) debió entrar, quedó %q", filas["2026-12-12"])
	}
	acumulado := filasAcumulado([]byte("fecha,kwh\n2026-12-13,99999\n2026-12-12,40\n"))
	if _, ok := acumulado["2026-12-13"]; ok {
		t.Errorf("el acumulado aceptó 99999: %q", acumulado["2026-12-13"])
	}
}

// La alerta dice la primera vista real, no la fecha del
// censo que alerta.
func TestAlertaRedDicePrimeraVistaReal(t *testing.T) {
	est := estadoRed{Aprendidas: map[string]string{}, Pendientes: map[string]sospechosoRed{}, Alertados: map[string]string{}}
	d := contrato.DispositivoRed{IP: "192.168.1.99", MAC: "11:22:33:44:55:66", Nombre: "unknownX"}
	clasificarCenso(contrato.CensoRed{Fecha: "2026-12-15T10:00:00-06:00", Dispositivos: []contrato.DispositivoRed{d}}, nil, &est)
	alertas := clasificarCenso(contrato.CensoRed{Fecha: "2026-12-15T10:05:00-06:00", Dispositivos: []contrato.DispositivoRed{d}}, nil, &est)
	if len(alertas) != 1 || alertas[0].PrimeraVez != "2026-12-15T10:00:00-06:00" {
		t.Fatalf("primera vista mal dicha: %+v", alertas)
	}
}

// ProcesarConsumo no devuelve éxito si el parte no fijó.
func TestProcesarConsumoSinFijarNoDiceExito(t *testing.T) {
	brazo := &brazoMentira{datosCorriente: []byte("'x,12/14/2026,12/15/2026 09:00:00,1,2,30.5'\n")}
	c, _ := coordinadorConMentira(t, brazo)
	ctx, cancelar := context.WithCancel(context.Background())
	cancelar()
	if n, err := c.ProcesarConsumo(ctx); err == nil || n != 0 {
		t.Fatalf("sin fijar debió dar error y 0: n=%d err=%v", n, err)
	}
}
