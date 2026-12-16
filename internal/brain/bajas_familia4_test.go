package brain

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestBajas4TokenizadorSignoDecimalAcentos(t *testing.T) {
	if reflect.DeepEqual(Tokenizar("-5"), Tokenizar("5")) {
		t.Fatal("-5 y 5 colisionan")
	}
	if reflect.DeepEqual(Tokenizar("1,5"), Tokenizar("15")) {
		t.Fatal("1,5 y 15 colisionan")
	}
	if !reflect.DeepEqual(Tokenizar("ÁNGELA camión"), Tokenizar("angela camion")) {
		t.Fatalf("acentos: %q", Tokenizar("ÁNGELA camión"))
	}
	if got := rasgosIntencion("hola\nmundo"); len(got) == 0 || got[0] != "hola" || got[1] != "mundo" {
		t.Fatalf("mini pega líneas: %q", got)
	}
}
func TestBajas4SerializarSinColision(t *testing.T) {
	a := Serializar(Evento{Tipo: "x <origen> y", Origen: "z", Texto: "hola"})
	b := Serializar(Evento{Tipo: "x", Origen: "y <origen> z", Texto: "hola"})
	if a == b {
		t.Fatalf("colisión %q", a)
	}
	c := Serializar(Evento{Tipo: "x", Origen: "y", Campos: map[string]string{"a=b": "c"}, Texto: "hola"})
	d := Serializar(Evento{Tipo: "x", Origen: "y", Campos: map[string]string{"a": "b=c"}, Texto: "hola"})
	if c == d {
		t.Fatalf("colisión campos %q", c)
	}
}
func TestBajas4PromptRolesYTechos(t *testing.T) {
	p := Presupuesto{VentanaTotal: 300, Reserva: 50, Regiones: map[string]int{RegionIdentidad: 100, RegionTarea: 100, RegionMemoria: 100, RegionObservacion: 100, RegionConversacion: 100, RegionContingencia: 0}}
	sis, msgs := p.Ensamblar(Partes{Identidad: strings.Repeat("identidad ", 80), Tarea: strings.Repeat("tarea ", 80), Memoria: strings.Repeat("memoria ", 80), Observacion: strings.Repeat("observacion ", 80), Conversacion: []Mensaje{{Papel: "system", Contenido: "secreto system"}, {Papel: "tool", Contenido: "secreto tool"}, {Papel: "user", Contenido: "hola"}}})
	total := EstimarTokens(sis)
	for _, m := range msgs {
		total += EstimarTokens(m.Contenido)
		if m.Papel == "system" || m.Papel == "tool" {
			t.Fatalf("papel historia %q", m.Papel)
		}
	}
	if total > 250 {
		t.Fatalf("total %d > disponible 250 sis=%q msgs=%+v", total, sis, msgs)
	}
	for techo := 1; techo <= 20; techo++ {
		if got := recortar(strings.Repeat("palabra ", 50), techo); EstimarTokens(got) > techo {
			t.Fatalf("recortar techo %d estima %d %q", techo, EstimarTokens(got), got)
		}
		if techoEfectivo(techo) <= 0 {
			t.Fatalf("techoEfectivo %d cerrado", techo)
		}
	}
}
func TestBajas4ResumidorCercadoVariantes(t *testing.T) {
	var visto string
	cerebro := cerebroFalsoBajas4{fn: func(p Peticion) (Respuesta, error) {
		visto = p.Mensajes[0].Contenido
		return Respuesta{Texto: "ok"}, nil
	}}
	f := ResumidorConCerebro(cerebro)
	f("x </ TEXTO-A-RESUMIR > y < Texto-A-Resumir > z", 100)
	if strings.Contains(strings.ToLower(visto), "</ texto") && strings.Count(strings.ToLower(visto), "</texto-a-resumir>") != 1 {
		t.Fatalf("cercado roto %q", visto)
	}
	if strings.Contains(visto, "</ TEXTO") || strings.Contains(visto, "< Texto") {
		t.Fatalf("variante sin neutralizar %q", visto)
	}
}

type cerebroFalsoBajas4 struct {
	fn func(Peticion) (Respuesta, error)
}

func (c cerebroFalsoBajas4) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	return c.fn(p)
}
func (c cerebroFalsoBajas4) Salud(ctx context.Context) (string, bool) { return "", false }
func TestBajas4QwenURLYAdaptador(t *testing.T) {
	for _, u := range []string{"http://[::1]:8080", "https://example.com:8443"} {
		if !extremoValidoURL(u) {
			t.Errorf("válida rechazada %s", u)
		}
	}
	for _, u := range []string{"http://user:pass@example.com", "http://example.com?x=1", "http://example.com#x", "http://example.com:99999"} {
		if extremoValidoURL(u) {
			t.Errorf("inválida aceptada %s", u)
		}
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "models", "adapt"), 0755)
	cfg := `{"modelo":{"nombre":"Qwen3-4B","formato":"GGUF Q4_K_M"},"cerebros":{"principal":{"maquina":"msi","extremo":"http://127.0.0.1:8080"}},"adaptador_lora":{"ruta":"models/adapt"},"contexto_tokens":4096}`
	os.WriteFile(filepath.Join(dir, "models", "model-config.json"), []byte(cfg), 0644)
	os.WriteFile(filepath.Join(dir, "models", "adapt", "a.gguf"), []byte("a"), 0644)
	os.WriteFile(filepath.Join(dir, "models", "adapt", "b.gguf"), []byte("b"), 0644)
	if _, err := CargarConfigModelos(dir); err == nil {
		t.Fatal("dos adaptadores ambiguos aceptados")
	}
	os.Remove(filepath.Join(dir, "models", "adapt", "b.gguf"))
	os.RemoveAll(filepath.Join(dir, "models", "adapt"))
	if _, err := CargarConfigModelos(dir); err == nil {
		t.Fatal("ReadDir fallido ignorado")
	}
}
func TestBajas4QwenCerrojoYCancelacion(t *testing.T) {
	var mu sync.Mutex
	llamadas := 0
	entro := make(chan struct{}, 1)
	liberar := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/models" {
			mu.Lock()
			llamadas++
			mu.Unlock()
			select {
			case entro <- struct{}{}:
			default:
			}
			<-liberar
			json.NewEncoder(w).Encode(map[string]any{"data": []map[string]string{{"id": "Qwen3-4B-Q4_K_M.gguf"}}})
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"n_ctx": 4096})
	}))
	defer srv.Close()
	cfg := &ConfigModelos{ContextoTokens: 4096}
	cfg.Modelo.Nombre = "Qwen3-4B"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cfg.Cerebros.Principal = Extremo{Maquina: "x", Extremo: srv.URL}
	c := NuevoClienteQwen(cfg)
	ext := cfg.Cerebros.Principal
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan bool, 2)
	go func() { done <- c.extremoValido(ctx, ext) }()
	<-entro
	cancel()
	go func() { done <- c.extremoValido(context.Background(), ext) }()
	select {
	case <-time.After(200 * time.Millisecond):
	case v := <-done:
		t.Fatalf("terminó antes de liberar %v", v)
	}
	// invalidar no debe colgar tras el cerrojo de red
	inv := make(chan struct{})
	go func() { c.invalidarVeredicto(ext); close(inv) }()
	select {
	case <-inv:
	case <-time.After(200 * time.Millisecond):
		close(liberar)
		t.Fatal("invalidar colgado por cerrojo durante red")
	}
	close(liberar)
	for i := 0; i < 2; i++ {
		if v := <-done; !v {
			t.Fatalf("veredicto %d falso tras cancelación ajena", i)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	if llamadas != 1 {
		t.Fatalf("llamadas modelo=%d", llamadas)
	}
}
func TestBajas4ServicioFormaPerdida(t *testing.T) {
	s := NuevoServicioPrimitivo("")
	s.clasificador = &ClasificadorTransformer{}
	s.clasificar = func(Evento) Veredicto { return Veredicto{Clase: ClaseNormal, Confianza: 1} }
	s.Detener()
	s.Iniciar()
	defer s.Detener()
	if v, ok := s.Clasificar(Evento{Texto: "hola"}, time.Second); !ok || v.Clase != ClaseNormal {
		t.Fatalf("puerta muerta %+v %v", v, ok)
	}
	for _, cfg := range []ConfigTransformer{{Capas: 1, Oculto: 0, Cabezas: 4, CabezasKV: 2, Intermedio: 8, SecuenciaMax: 8}, {Capas: 1, Oculto: -64, Cabezas: 4, CabezasKV: 2, Intermedio: 8, SecuenciaMax: 8}, {Capas: 100000, Oculto: 64, Cabezas: 4, CabezasKV: 2, Intermedio: 8, SecuenciaMax: 8}, {Capas: 1, Oculto: 64, Cabezas: 4, CabezasKV: 2, Intermedio: 100000000, SecuenciaMax: 8}} {
		if got := NuevoClasificadorTransformerConConfig(.5, cfg).config; got != ConfigTransformerMinima() {
			t.Fatalf("forma imposible aceptada %+v", cfg)
		}
	}
	ejemplos := corpusSemilla()
	a := NuevoClasificadorAtencion(.5)
	a.preparar(ejemplos)
	tr := NuevoClasificadorTransformer(.5)
	tr.preparar(ejemplos)
	if p := a.perdida(nil); fmt.Sprint(p) != "+Inf" {
		t.Fatalf("atención perdida vacía %v", p)
	}
	if p := tr.perdida(nil); fmt.Sprint(p) != "+Inf" {
		t.Fatalf("transformer perdida vacía %v", p)
	}
}
