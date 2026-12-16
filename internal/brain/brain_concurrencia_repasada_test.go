package brain

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"
)

type cerebroInstantaneo struct{}

func (cerebroInstantaneo) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	return Respuesta{Texto: "ok"}, nil
}
func (cerebroInstantaneo) Salud(ctx context.Context) (string, bool) { return "", true }

// Alta 16: Pensar contra Cerrar no debe enviar sobre la cola
// cerrada, y Arrancar contra Cerrar no debe dejar la goroutine
// fuera de la espera de Cerrar.
func TestCauceSerialPensarContraCerrar(t *testing.T) {
	for vuelta := 0; vuelta < 200; vuelta++ {
		cauce := NuevoCauceSerial(cerebroInstantaneo{})
		cauce.Arrancar()
		var wg sync.WaitGroup
		for i := 0; i < 32; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, _ = cauce.Pensar(context.Background(), Peticion{})
			}()
		}
		cauce.Cerrar()
		wg.Wait()
	}
}

func TestCauceSerialArrancarContraCerrar(t *testing.T) {
	for vuelta := 0; vuelta < 500; vuelta++ {
		cauce := NuevoCauceSerial(cerebroInstantaneo{})
		var wg sync.WaitGroup
		wg.Add(2)
		go func() { defer wg.Done(); cauce.Arrancar() }()
		go func() { defer wg.Done(); cauce.Cerrar() }()
		wg.Wait()
		select {
		case <-cauce.hecho:
		default:
			t.Fatalf("vuelta %d: Arrancar y Cerrar volvieron sin goroutine terminada", vuelta)
		}
	}
}

// Alta 17: techo ausente no es ilimitado — la región nace con
// su techo de la casa — y techo cero o negativo es región
// cerrada, igual que ya era la conversación.
func TestArenaTechosAusentesYCero(t *testing.T) {
	enorme := strings.Repeat("palabra de la casa. ", 400)

	ausente := Presupuesto{VentanaTotal: 4096, Reserva: 256}
	sistema, mensajes := ausente.Ensamblar(Partes{
		Identidad: enorme, Memoria: enorme, Observacion: enorme, Tarea: enorme,
		Conversacion: []Mensaje{{Papel: "user", Contenido: enorme}},
	})
	total := EstimarTokens(sistema)
	for _, m := range mensajes {
		total += EstimarTokens(m.Contenido)
	}
	if limite := 4096 - 256 - 192; total > limite {
		t.Fatalf("regiones ausentes desbordaron la arena: %d contra %d", total, limite)
	}
	if !strings.Contains(sistema, "[recortado") {
		t.Fatal("lo que no cabe en el techo por defecto debe recortarse con marca")
	}

	cerrada := Presupuesto{
		VentanaTotal: 4096, Reserva: 256,
		Regiones: map[string]int{
			RegionIdentidad: 0, RegionTarea: 192, RegionMemoria: -5,
			RegionObservacion: 0, RegionConversacion: 0, RegionContingencia: 192,
		},
	}
	sistema, mensajes = cerrada.Ensamblar(Partes{
		Identidad: "identidad secreta", Memoria: "memoria secreta",
		Observacion: "observación secreta", Tarea: "¿cómo está la casa?",
		Conversacion: []Mensaje{{Papel: "user", Contenido: "historia secreta"}},
	})
	for _, secreto := range []string{"identidad secreta", "memoria secreta", "observación secreta", "historia secreta"} {
		if strings.Contains(sistema, secreto) {
			t.Fatalf("una región cerrada dejó entrar %q", secreto)
		}
		for _, m := range mensajes {
			if strings.Contains(m.Contenido, secreto) {
				t.Fatalf("una región cerrada dejó entrar %q", secreto)
			}
		}
	}
	if len(mensajes) != 1 || mensajes[0].Contenido != "¿cómo está la casa?" {
		t.Fatalf("la tarea con techo sí entra: %+v", mensajes)
	}
	if got := ajustar("texto", 0, nil); got != "" {
		t.Fatalf("ajustar con techo cero devolvió %q, no región cerrada", got)
	}
	if got := recortar("texto", -1); got != "" {
		t.Fatalf("recortar con techo negativo devolvió %q, no región cerrada", got)
	}
}

// Alta 17: ventana y reserva ausentes nacen con los valores
// de la casa, y una reserva que se come la ventana no deja
// entrar ninguna región en silencio.
func TestArenaVentanaYReservaRotas(t *testing.T) {
	enorme := strings.Repeat("palabra de la casa. ", 400)

	sistema, mensajes := Presupuesto{}.Ensamblar(Partes{
		Identidad: enorme, Memoria: enorme, Tarea: enorme,
	})
	total := EstimarTokens(sistema)
	for _, m := range mensajes {
		total += EstimarTokens(m.Contenido)
	}
	if limite := 4096 - 256 - 192; total > limite {
		t.Fatalf("arena vacía desbordó: %d contra %d", total, limite)
	}

	sistema, mensajes = Presupuesto{
		VentanaTotal: 100, Reserva: 256,
		Regiones: map[string]int{RegionContingencia: 0},
	}.Ensamblar(Partes{Identidad: "identidad secreta", Tarea: "tarea secreta"})
	if strings.Contains(sistema, "identidad secreta") || len(mensajes) != 0 {
		t.Fatalf("sin disponible no entra ninguna región: sistema=%q mensajes=%+v", sistema, mensajes)
	}

	// Contingencia negativa no amplía lo disponible.
	sistema, _ = Presupuesto{
		VentanaTotal: 4096, Reserva: 256,
		Regiones: map[string]int{
			RegionIdentidad: 384, RegionTarea: 192, RegionMemoria: 1920,
			RegionObservacion: 768, RegionConversacion: 384, RegionContingencia: -100000,
		},
	}.Ensamblar(Partes{Identidad: enorme, Memoria: enorme, Observacion: enorme})
	if total := EstimarTokens(sistema); total > 4096-256 {
		t.Fatalf("contingencia negativa amplió la arena: %d", total)
	}
}

// Alta 18: el veredicto afirmativo también caduca — un modelo
// cambiado bajo la misma URL se re-coteja y deja de pensar.
func TestVeredictoAfirmativoCaduca(t *testing.T) {
	guardado := reintentoIdentidad
	reintentoIdentidad = 20 * time.Millisecond
	defer func() { reintentoIdentidad = guardado }()
	// Pensar calibra el factor global del estimador (B-02);
	// se devuelve a sin calibrar para no mover a los demás.
	defer factorCalibrado.Store(0)

	cambiante, cambiar := servidorQueCambia(t,
		"/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf",
		"/modelos/Qwen3-8B-Q4_K_M.gguf")
	bueno := servidorCerebro(t, "/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf", true)
	cfg := &ConfigModelos{}
	cfg.Modelo.Nombre = "Qwen3-4B-Instruct-2507"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cfg.Cerebros.Principal = Extremo{Maquina: "cambiante", Extremo: cambiante.URL}
	cfg.Cerebros.Suplente = Extremo{Maquina: "bueno", Extremo: bueno.URL}
	cfg.ContextoTokens = 4096
	cliente := NuevoClienteQwen(cfg)
	pet := Peticion{Mensajes: []Mensaje{{Papel: "user", Contenido: "hola"}}}

	resp, err := cliente.Pensar(context.Background(), pet)
	if err != nil || resp.Extremo != "cambiante" {
		t.Fatalf("primero piensa el principal declarado: resp=%+v err=%v", resp, err)
	}
	cambiar()
	time.Sleep(30 * time.Millisecond)
	resp, err = cliente.Pensar(context.Background(), pet)
	if err != nil {
		t.Fatalf("segundo pensamiento: %v", err)
	}
	if resp.Extremo != "bueno" {
		t.Fatalf("pensó con %q tras cambiar el modelo bajo la misma URL; el veredicto afirmativo no caducó", resp.Extremo)
	}
}
