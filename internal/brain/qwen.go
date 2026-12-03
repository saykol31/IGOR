// Qwen servido por llama.cpp: carga del modelo y del adaptador.
package brain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Extremo es un cerebro Qwen servido por llama.cpp en una máquina.
type Extremo struct {
	Maquina string `json:"maquina"`
	Extremo string `json:"extremo"`
	Papel   string `json:"papel"`
}

// ConfigModelos refleja models/model-config.json: el mismo modelo
// en las dos cajas, la elección por configuración, nunca por código.
type ConfigModelos struct {
	Modelo struct {
		Nombre  string `json:"nombre"`
		Formato string `json:"formato"`
	} `json:"modelo"`
	Cerebros struct {
		Principal Extremo `json:"principal"`
		Suplente  Extremo `json:"suplente"`
	} `json:"cerebros"`
	// AdaptadorLoRA es la declaración del adaptador de la
	// casa (M-03): la carpeta donde vive y su nota. Igor la
	// lee y la resuelve en cada arranque; quien lo aplica al
	// servir es llama.cpp, que lo carga al arrancar con
	// --lora — Igor no sirve el modelo, pregunta.
	AdaptadorLoRA struct {
		Ruta string `json:"ruta"`
		Nota string `json:"nota"`
	} `json:"adaptador_lora"`
	// AdaptadorArchivo es el .gguf hallado en la carpeta
	// declarada al cargar la configuración; vacío si la casa
	// aún no tiene un adaptador entrenado que aplicar.
	AdaptadorArchivo string `json:"-"`
	ContextoTokens   int    `json:"contexto_tokens"`
	KVCache          string `json:"kv_cache"`
}

// CargarConfigModelos lee models/model-config.json del directorio de Igor.
func CargarConfigModelos(dirBase string) (*ConfigModelos, error) {
	crudo, err := os.ReadFile(filepath.Join(dirBase, "models", "model-config.json"))
	if err != nil {
		return nil, fmt.Errorf("leer model-config.json: %w", err)
	}
	var cfg ConfigModelos
	if err := json.Unmarshal(crudo, &cfg); err != nil {
		return nil, fmt.Errorf("interpretar model-config.json: %w", err)
	}
	// La declaración del adaptador se resuelve aquí (M-03): la
	// carpeta declarada se mira en cada arranque y el primer
	// .gguf que guarde es el adaptador de la casa. Sin archivo
	// no hay adaptador que aplicar — y el arranque lo dice.
	if cfg.AdaptadorLoRA.Ruta != "" {
		entradas, _ := os.ReadDir(filepath.Join(dirBase, cfg.AdaptadorLoRA.Ruta))
		for _, e := range entradas {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".gguf") {
				cfg.AdaptadorArchivo = e.Name()
				break
			}
		}
	}
	return &cfg, nil
}

// ClienteQwen habla con llama.cpp por su API compatible con OpenAI.
// Prueba el cerebro principal y, si no responde, el suplente:
// el polígono de Willis de la casa.
type ClienteQwen struct {
	cfg   *ConfigModelos
	http  *http.Client
	orden []Extremo
}

// NuevoClienteQwen crea el cliente con su orden de preferencia.
func NuevoClienteQwen(cfg *ConfigModelos) *ClienteQwen {
	return &ClienteQwen{
		cfg:   cfg,
		http:  &http.Client{Timeout: 10 * time.Minute},
		orden: []Extremo{cfg.Cerebros.Principal, cfg.Cerebros.Suplente},
	}
}

// Adaptador devuelve el nombre del adaptador LoRA resuelto
// de la configuración (M-03), o "" si la casa aún no tiene
// uno entrenado.
func (c *ClienteQwen) Adaptador() string { return c.cfg.AdaptadorArchivo }

// cuerpos de la API de llama.cpp (compatible con OpenAI)

type peticionChat struct {
	Mensajes    []Mensaje `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperatura float64   `json:"temperature"`
}

type respuestaChat struct {
	Choices []struct {
		Message Mensaje `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
	} `json:"usage"`
}

// Pensar pide la respuesta al primer extremo que conteste.
func (c *ClienteQwen) Pensar(ctx context.Context, p Peticion) (Respuesta, error) {
	mensajes := make([]Mensaje, 0, len(p.Mensajes)+1)
	if p.Sistema != "" {
		mensajes = append(mensajes, Mensaje{Papel: "system", Contenido: p.Sistema})
	}
	mensajes = append(mensajes, p.Mensajes...)
	maxTokens := p.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 256 // la reserva de respuesta de la arena (R-7)
	}
	var ultimoError error
	for _, ext := range c.orden {
		resp, err := c.pensarEn(ctx, ext, mensajes, maxTokens)
		if err == nil {
			return resp, nil
		}
		ultimoError = err
	}
	return Respuesta{}, fmt.Errorf("ningún cerebro respondió: %w", ultimoError)
}

func (c *ClienteQwen) pensarEn(ctx context.Context, ext Extremo, mensajes []Mensaje, maxTokens int) (Respuesta, error) {
	cuerpo, err := json.Marshal(peticionChat{Mensajes: mensajes, MaxTokens: maxTokens, Temperatura: 0.2})
	if err != nil {
		return Respuesta{}, err
	}
	url := strings.TrimSuffix(ext.Extremo, "/") + "/v1/chat/completions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(cuerpo))
	if err != nil {
		return Respuesta{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return Respuesta{}, fmt.Errorf("cerebro %s: %w", ext.Maquina, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return Respuesta{}, fmt.Errorf("cerebro %s: HTTP %d: %s", ext.Maquina, resp.StatusCode, strings.TrimSpace(string(b)))
	}
	var salida respuestaChat
	if err := json.NewDecoder(resp.Body).Decode(&salida); err != nil {
		return Respuesta{}, fmt.Errorf("cerebro %s: respuesta ilegible: %w", ext.Maquina, err)
	}
	if len(salida.Choices) == 0 {
		return Respuesta{}, fmt.Errorf("cerebro %s: respuesta vacía", ext.Maquina)
	}
	// La muestra real calibra el estimador de la ventana
	// (B-02): los caracteres enviados contra los tokens que
	// el servidor contó de verdad en esta misma petición.
	if salida.Usage.PromptTokens > 0 {
		caracteres := 0
		for _, m := range mensajes {
			caracteres += len([]rune(m.Contenido))
		}
		CalibrarTokens(caracteres, salida.Usage.PromptTokens)
	}
	return Respuesta{
		Texto:         salida.Choices[0].Message.Contenido,
		Extremo:       ext.Maquina,
		TokensEntrada: salida.Usage.PromptTokens,
		TokensSalida:  salida.Usage.CompletionTokens,
	}, nil
}

// Salud pregunta a cada extremo si está despierto (llama.cpp expone
// /health) y devuelve el primero que responda.
func (c *ClienteQwen) Salud(ctx context.Context) (string, bool) {
	for _, ext := range c.orden {
		url := strings.TrimSuffix(ext.Extremo, "/") + "/health"
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			continue
		}
		cliente := &http.Client{Timeout: 5 * time.Second}
		resp, err := cliente.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return ext.Maquina, true
			}
		}
	}
	return "", false
}

// Extremos devuelve el orden de preferencia configurado.
func (c *ClienteQwen) Extremos() []Extremo { return c.orden }
