package monitor

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"igor/internal/contador"
	"igor/internal/contrato"
)

// Familia 6 (bajas, repasada 2026-12-15): sondas y métricas.

// chequeoVariable devuelve lo que diga la variable en cada pasada.
func chequeoVariable(salud *SaludCasa) ChequeoSalud {
	return func(context.Context) SaludCasa { return *salud }
}

func saludCon(estados ...string) SaludCasa {
	s := SaludCasa{MemoriaOK: true}
	for _, e := range estados {
		s.Servicios = append(s.Servicios,
			contrato.Servicio{Nombre: "jellyfin", Estado: e, Detalle: "detalle"})
	}
	return s
}

// Un servicio duplicado en la misma pasada es UN fallo, no dos:
// la alerta sigue exigiendo dos pasadas seguidas.
func TestDuplicadoNoCuentaDosFallos(t *testing.T) {
	avisador := &avisadorContador{}
	salud := saludCon("caido", "caido")
	m := NuevoMonitor(nil, chequeoVariable(&salud), avisador, 0)
	m.unaPasada(context.Background())
	if avisador.n != 0 {
		t.Fatalf("duplicado en una pasada avisó: %d avisos, quiero 0", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("segunda pasada duplicada: %d avisos, quiero 1", avisador.n)
	}
	m.unaPasada(context.Background())
	if avisador.n != 1 {
		t.Fatalf("el enfriamiento manda también con duplicados: %d", avisador.n)
	}
}

// Un servicio que desaparece de la pasada no conserva su cuenta:
// al reaparecer caído cuenta desde cero, y su enfriamiento viejo
// no suprime la alerta nueva.
func TestDesaparecidoNoConservaCuenta(t *testing.T) {
	avisador := &avisadorContador{}
	salud := saludCon("caido")
	m := NuevoMonitor(nil, chequeoVariable(&salud), avisador, 0)
	m.unaPasada(context.Background())  // fallo 1
	salud = SaludCasa{MemoriaOK: true} // desaparece
	m.unaPasada(context.Background())
	salud = saludCon("caido")
	m.unaPasada(context.Background()) // reaparece: fallo 1 otra vez
	if avisador.n != 0 {
		t.Fatalf("la cuenta vieja sobrevivió a la desaparición: %d avisos", avisador.n)
	}
	m.unaPasada(context.Background()) // fallo 2: avisa
	if avisador.n != 1 {
		t.Fatalf("segundo fallo tras reaparecer: %d avisos, quiero 1", avisador.n)
	}
	// Desaparece ya avisado y vuelve: el enfriamiento viejo no
	// debe tragarse la caída nueva.
	salud = SaludCasa{MemoriaOK: true}
	m.unaPasada(context.Background())
	salud = saludCon("caido")
	m.unaPasada(context.Background())
	m.unaPasada(context.Background())
	if avisador.n != 2 {
		t.Fatalf("enfriamiento de la encarnación anterior suprimió: %d avisos, quiero 2", avisador.n)
	}
}

// Degradado (y desconocido) no es recuperación: no limpia la
// cuenta ni el enfriamiento; solo «activo» limpia.
func TestDegradadoNoLimpiaComoRecuperado(t *testing.T) {
	for _, intermedio := range []string{"degradado", "desconocido"} {
		avisador := &avisadorContador{}
		salud := saludCon("caido")
		m := NuevoMonitor(nil, chequeoVariable(&salud), avisador, 0)
		m.unaPasada(context.Background()) // fallo 1
		salud = saludCon(intermedio)
		m.unaPasada(context.Background()) // ni suma ni limpia
		if avisador.n != 0 {
			t.Fatalf("%s avisó solo: %d", intermedio, avisador.n)
		}
		salud = saludCon("caido")
		m.unaPasada(context.Background()) // fallo 2: la cuenta seguía
		if avisador.n != 1 {
			t.Fatalf("%s limpió la cuenta como recuperado: %d avisos, quiero 1", intermedio, avisador.n)
		}
		salud = saludCon(intermedio)
		m.unaPasada(context.Background())
		salud = saludCon("caido")
		m.unaPasada(context.Background())
		if avisador.n != 1 {
			t.Fatalf("%s limpió el enfriamiento: %d avisos, quiero 1", intermedio, avisador.n)
		}
	}
}

type registroContador struct{ n int }

func (r *registroContador) Error(string, ...any) { r.n++ }

// La memoria caída no escribe en la bitácora en cada pasada:
// un aviso, enfriamiento, y la recuperación rearma.
func TestMemoriaCaidaNoHaceRuidoSinEnfriamiento(t *testing.T) {
	reg := &registroContador{}
	salud := SaludCasa{MemoriaOK: false}
	m := NuevoMonitor(reg, chequeoVariable(&salud), &avisadorContador{}, 0)
	for i := 0; i < 3; i++ {
		m.unaPasada(context.Background())
	}
	if reg.n != 1 {
		t.Fatalf("tres pasadas con la memoria caída: %d líneas, quiero 1", reg.n)
	}
	// Pasado el enfriamiento, la memoria que sigue caída se
	// vuelve a decir.
	base := time.Date(2026, 12, 15, 12, 0, 0, 0, time.Local)
	m.ahora = func() time.Time { return base.Add(2 * time.Hour) }
	m.memoriaAvisadoEn = base
	m.unaPasada(context.Background())
	if reg.n != 2 {
		t.Fatalf("memoria caída tras el enfriamiento: %d líneas, quiero 2", reg.n)
	}
	salud.MemoriaOK = true
	m.unaPasada(context.Background())
	salud.MemoriaOK = false
	m.unaPasada(context.Background())
	if reg.n != 3 {
		t.Fatalf("tras recuperarse y recaer debe avisar otra vez: %d líneas, quiero 3", reg.n)
	}
}

// La vigía del contador: el error de lectura tampoco hace ruido
// en cada pasada, y un hueco de datos (SinDatos) no es «volvió a
// la banda»: la misma alerta no se reenvía cuando el dato vuelve.
func TestVigiaErrorSinRuidoYHuecoNoReenvia(t *testing.T) {
	reg := &registroContador{}
	avisador := &avisadorFalso{}
	inf := contador.Informe{Alerta: "PASE", AlertaMensaje: "Ya no se alcanza.",
		Proyeccion: 1200, DiaDelCiclo: 20, DiasTotales: 29}
	modo := "alerta"
	v := NuevaVigiaContador(reg, func(context.Context) (contador.Informe, error) {
		switch modo {
		case "error":
			return contador.Informe{}, errors.New("sin lectura")
		case "hueco":
			h := inf
			h.SinDatos = true
			return h, nil
		default:
			return inf, nil
		}
	}, time.Minute)
	v.FijarAvisador(avisador)
	v.ahora = func() time.Time { return tarde }

	v.unaPasada(context.Background()) // alerta: 1 aviso
	modo = "hueco"
	v.unaPasada(context.Background()) // hueco: ni avisa ni limpia
	modo = "alerta"
	v.unaPasada(context.Background()) // el dato vuelve, misma alerta
	if len(avisador.alertas) != 1 {
		t.Fatalf("la alerta se reenvió tras el hueco: %d avisos, quiero 1", len(avisador.alertas))
	}

	modo = "error"
	for i := 0; i < 3; i++ {
		v.unaPasada(context.Background())
	}
	if reg.n != 1 {
		t.Fatalf("tres pasadas en error: %d líneas, quiero 1", reg.n)
	}
	// Pasado el enfriamiento, el error que sigue se vuelve a decir.
	v.ahora = func() time.Time { return tarde.Add(2 * time.Hour) }
	v.unaPasada(context.Background())
	if reg.n != 2 {
		t.Fatalf("error sostenido tras el enfriamiento: %d líneas, quiero 2", reg.n)
	}
}

// Reasignados >0 ya en la primera corrida (sin anterior) alertan,
// como los pendientes; sin subida entre corridas, no.
func TestReasignadosPrimeraCorridaAlertan(t *testing.T) {
	tres := 3
	ahora := &contrato.Instantanea{SMART: []contrato.DatosSMART{
		{Dispositivo: "/dev/sda", Salud: "PASSED", SectoresReasignados: &tres}}}
	if alertas := EvaluarInstantanea(ahora, nil); len(alertas) != 1 {
		t.Fatalf("reasignados en primera corrida: %d alertas, quiero 1: %+v", len(alertas), alertas)
	}
	antes := &contrato.Instantanea{SMART: []contrato.DatosSMART{
		{Dispositivo: "/dev/sda", Salud: "PASSED", SectoresReasignados: &tres}}}
	if alertas := EvaluarInstantanea(ahora, antes); len(alertas) != 0 {
		t.Fatalf("reasignados estables no alertan de nuevo: %+v", alertas)
	}
	cinco := 5
	ahora.SMART[0].SectoresReasignados = &cinco
	if alertas := EvaluarInstantanea(ahora, antes); len(alertas) != 1 {
		t.Fatalf("reasignados al alza: %d alertas, quiero 1", len(alertas))
	}
}

// ErrorDisponible no suprime un FAILED ya conocido; el hueco solo
// calla las métricas que no se pudieron leer.
func TestErrorDisponibleNoSuprimeFailed(t *testing.T) {
	nueve, sesenta := 9, 60
	inst := &contrato.Instantanea{SMART: []contrato.DatosSMART{
		{Dispositivo: "/dev/sda", Salud: "FAILED", ErrorDisponible: "smartctl salió 4",
			SectoresPendientes: &nueve, TemperaturaC: &sesenta}}}
	alertas := EvaluarInstantanea(inst, nil)
	if len(alertas) != 1 || alertas[0].Nivel != NivelActuar ||
		!strings.Contains(alertas[0].Titulo, "FAILED") {
		t.Fatalf("FAILED con error de lectura debe alertar solo él: %+v", alertas)
	}
	inst.SMART[0].Salud = "PASSED"
	if alertas := EvaluarInstantanea(inst, nil); len(alertas) != 0 {
		t.Fatalf("con hueco y sin FAILED no se inventan alertas: %+v", alertas)
	}
}

// El detalle de espacio no dice «ha perdido 0,0 GiB»: lo pequeño
// se dice en MiB y el decimal redondea, no trunca.
func TestDetalleEspacioNoTruncaACero(t *testing.T) {
	const mib = 1024 * 1024
	antes := &contrato.Instantanea{Volumenes: []contrato.Volumen{
		{Ruta: "/datos", TotalBytes: 100 * 1024 * mib, LibreBytes: 50 * 1024 * mib}}}
	ahora := &contrato.Instantanea{Volumenes: []contrato.Volumen{
		{Ruta: "/datos", TotalBytes: 100 * 1024 * mib, UsadoPct: 92,
			LibreBytes: 50*1024*mib - 40*mib}}}
	alertas := EvaluarInstantanea(ahora, antes)
	if len(alertas) != 1 || !strings.Contains(alertas[0].Detalle, "40 MiB") {
		t.Fatalf("perder 40 MiB debe decirse en MiB: %+v", alertas)
	}
	// 1,99 GiB perdidos se redondean a 2,0, no se truncan a 1,9.
	ahora.Volumenes[0].LibreBytes = 50*1024*mib - 2038*mib
	alertas = EvaluarInstantanea(ahora, antes)
	if len(alertas) != 1 || !strings.Contains(alertas[0].Detalle, "2,0 GiB") {
		t.Fatalf("1,99 GiB debe redondear a 2,0 GiB: %+v", alertas)
	}
}

// El cruce de Jellyfin también mira la sonda degradada o
// desconocida contra el contenedor, no solo la caída.
func TestVeredictoJellyfinCruzaDegradadoYDesconocido(t *testing.T) {
	sonda := func(estado string) contrato.Servicio {
		return contrato.Servicio{Nombre: "jellyfin", Estado: estado, Detalle: "sonda " + estado}
	}
	cont := func(estado string) *contrato.Servicio {
		return &contrato.Servicio{Nombre: "jellyfin", Estado: estado, Detalle: "contenedor " + estado}
	}
	casos := []struct {
		sonda, contenedor, quiero string
	}{
		{"desconocido", "caido", "caido"}, // la única vía que leyó dice caído
		{"desconocido", "degradado", "degradado"},
		{"degradado", "caido", "caido"},          // las dos vías mal
		{"degradado", "activo", "degradado"},     // corre pero enfermo
		{"caido", "degradado", "degradado"},      // no responde y el contenedor está enfermo
		{"desconocido", "activo", "desconocido"}, // corre, pero la sonda no verificó salud
	}
	for _, c := range casos {
		v := VeredictoJellyfin(sonda(c.sonda), cont(c.contenedor))
		if v.Estado != c.quiero {
			t.Errorf("sonda %s + contenedor %s: estado %s, quiero %s (%+v)",
				c.sonda, c.contenedor, v.Estado, c.quiero, v)
		}
		if !strings.Contains(v.Detalle, "contenedor") {
			t.Errorf("sonda %s + contenedor %s: el detalle no cruza: %q",
				c.sonda, c.contenedor, v.Detalle)
		}
	}
	// Sin contenedor que cruzar, degradado/desconocido quedan como
	// la sonda los dejó.
	if v := VeredictoJellyfin(sonda("degradado"), nil); v.Estado != "degradado" {
		t.Errorf("degradado sin brazo: %+v", v)
	}
	if v := VeredictoJellyfin(sonda("desconocido"), cont("desconocido")); v.Estado != "desconocido" {
		t.Errorf("desconocido sin lectura: %+v", v)
	}
}

// Repuestos NVMe bajos alertan; sin medir, no.
func TestF6RepuestosBajosAlertan(t *testing.T) {
	siete := 7
	inst := &contrato.Instantanea{SMART: []contrato.DatosSMART{
		{Dispositivo: "/dev/nvme0n1", Salud: "PASSED", RepuestosPct: &siete}}}
	encontrada := false
	for _, a := range EvaluarInstantanea(inst, nil) {
		if strings.Contains(a.Titulo, "Repuestos") {
			encontrada = true
		}
	}
	if !encontrada {
		t.Fatal("available_spare 7% no alertó")
	}
	inst.SMART[0].RepuestosPct = nil
	for _, a := range EvaluarInstantanea(inst, nil) {
		if strings.Contains(a.Titulo, "Repuestos") {
			t.Fatalf("sin medir alertó igual: %+v", a)
		}
	}
}
