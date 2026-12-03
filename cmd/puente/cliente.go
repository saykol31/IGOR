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
	"time"
)

type cliente struct {
	base   string
	http   *http.Client
	ultimo int // id correlativo del JSON-RPC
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
	resp, err := c.http.Post(c.base+ruta, "application/json", bytes.NewReader(b))
	if err != nil {
		return salida, err
	}
	defer resp.Body.Close()
	crudo, err := io.ReadAll(resp.Body)
	if err != nil {
		return salida, err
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
	tope := time.Now().Add(plazo)
	for {
		resp, err := c.http.Get(c.base + "/health")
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
	c.ultimo++
	b, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      c.ultimo,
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
	crudo, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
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
