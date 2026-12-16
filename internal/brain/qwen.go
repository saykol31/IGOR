// Qwen servido por llama.cpp: carga del modelo y del adaptador.
package brain

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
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
		// Archivo declara el .gguf exacto en producción
		// dentro de Ruta. La carpeta puede guardar las
		// reversas junto a él: sin esta declaración, dos
		// .gguf son ambiguos y no se adivina (bajas
		// familia 4; despliegue 2026-12-15).
		Archivo string `json:"archivo"`
		Nota    string `json:"nota"`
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
	if err := cfg.validar(dirBase); err != nil {
		return nil, err
	}
	// La declaración del adaptador se resuelve aquí (M-03): la
	// carpeta declarada se mira en cada arranque y el primer
	// .gguf que guarde es el adaptador de la casa. Sin archivo
	// no hay adaptador que aplicar — y el arranque lo dice.
	if cfg.AdaptadorLoRA.Archivo != "" {
		// Declarado exacto: ese archivo y ningún otro,
		// aunque la carpeta guarde las reversas. Nombre
		// pelado .gguf, presente en la carpeta declarada;
		// si falta, error nombrado, nunca otro en su lugar.
		nombre := cfg.AdaptadorLoRA.Archivo
		if cfg.AdaptadorLoRA.Ruta == "" || nombre != filepath.Base(nombre) ||
			!strings.HasSuffix(nombre, ".gguf") {
			return nil, fmt.Errorf("model-config.json: archivo de adaptador ilegible %q", nombre)
		}
		carpeta := filepath.Join(dirBase, cfg.AdaptadorLoRA.Ruta)
		info, err := os.Stat(filepath.Join(carpeta, nombre))
		if err != nil || info.IsDir() {
			return nil, fmt.Errorf("model-config.json: adaptador declarado %q no está en %q", nombre, cfg.AdaptadorLoRA.Ruta)
		}
		// Un enlace dentro de la carpeta que apunta fuera
		// también escapa, como en validar con la ruta.
		if real, err := filepath.EvalSymlinks(filepath.Join(carpeta, nombre)); err == nil {
			if carpetaReal, err := filepath.EvalSymlinks(carpeta); err == nil {
				if rel, err := filepath.Rel(carpetaReal, real); err != nil ||
					rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					return nil, fmt.Errorf("model-config.json: adaptador declarado %q escapa de %q", nombre, cfg.AdaptadorLoRA.Ruta)
				}
			}
		}
		cfg.AdaptadorArchivo = nombre
	} else if cfg.AdaptadorLoRA.Ruta != "" {
		// El error de lectura se declara y dos .gguf son
		// ambiguos: no se toma el primero alfabético en
		// silencio (bajas familia 4).
		entradas, err := os.ReadDir(filepath.Join(dirBase, cfg.AdaptadorLoRA.Ruta))
		if err != nil {
			return nil, fmt.Errorf("leer carpeta del adaptador: %w", err)
		}
		for _, e := range entradas {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".gguf") {
				if cfg.AdaptadorArchivo != "" {
					return nil, fmt.Errorf("model-config.json: dos adaptadores .gguf en %q (%s y %s); deja uno",
						cfg.AdaptadorLoRA.Ruta, cfg.AdaptadorArchivo, e.Name())
				}
				cfg.AdaptadorArchivo = e.Name()
			}
		}
	}
	return &cfg, nil
}

// validar exige lo mínimo para que haya cerebro que
// cotejar (medias repasada 2026-12-15): nombre declarado,
// extremo principal que sea URL http(s) con host, contexto
// positivo y adaptador dentro de la casa — una ruta con
// «../» o absoluta no sale a buscar .gguf fuera. El
// suplente de plantilla («<nodo>») no invalida la casa:
// simplemente no entra en el orden (ver NuevoClienteQwen).
func (cfg *ConfigModelos) validar(dirBase string) error {
	if strings.TrimSpace(cfg.Modelo.Nombre) == "" {
		return fmt.Errorf("model-config.json: el modelo no declara nombre")
	}
	if !extremoValidoURL(cfg.Cerebros.Principal.Extremo) {
		return fmt.Errorf("model-config.json: extremo principal ilegible %q",
			cfg.Cerebros.Principal.Extremo)
	}
	if cfg.ContextoTokens <= 0 {
		return fmt.Errorf("model-config.json: contexto_tokens debe ser positivo")
	}
	if ruta := cfg.AdaptadorLoRA.Ruta; ruta != "" {
		if filepath.IsAbs(ruta) {
			return fmt.Errorf("model-config.json: la ruta del adaptador debe ser relativa a la casa")
		}
		base, err := filepath.Abs(dirBase)
		if err != nil {
			return err
		}
		destino, err := filepath.Abs(filepath.Join(base, ruta))
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(base, destino)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("model-config.json: la ruta del adaptador escapa de la casa: %q", ruta)
		}
		// Un enlace dentro de la casa que apunta fuera
		// también escapa: si el destino existe, se resuelve.
		if real, err := filepath.EvalSymlinks(destino); err == nil {
			if baseReal, err := filepath.EvalSymlinks(base); err == nil {
				if rel, err := filepath.Rel(baseReal, real); err != nil ||
					rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
					return fmt.Errorf("model-config.json: la ruta del adaptador escapa de la casa: %q", ruta)
				}
			}
		}
	}
	return nil
}

// extremoValidoURL dice si el extremo es una URL http(s)
// con host al que se puede preguntar.
func extremoValidoURL(extremo string) bool {
	u, err := url.Parse(strings.TrimSpace(extremo))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	// Sin userinfo, query ni fragmento: el extremo es una
	// base, no una URL con secretos o parámetros pegados.
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	if puerto := u.Port(); puerto != "" {
		n, err := strconv.Atoi(puerto)
		if err != nil || n < 1 || n > 65535 {
			return false
		}
	}
	// El host se valida por etiquetas: url.Parse acepta
	// una plantilla como «<nodo>.<tailnet>.ts.net» y eso
	// no es un extremo preguntable.
	host := u.Hostname()
	if host == "" {
		return false
	}
	if net.ParseIP(host) != nil {
		return true // IPv4 o IPv6 literal: host válido
	}
	for _, etiqueta := range strings.Split(host, ".") {
		if etiqueta == "" || strings.HasPrefix(etiqueta, "-") || strings.HasSuffix(etiqueta, "-") {
			return false
		}
		for _, r := range etiqueta {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
				return false
			}
		}
	}
	return true
}

// ClienteQwen habla con llama.cpp por su API compatible con OpenAI.
// Prueba el cerebro principal y, si no responde, el suplente:
// el polígono de Willis de la casa.
type ClienteQwen struct {
	cfg   *ConfigModelos
	http  *http.Client
	orden []Extremo

	// validados guarda el veredicto de identidad por extremo
	// (B-05): qué modelo sirve cada cerebro no se pregunta en
	// cada pensamiento, pero ningún veredicto es eterno —
	// afirmativo y negativo caducan (ver reintentoIdentidad):
	// un extremo cotejado cuando aún no había nacido no queda
	// condenado de por vida, y un modelo cambiado bajo la
	// misma URL se re-coteja al caducar (alta 18).
	muVal     sync.Mutex
	validados map[string]veredictoIdentidad
	enVuelo   map[string]chan struct{} // cotejos en curso, sin cerrojo en la red
}

// veredictoIdentidad es el cotejo B-05 de un extremo y
// el instante en que se hizo.
type veredictoIdentidad struct {
	valido   bool
	instante time.Time
}

// reintentoIdentidad es la caducidad de todo veredicto de
// identidad, afirmativo o negativo. Es variable y no
// constante para que las pruebas puedan acortarla sin
// dormir un minuto.
var reintentoIdentidad = time.Minute

// NuevoClienteQwen crea el cliente con su orden de preferencia.
func NuevoClienteQwen(cfg *ConfigModelos) *ClienteQwen {
	if cfg == nil {
		cfg = &ConfigModelos{}
	}
	var orden []Extremo
	if extremoValidoURL(cfg.Cerebros.Principal.Extremo) {
		orden = append(orden, cfg.Cerebros.Principal)
	}
	// El suplente solo entra si su extremo es preguntable:
	// una plantilla sin rellenar no es un cerebro de
	// respaldo, y fingirlo retrasa cada pensamiento.
	if extremoValidoURL(cfg.Cerebros.Suplente.Extremo) {
		orden = append(orden, cfg.Cerebros.Suplente)
	}
	return &ClienteQwen{
		cfg:       cfg,
		http:      &http.Client{Timeout: 10 * time.Minute},
		orden:     orden,
		validados: map[string]veredictoIdentidad{},
		enVuelo:   map[string]chan struct{}{},
	}
}

// Adaptador devuelve el nombre del adaptador LoRA resuelto
// de la configuración (M-03), o "" si la casa aún no tiene
// uno entrenado.
func (c *ClienteQwen) Adaptador() string {
	if c.cfg == nil {
		return ""
	}
	return c.cfg.AdaptadorArchivo
}

// cuerpos de la API de llama.cpp (compatible con OpenAI)

type peticionChat struct {
	Mensajes    []Mensaje `json:"messages"`
	MaxTokens   int       `json:"max_tokens"`
	Temperatura float64   `json:"temperature"`
}

type respuestaChat struct {
	Choices []struct {
		Message      Mensaje `json:"message"`
		FinishReason string  `json:"finish_reason"`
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
	// Solo user/assistant viajan como historia: un system o
	// tool en los mensajes no se convierte en segundo system
	// (bajas familia 4).
	for _, m := range p.Mensajes {
		if m.Papel == "user" || m.Papel == "assistant" {
			mensajes = append(mensajes, m)
		}
	}
	maxTokens := p.MaxTokens
	if maxTokens <= 0 {
		maxTokens = 256 // la reserva de respuesta de la arena (R-7)
	}
	var ultimoError error
	for _, ext := range c.orden {
		// La identidad del cerebro se coteja antes de pensar
		// con él (B-05): un extremo que sirve otro modelo no
		// es el cerebro de la casa, aunque responda.
		if !c.extremoValido(ctx, ext) {
			ultimoError = fmt.Errorf("cerebro %s: no sirve el modelo declarado (%s)", ext.Maquina, c.cfg.Modelo.Nombre)
			continue
		}
		resp, err := c.pensarEn(ctx, ext, mensajes, maxTokens)
		if err == nil {
			return resp, nil
		}
		// El que dejó de responder pierde la confianza
		// guardada: antes del próximo pensamiento se le
		// vuelve a cotejar la identidad (B-05).
		c.invalidarVeredicto(ext)
		ultimoError = err
	}
	if ultimoError == nil {
		return Respuesta{}, fmt.Errorf("ningún cerebro configurado")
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
	// Una respuesta cortada por el techo (finish_reason
	// «length») no se rinde como completa: es error, y
	// Pensar prueba el otro cerebro (medias repasada
	// 2026-12-15).
	if fr := salida.Choices[0].FinishReason; fr != "" && fr != "stop" {
		return Respuesta{}, fmt.Errorf("cerebro %s: respuesta truncada (%s)", ext.Maquina, fr)
	}
	if strings.TrimSpace(salida.Choices[0].Message.Contenido) == "" {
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
// /health) y devuelve el primero que responda SIRVIENDO el
// modelo declarado (B-05): un cerebro despierto con otro
// modelo no está sano para la casa.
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
			if resp.StatusCode == http.StatusOK && c.extremoValido(ctx, ext) {
				return ext.Maquina, true
			}
		}
	}
	return "", false
}

// Extremos devuelve el orden de preferencia configurado.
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
// veredicto se cachea por extremo hasta que caduca su
// plazo, sea afirmativo o negativo — un cerebro que nace
// tarde, que servía otro modelo y se corrigió, o que servía
// el declarado y lo cambiaron bajo la misma URL, merece que
// se le pregunte otra vez (alta 18 de la repasada).
func (c *ClienteQwen) extremoValido(ctx context.Context, ext Extremo) bool {
	for {
		c.muVal.Lock()
		if v, ok := c.validados[ext.Extremo]; ok &&
			time.Since(v.instante) < reintentoIdentidad {
			c.muVal.Unlock()
			return v.valido
		}
		if c.enVuelo == nil {
			c.enVuelo = map[string]chan struct{}{}
		}
		if espera, volando := c.enVuelo[ext.Extremo]; volando {
			// Otro coteja: se espera sin sostener el cerrojo.
			c.muVal.Unlock()
			select {
			case <-espera:
				continue
			case <-ctx.Done():
				return false
			}
		}
		hecho := make(chan struct{})
		c.enVuelo[ext.Extremo] = hecho
		c.muVal.Unlock()

		// El cerrojo NO se sostiene durante la red (bajas
		// familia 4): invalidar y otros extremos siguen
		// vivos mientras este coteja. La cancelación de
		// quien llegó primero no envenena el veredicto de
		// los demás: el cotejo corre desacoplado, con su
		// propio plazo.
		ctxCotejo, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 15*time.Second)
		valido := false
		if servido, err := c.modeloServido(ctxCotejo, ext); err == nil &&
			modeloCoincide(c.cfg.Modelo.Nombre, c.cfg.Modelo.Formato, servido) {
			valido = true
			if c.cfg.ContextoTokens > 0 {
				if n := c.contextoServido(ctxCotejo, ext); n > 0 && n < c.cfg.ContextoTokens {
					valido = false
				}
			}
		}
		cancelar()
		c.muVal.Lock()
		if c.validados == nil {
			c.validados = map[string]veredictoIdentidad{}
		}
		c.validados[ext.Extremo] = veredictoIdentidad{valido: valido, instante: time.Now()}
		delete(c.enVuelo, ext.Extremo)
		close(hecho)
		c.muVal.Unlock()
		return valido
	}
}

// invalidarVeredicto olvida el cotejo de un extremo: el
// que dejó de responder pierde la confianza guardada y se
// le vuelve a cotejar antes del próximo pensamiento.
func (c *ClienteQwen) invalidarVeredicto(ext Extremo) {
	c.muVal.Lock()
	delete(c.validados, ext.Extremo)
	c.muVal.Unlock()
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
	// Sin nombre ni formato declarados no hay identidad que
	// cotejar: config vacía no acepta cualquier modelo.
	if strings.TrimSpace(nombre) == "" && strings.TrimSpace(formato) == "" {
		return false
	}
	servidos := tokensNombre(servido)
	if nombre != "" && !contieneSecuencia(servidos, tokensNombre(nombre)) {
		return false
	}
	if campos := strings.Fields(formato); len(campos) > 0 {
		cuantizacion := campos[len(campos)-1]
		if !contieneSecuencia(servidos, tokensNombre(cuantizacion)) {
			return false
		}
	}
	return true
}

// tokensNombre parte un nombre en tokens alfanuméricos en
// minúsculas: «Qwen3-4B» es [qwen3 4b] y «Qwen340B» es
// [qwen340b], otro modelo aunque comparta subcadena.
func tokensNombre(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
}

// contieneSecuencia dice si la secuencia buscada aparece
// contigua y por tokens enteros en la servida.
func contieneSecuencia(servidos, buscados []string) bool {
	if len(buscados) == 0 || len(buscados) > len(servidos) {
		return false
	}
	for i := 0; i+len(buscados) <= len(servidos); i++ {
		igual := true
		for j, b := range buscados {
			if servidos[i+j] != b {
				igual = false
				break
			}
		}
		if igual {
			return true
		}
	}
	return false
}
