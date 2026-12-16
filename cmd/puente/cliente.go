// El cliente HTTP del puente: las llamadas a la API de status-backend.
//
// status-backend expone las funciones de status-go como POST JSON bajo
// /statusgo/ y el resto de servicios por JSON-RPC en /statusgo/CallRPC.
// Los errores de la API HTTP son cadenas; los de JSON-RPC son objetos
// {code, message}. Cada formato se lee en su sitio.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"igor/internal/utilidades"
)

// techoCuerpoPuente acota lo que el puente lee de
// status-backend: el mismo techo que un marco de señales
// (topeMarco), muy por encima de cuentas, configuración y
// resultados RPC de la casa. Sin techo, un servidor local
// desbocado metía la respuesta entera en memoria (bajas
// familia 8).
const techoCuerpoPuente = 32 << 20

// leerCuerpoConTecho lee el cuerpo hasta el techo y dice si
// lo pasó: quien llama decide si el exceso es el error o si
// manda el estado HTTP.
func leerCuerpoConTecho(cuerpo io.Reader) (crudo []byte, excedido bool, err error) {
	crudo, err = io.ReadAll(io.LimitReader(cuerpo, techoCuerpoPuente+1))
	if err != nil {
		return nil, false, err
	}
	return crudo, len(crudo) > techoCuerpoPuente, nil
}

type cliente struct {
	base   string
	http   *http.Client
	ultimo atomic.Int64 // id correlativo del JSON-RPC, sin carrera entre llamadas
}

func nuevoCliente(base string) *cliente {
	return &cliente{base: base, http: &http.Client{Timeout: 30 * time.Second}}
}

// respuestaAPI es la forma común de los POST /statusgo/*.
type respuestaAPI struct {
	Error    string   `json:"error"`
	Accounts []cuenta `json:"accounts"`
}

func (c *cliente) post(ruta string, cuerpo any) (respuestaAPI, error) {
	var salida respuestaAPI
	b, err := json.Marshal(cuerpo)
	if err != nil {
		return salida, err
	}
	direccion, err := utilidades.UnirURLBase(c.base, ruta)
	if err != nil {
		return salida, err
	}
	resp, err := c.http.Post(direccion, "application/json", bytes.NewReader(b))
	if err != nil {
		return salida, err
	}
	defer resp.Body.Close()
	crudo, excedido, err := leerCuerpoConTecho(resp.Body)
	if err != nil {
		return salida, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		// Un 500 con {} no es éxito: el estado HTTP manda
		// (medias repasada 2026-12-15).
		return salida, fmt.Errorf("%s: HTTP %d: %s", ruta, resp.StatusCode, recortar(string(crudo)))
	}
	if excedido {
		return salida, fmt.Errorf("%s: respuesta pasa el techo de %d bytes", ruta, techoCuerpoPuente)
	}
	if err := json.Unmarshal(crudo, &salida); err != nil {
		return salida, fmt.Errorf("%s devolvió algo ilegible (%s): %w", ruta, resp.Status, err)
	}
	if salida.Error != "" {
		return salida, fmt.Errorf("%s: %s", ruta, salida.Error)
	}
	return salida, nil
}

// esperarSalud aguanta hasta que GET /health responde 200 o vence el plazo.
func (c *cliente) esperarSalud(plazo time.Duration) error {
	direccion, err := utilidades.UnirURLBase(c.base, "/health")
	if err != nil {
		return err
	}
	tope := time.Now().Add(plazo)
	for {
		resp, err := c.http.Get(direccion)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		if time.Now().After(tope) {
			return fmt.Errorf("status-backend no respondió /health en %s", plazo)
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// inicializar abre la aplicación sobre el directorio de datos y devuelve
// las cuentas que ya viven en él (vacío = instalación nueva).
func (c *cliente) inicializar(datos string) ([]cuenta, error) {
	r, err := c.post("/statusgo/InitializeApplication", map[string]any{"dataDir": datos})
	if err != nil {
		return nil, err
	}
	return r.Accounts, nil
}

func (c *cliente) crearCuenta(datos, nombre, hash string) error {
	_, err := c.post("/statusgo/CreateAccountAndLogin", map[string]any{
		"rootDataDir":        datos,
		"displayName":        nombre,
		"password":           hash,
		"customizationColor": "primary",
	})
	return err
}

func (c *cliente) entrar(keyUID, hash string) error {
	_, err := c.post("/statusgo/LoginAccount", map[string]any{
		"keyUID":   keyUID,
		"password": hash,
	})
	return err
}

// llamarRPCResultado pasa por la puerta JSON-RPC (wakuext_* y demás
// servicios) y devuelve el resultado crudo para quien lo necesite.
func (c *cliente) llamarRPCResultado(metodo string, params []any) (json.RawMessage, error) {
	b, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      c.ultimo.Add(1),
		"method":  metodo,
		"params":  params,
	})
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Post(c.base+"/statusgo/CallRPC", "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	crudo, excedido, err := leerCuerpoConTecho(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("CallRPC %s: HTTP %d: %s", metodo, resp.StatusCode, recortar(string(crudo)))
	}
	if excedido {
		return nil, fmt.Errorf("CallRPC %s: respuesta pasa el techo de %d bytes", metodo, techoCuerpoPuente)
	}
	var r struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(crudo, &r); err != nil {
		return nil, fmt.Errorf("CallRPC %s devolvió algo ilegible: %w", metodo, err)
	}
	if r.Error != nil {
		return nil, fmt.Errorf("CallRPC %s: [%d] %s", metodo, r.Error.Code, r.Error.Message)
	}
	return r.Result, nil
}

// llamarRPC es llamarRPCResultado sin quedarse con el resultado.
// El id es obligatorio: sin él las respuestas llegan vacías o rotas.
func (c *cliente) llamarRPC(metodo string, params []any) error {
	_, err := c.llamarRPCResultado(metodo, params)
	return err
}

// peticionCambiarFlota es el cuerpo de /statusgo/SwitchFleetV2
// (el SwitchFleet a secas está deprecado: el servidor devuelve 501).
type peticionCambiarFlota struct {
	Fleet      string `json:"fleet"`
	ConfigJSON string `json:"configJSON"`
}

// cambiarFlota pasa la cuenta a la flota nombrada; queda guardado.
// OJO: el backend guarda configJSON ENTERA como la configuración del
// nodo — pasarla vacía la deja a cero y el siguiente login no arranca
// (visto en campo: NetworkId y LogLevel en blanco). Por eso la única
// vía de entrada es aplicarFlota, que pasa la configuración vigente.
func (c *cliente) cambiarFlota(nombre, configJSON string) error {
	_, err := c.post("/statusgo/SwitchFleetV2", peticionCambiarFlota{Fleet: nombre, ConfigJSON: configJSON})
	return err
}

// configNodo lee la configuración del nodo guardada en la cuenta.
func (c *cliente) configNodo() (map[string]any, error) {
	b, err := json.Marshal(map[string]any{})
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Post(c.base+"/statusgo/GetNodeConfig", "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	crudo, excedido, err := leerCuerpoConTecho(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, fmt.Errorf("GetNodeConfig: HTTP %d: %s", resp.StatusCode, recortar(string(crudo)))
	}
	if excedido {
		return nil, fmt.Errorf("GetNodeConfig: respuesta pasa el techo de %d bytes", techoCuerpoPuente)
	}
	var cfg map[string]any
	if err := json.Unmarshal(crudo, &cfg); err != nil {
		return nil, fmt.Errorf("GetNodeConfig devolvió algo ilegible: %w", err)
	}
	if cfg == nil {
		// Un null no es una configuración vacía: seguir con el
		// mapa nil panicaba al escribir en él, y devolverlo
		// como vacío pisaría la guardada (bajas familia 9).
		return nil, fmt.Errorf("GetNodeConfig devolvió null, no una configuración")
	}
	if e, ok := cfg["error"].(string); ok && e != "" {
		return nil, fmt.Errorf("GetNodeConfig: %s", e)
	}
	return cfg, nil
}

// aplicarFlota deja la cuenta en la flota nombrada sin romper su
// configuración: lee la vigente, le cambia la flota y la devuelve
// entera por SwitchFleetV2. De paso repara los dos campos que un
// cambio sin configuración dejó a cero (NetworkId y LogLevel), que
// son los que la validación del nodo exige al arrancar.
func (c *cliente) aplicarFlota(nombre string) error {
	cfg, err := c.configNodo()
	if err != nil {
		return err
	}
	if id, ok := cfg["NetworkId"].(float64); !ok || id == 0 {
		cfg["NetworkId"] = 1
	}
	switch cfg["LogLevel"] {
	case "ERROR", "WARN", "INFO", "DEBUG", "TRACE":
	default:
		cfg["LogLevel"] = "INFO"
	}
	cluster, _ := cfg["ClusterConfig"].(map[string]any)
	if cluster == nil {
		cluster = map[string]any{}
		cfg["ClusterConfig"] = cluster
	}
	cluster["Fleet"] = nombre
	cluster["Enabled"] = true
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return c.cambiarFlota(nombre, string(b))
}

// repararConPlantilla sustituye la configuración guardada por la de
// una cuenta sana (la plantilla), ajustando su DataDir y su flota.
// Es la cura cuando la guardada quedó incompleta: la de una cuenta
// recién creada trae de fábrica todo lo que el arranque necesita
// (p. ej. WakuV2 activo, sin lo cual no hay mensajero).
func (c *cliente) repararConPlantilla(ruta, datos, nombre string) error {
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	var cfg map[string]any
	if err := json.Unmarshal(crudo, &cfg); err != nil {
		return fmt.Errorf("la plantilla no es un JSON legible: %w", err)
	}
	if cfg == nil {
		return fmt.Errorf("la plantilla es null, no una configuración")
	}
	cfg["DataDir"] = datos
	cluster, _ := cfg["ClusterConfig"].(map[string]any)
	if cluster == nil {
		cluster = map[string]any{}
		cfg["ClusterConfig"] = cluster
	}
	cluster["Fleet"] = nombre
	cluster["Enabled"] = true
	b, err := json.Marshal(cfg)
	if err != nil {
		return err
	}
	return c.cambiarFlota(nombre, string(b))
}

// recortar acota un cuerpo de error para el mensaje, a
// 200 runas sin partir la que cae en el borde: el corte
// por bytes dejaba media runa multibyte (bajas familia 3).
func recortar(s string) string {
	n := 0
	for i := range s {
		if n == 200 {
			return s[:i] + "…"
		}
		n++
	}
	return s
}
