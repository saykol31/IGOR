package brain

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// B-05: el cotejo de identidad — el servido llega como ruta
// del .gguf y el declarado como nombre y formato.
func TestModeloCoincide(t *testing.T) {
	casos := []struct {
		nombre, formato, servido string
		esperado                 bool
	}{
		{"Qwen3-4B-Instruct-2507", "GGUF Q4_K_M", "/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf", true},
		{"Qwen3-4B-Instruct-2507", "GGUF Q4_K_M", "Qwen3-4B-Instruct-2507-Q4_K_M.gguf", true},
		{"Qwen3-4B-Instruct-2507", "GGUF Q4_K_M", "/modelos/Qwen3-8B-Instruct-Q4_K_M.gguf", false},
		{"Qwen3-4B-Instruct-2507", "GGUF Q4_K_M", "/modelos/Qwen3-4B-Instruct-2507-Q8_0.gguf", false},
		{"Qwen3-4B-Instruct-2507", "", "/modelos/Qwen3-4B-Instruct-2507-Q8_0.gguf", true},
		{"", "", "/modelos/lo-que-sea.gguf", false}, // config vacía no acepta todo (medias 8)
	}
	for _, c := range casos {
		if got := modeloCoincide(c.nombre, c.formato, c.servido); got != c.esperado {
			t.Fatalf("modeloCoincide(%q, %q, %q) = %v, se esperaba %v",
				c.nombre, c.formato, c.servido, got, c.esperado)
		}
	}
}

// servidorCerebro finge un llama.cpp que sirve el modelo
// dado y, si conChat, también responde pensamientos.
func servidorCerebro(t *testing.T, modelo string, conChat bool) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"data":[{"id":%q}]}`, modelo)
	})
	if conChat {
		mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"respuesta del bueno"}}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
		})
	}
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

func configDosCerebros(malo, bueno *httptest.Server) *ConfigModelos {
	cfg := &ConfigModelos{}
	cfg.Modelo.Nombre = "Qwen3-4B-Instruct-2507"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cfg.Cerebros.Principal = Extremo{Maquina: "malo", Extremo: malo.URL}
	cfg.Cerebros.Suplente = Extremo{Maquina: "bueno", Extremo: bueno.URL}
	cfg.ContextoTokens = 4096
	return cfg
}

// B-05: el principal sirve OTRO modelo; Pensar lo salta y
// piensa con el suplente, que sí sirve el declarado.
func TestPensarSaltaElCerebroEquivocado(t *testing.T) {
	malo := servidorCerebro(t, "/modelos/Qwen3-8B-Q4_K_M.gguf", true)
	bueno := servidorCerebro(t, "/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf", true)
	cliente := NuevoClienteQwen(configDosCerebros(malo, bueno))
	resp, err := cliente.Pensar(context.Background(), Peticion{
		Mensajes: []Mensaje{{Papel: "user", Contenido: "hola"}},
	})
	if err != nil {
		t.Fatalf("pensar: %v", err)
	}
	if resp.Extremo != "bueno" {
		t.Fatalf("pensó con %q; el malo servía otro modelo y debía saltarse", resp.Extremo)
	}
}

// B-05: si ningún extremo sirve el modelo declarado, el
// error lo dice por su nombre — nadie piensa por la casa
// con un cerebro que no es el suyo.
func TestPensarSinCerebroValido(t *testing.T) {
	malo1 := servidorCerebro(t, "/modelos/Qwen3-8B-Q4_K_M.gguf", true)
	malo2 := servidorCerebro(t, "/modelos/llama-3.1-8b-Q4_K_M.gguf", true)
	cliente := NuevoClienteQwen(configDosCerebros(malo1, malo2))
	_, err := cliente.Pensar(context.Background(), Peticion{
		Mensajes: []Mensaje{{Papel: "user", Contenido: "hola"}},
	})
	if err == nil || !strings.Contains(err.Error(), "no sirve el modelo declarado") {
		t.Fatalf("error = %v; se esperaba el rechazo por identidad", err)
	}
}

// servidorQueCambia finge un llama.cpp que sirve un modelo
// hasta que se le ordena servir otro: el cerebro que nace
// tarde o se corrige en caliente.
func servidorQueCambia(t *testing.T, primero, despues string) (*httptest.Server, func()) {
	t.Helper()
	var actual atomic.Value
	actual.Store(primero)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"data":[{"id":%q}]}`, actual.Load().(string))
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"respuesta del bueno"}}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s, func() { actual.Store(despues) }
}

// El veredicto negativo caduca: un extremo cotejado cuando
// servía otro modelo no queda condenado de por vida;
// pasado el plazo se le pregunta otra vez y, si ya sirve
// el declarado, piensa.
func TestVeredictoNegativoCaduca(t *testing.T) {
	guardado := reintentoIdentidad
	reintentoIdentidad = 20 * time.Millisecond
	defer func() { reintentoIdentidad = guardado }()

	cambiante, cambiar := servidorQueCambia(t,
		"/modelos/Qwen3-8B-Q4_K_M.gguf",
		"/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf")
	malo := servidorCerebro(t, "/modelos/llama-3.1-8b-Q4_K_M.gguf", true)
	cfg := &ConfigModelos{}
	cfg.Modelo.Nombre = "Qwen3-4B-Instruct-2507"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cfg.Cerebros.Principal = Extremo{Maquina: "cambiante", Extremo: cambiante.URL}
	cfg.Cerebros.Suplente = Extremo{Maquina: "malo", Extremo: malo.URL}
	cfg.ContextoTokens = 4096
	cliente := NuevoClienteQwen(cfg)
	pet := Peticion{Mensajes: []Mensaje{{Papel: "user", Contenido: "hola"}}}
	if _, err := cliente.Pensar(context.Background(), pet); err == nil {
		t.Fatal("con dos cerebros equivocados, Pensar debió fallar")
	}
	cambiar()
	time.Sleep(30 * time.Millisecond)
	resp, err := cliente.Pensar(context.Background(), pet)
	if err != nil {
		t.Fatalf("pasado el plazo, el veredicto negativo debió caducar: %v", err)
	}
	if resp.Extremo != "cambiante" {
		t.Fatalf("pensó con %q; el cambiante ya servía el declarado", resp.Extremo)
	}
}

// servidorQueFalla finge un llama.cpp con la identidad
// buena cuya respuesta falla una vez y luego acierta, y
// cuenta cuántas veces le preguntan la identidad.
func servidorQueFalla(t *testing.T, consultas *atomic.Int32) *httptest.Server {
	t.Helper()
	var fallos atomic.Int32
	fallos.Store(1)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, r *http.Request) {
		consultas.Add(1)
		fmt.Fprint(w, `{"data":[{"id":"/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf"}]}`)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		if fallos.Add(-1) >= 0 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error":"aún no"}`)
			return
		}
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"respuesta del bueno"}}],"usage":{"prompt_tokens":10,"completion_tokens":3}}`)
	})
	s := httptest.NewServer(mux)
	t.Cleanup(s.Close)
	return s
}

// El veredicto afirmativo se olvida cuando el cerebro
// deja de responder: al siguiente pensamiento se le
// vuelve a cotejar la identidad antes de fiarse de él.
func TestVeredictoSeOlvidaAlFallarLaRespuesta(t *testing.T) {
	var consultas atomic.Int32
	queFalla := servidorQueFalla(t, &consultas)
	malo := servidorCerebro(t, "/modelos/llama-3.1-8b-Q4_K_M.gguf", true)
	cfg := &ConfigModelos{}
	cfg.Modelo.Nombre = "Qwen3-4B-Instruct-2507"
	cfg.Modelo.Formato = "GGUF Q4_K_M"
	cfg.Cerebros.Principal = Extremo{Maquina: "quefalla", Extremo: queFalla.URL}
	cfg.Cerebros.Suplente = Extremo{Maquina: "malo", Extremo: malo.URL}
	cfg.ContextoTokens = 4096
	cliente := NuevoClienteQwen(cfg)
	pet := Peticion{Mensajes: []Mensaje{{Papel: "user", Contenido: "hola"}}}
	if _, err := cliente.Pensar(context.Background(), pet); err == nil {
		t.Fatal("con la respuesta fallando y el suplente equivocado, Pensar debió fallar")
	}
	if n := consultas.Load(); n != 1 {
		t.Fatalf("la identidad se consultó %d veces; se esperaba 1", n)
	}
	resp, err := cliente.Pensar(context.Background(), pet)
	if err != nil {
		t.Fatalf("el segundo pensamiento debió salir: %v", err)
	}
	if resp.Extremo != "quefalla" {
		t.Fatalf("pensó con %q; debió pensar el que ya respondía bien", resp.Extremo)
	}
	if n := consultas.Load(); n != 2 {
		t.Fatalf("tras el fallo la identidad debió recotejarse: %d consultas", n)
	}
}
