#!/usr/bin/env python3
# Parche B-05: la conmutación de cerebros valida la
# identidad del modelo servido.
#
# Antes, Pensar probaba el principal y luego el suplente sin
# preguntar a ninguno QUÉ modelo sirve: un extremo con otro
# modelo u otra cuantización habría pensado por la casa en
# silencio. Ahora, antes de pensar con un extremo, Igor le
# pregunta su modelo (GET /v1/models) y lo coteja contra el
# declarado en model-config.json:
#
# - modeloCoincide: el nombre declarado debe aparecer en el
#   servido (que llega como ruta del .gguf), y del formato
#   manda su última palabra: la cuantización (Q4_K_M).
# - Si el extremo rinde su contexto en /props y es MENOR
#   que el declarado, tampoco vale: la arena presupuesta
#   sobre el declarado. Si /props no rinde, no bloquea.
# - El veredicto se cachea por extremo (se pregunta una
#   vez, no en cada pensamiento) y Salud() exige la misma
#   validez: un cerebro con el modelo equivocado no está
#   sano para la casa.
#
# Uso: python3 parche_b05_identidad_cerebro.py [raiz]
# Base: 51f58b8 (dataset tras reinicio).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

NUEVOS = {
    "internal/brain/qwen_b05_test.go": '''package brain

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
''',
}

PARES = {
    "internal/brain/qwen.go": [
        (
            """	"strings"
	"time"
)""",
            """	"strings"
	"sync"
	"time"
)""",
        ),
        (
            """type ClienteQwen struct {
	cfg   *ConfigModelos
	http  *http.Client
	orden []Extremo
}""",
            """type ClienteQwen struct {
	cfg   *ConfigModelos
	http  *http.Client
	orden []Extremo

	// validados guarda el veredicto de identidad por extremo
	// (B-05): qué modelo sirve cada cerebro se pregunta una
	// vez, no en cada pensamiento.
	muVal     sync.Mutex
	validados map[string]bool
}""",
        ),
        (
            """	return &ClienteQwen{
		cfg:   cfg,
		http:  &http.Client{Timeout: 10 * time.Minute},
		orden: []Extremo{cfg.Cerebros.Principal, cfg.Cerebros.Suplente},
	}""",
            """	return &ClienteQwen{
		cfg:       cfg,
		http:      &http.Client{Timeout: 10 * time.Minute},
		orden:     []Extremo{cfg.Cerebros.Principal, cfg.Cerebros.Suplente},
		validados: map[string]bool{},
	}""",
        ),
        (
            """	var ultimoError error
	for _, ext := range c.orden {
		resp, err := c.pensarEn(ctx, ext, mensajes, maxTokens)""",
            """	var ultimoError error
	for _, ext := range c.orden {
		// La identidad del cerebro se coteja antes de pensar
		// con él (B-05): un extremo que sirve otro modelo no
		// es el cerebro de la casa, aunque responda.
		if !c.extremoValido(ctx, ext) {
			ultimoError = fmt.Errorf("cerebro %s: no sirve el modelo declarado (%s)", ext.Maquina, c.cfg.Modelo.Nombre)
			continue
		}
		resp, err := c.pensarEn(ctx, ext, mensajes, maxTokens)""",
        ),
        (
            """// Salud pregunta a cada extremo si está despierto (llama.cpp expone
// /health) y devuelve el primero que responda.""",
            """// Salud pregunta a cada extremo si está despierto (llama.cpp expone
// /health) y devuelve el primero que responda SIRVIENDO el
// modelo declarado (B-05): un cerebro despierto con otro
// modelo no está sano para la casa.""",
        ),
        (
            """		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return ext.Maquina, true
			}
		}""",
            """		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK && c.extremoValido(ctx, ext) {
				return ext.Maquina, true
			}
		}""",
        ),
        (
            """// Extremos devuelve el orden de preferencia configurado.
func (c *ClienteQwen) Extremos() []Extremo { return c.orden }""",
            """// Extremos devuelve el orden de preferencia configurado.
func (c *ClienteQwen) Extremos() []Extremo { return c.orden }

// respuestaModelos es lo que /v1/models de llama.cpp rinde:
// la identidad del modelo que el extremo está sirviendo.
type respuestaModelos struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

// modeloServido pregunta a un extremo qué modelo sirve.
func (c *ClienteQwen) modeloServido(ctx context.Context, ext Extremo) (string, error) {
	url := strings.TrimSuffix(ext.Extremo, "/") + "/v1/models"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var salida respuestaModelos
	if err := json.NewDecoder(resp.Body).Decode(&salida); err != nil {
		return "", err
	}
	if len(salida.Data) == 0 || salida.Data[0].ID == "" {
		return "", fmt.Errorf("el extremo no declara modelo")
	}
	return salida.Data[0].ID, nil
}

// respuestaProps es lo mínimo de /props de llama.cpp que el
// cotejo necesita: el contexto con el que el extremo sirve.
type respuestaProps struct {
	NCtx    int `json:"n_ctx"`
	Defecto struct {
		NCtx int `json:"n_ctx"`
	} `json:"default_generation_settings"`
}

// contextoServido lee el contexto del extremo de su /props.
// Devuelve 0 si no lo rinde: no saberlo no bloquea — el
// modelo y la cuantización son la puerta dura (B-05).
func (c *ClienteQwen) contextoServido(ctx context.Context, ext Extremo) int {
	url := strings.TrimSuffix(ext.Extremo, "/") + "/props"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0
	}
	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0
	}
	var props respuestaProps
	if err := json.NewDecoder(resp.Body).Decode(&props); err != nil {
		return 0
	}
	if props.Defecto.NCtx > 0 {
		return props.Defecto.NCtx
	}
	return props.NCtx
}

// extremoValido dice si un extremo puede pensar por la casa
// (B-05): sirve el modelo declarado — nombre y
// cuantización — y, si su /props lo rinde, con al menos el
// contexto declarado (la arena presupuesta sobre él). El
// veredicto se cachea por extremo.
func (c *ClienteQwen) extremoValido(ctx context.Context, ext Extremo) bool {
	c.muVal.Lock()
	if v, ok := c.validados[ext.Extremo]; ok {
		c.muVal.Unlock()
		return v
	}
	c.muVal.Unlock()

	valido := false
	if servido, err := c.modeloServido(ctx, ext); err == nil &&
		modeloCoincide(c.cfg.Modelo.Nombre, c.cfg.Modelo.Formato, servido) {
		valido = true
		if c.cfg.ContextoTokens > 0 {
			if n := c.contextoServido(ctx, ext); n > 0 && n < c.cfg.ContextoTokens {
				valido = false
			}
		}
	}
	c.muVal.Lock()
	c.validados[ext.Extremo] = valido
	c.muVal.Unlock()
	return valido
}

// modeloCoincide coteja el modelo servido contra el
// declarado (B-05): el servido llega como ruta del .gguf
// («/modelos/Qwen3-4B-Instruct-2507-Q4_K_M.gguf») y el
// declarado como nombre («Qwen3-4B-Instruct-2507») y
// formato («GGUF Q4_K_M»). La comparación ignora signos y
// mayúsculas: el nombre declarado debe aparecer en el
// servido, y del formato manda su última palabra — la
// cuantización.
func modeloCoincide(nombre, formato, servido string) bool {
	s := normalizarNombre(servido)
	if nombre != "" && !strings.Contains(s, normalizarNombre(nombre)) {
		return false
	}
	if campos := strings.Fields(formato); len(campos) > 0 {
		cuantizacion := campos[len(campos)-1]
		if !strings.Contains(s, normalizarNombre(cuantizacion)) {
			return false
		}
	}
	return true
}

// normalizarNombre deja un nombre en minúsculas y solo con
// letras y dígitos: «Qwen3-4B» y «qwen3 4b» se cotejan como
// la misma cosa.
func normalizarNombre(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}""",
        ),
    ],
}

fallos = 0
for rel, contenido in NUEVOS.items():
    p = RAIZ / rel
    if p.exists():
        actual = p.read_bytes().decode("utf-8").replace("\r\n", "\n")
        if actual != contenido:
            print(f"FALLO {rel}: ya existe con otro contenido; no se toca.")
            fallos += 1
        else:
            print(f"OK {rel}: ya existía idéntico")
        continue
    p.parent.mkdir(parents=True, exist_ok=True)
    p.write_bytes(contenido.encode("utf-8"))
    print(f"OK {rel}: archivo nuevo")

for rel, pares in PARES.items():
    p = RAIZ / rel
    datos = p.read_bytes()
    crlf = b"\r\n" in datos
    texto = datos.decode("utf-8").replace("\r\n", "\n")
    for viejo, nuevo in pares:
        n = texto.count(viejo)
        if n != 1:
            print(f"FALLO {rel}: ancla encontrada {n} veces:\n---\n{viejo[:160]}...\n---")
            fallos += 1
            continue
        texto = texto.replace(viejo, nuevo, 1)
    if crlf:
        texto = texto.replace("\n", "\r\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK {rel}: {len(pares)} pares")

if fallos:
    print(f"\n{fallos} fallos: revisa antes de compilar.")
    sys.exit(1)
print("\nParche aplicado. Compila y corre la suite antes de commitear.")
