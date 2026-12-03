package brain

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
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
		{"", "", "/modelos/lo-que-sea.gguf", true},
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
