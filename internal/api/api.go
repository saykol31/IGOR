// La puerta de Igor: el único punto de entrada desde el túnel.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"time"

	"igor/internal/communication"
	"igor/internal/core"
)

// Servidor es la API HTTP de Igor: escucha solo donde la
// configuración manda (127.0.0.1 por defecto) y al teléfono se
// llega por la tailnet. Es el paso 3 del flujo: recibe y
// autentica; pensar es del coordinador.
type Servidor struct {
	igor      *core.Igor
	enrutador *communication.Enrutador
	difusor   *communication.Difusor
	http      *http.Server
}

// NuevoServidor crea la API sobre un Igor ya en pie.
func NuevoServidor(ig *core.Igor, enrutador *communication.Enrutador, difusor *communication.Difusor) *Servidor {
	s := &Servidor{igor: ig, enrutador: enrutador, difusor: difusor}
	// Plazos del servidor (medias repasada): cabecera,
	// lectura e inactividad acotados, para que una conexión
	// muda no se quede colgada. WriteTimeout queda a cero a
	// propósito: una petición que piensa o un procesado
	// tardan lo que tardan y su respuesta no debe morir por
	// plazo; el WebSocket, tras el secuestro, pone su propio
	// plazo de escritura por trama y de lectura por mensaje.
	s.http = &http.Server{
		Addr:              ig.Cfg.Servidor.Escucha,
		Handler:           s.rutas(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	return s
}

// Escuchar sirve hasta que el contexto se cancela.
func (s *Servidor) Escuchar(ctx context.Context) error {
	ln, err := net.Listen("tcp", s.http.Addr)
	if err != nil {
		return fmt.Errorf("escuchar en %s: %w", s.http.Addr, err)
	}
	s.igor.Log.Info("la API escucha en %s", s.http.Addr)
	go func() {
		<-ctx.Done()
		_ = s.http.Close()
	}()
	if err := s.http.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

// escribirJSON responde con un cuerpo JSON.
func escribirJSON(w http.ResponseWriter, estado int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	_ = json.NewEncoder(w).Encode(v)
}

// escribirError responde con un error JSON uniforme.
func escribirError(w http.ResponseWriter, estado int, mensaje string) {
	escribirJSON(w, estado, map[string]string{"error": mensaje})
}

// decodificar lee un cuerpo JSON con tope de tamaño. Estricto
// con campos desconocidos: es entrada externa y un campo que
// no se conoce es un error del cliente, no compatibilidad
// (esa es de los partes del recolector, ver leerParte).
func decodificar(r *http.Request, v any) error {
	defer r.Body.Close()
	crudo, err := io.ReadAll(io.LimitReader(r.Body, (1<<20)+1))
	if err != nil {
		return err
	}
	if len(crudo) > 1<<20 {
		return fmt.Errorf("cuerpo demasiado largo")
	}
	dec := json.NewDecoder(strings.NewReader(string(crudo)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	// Basura tras el cierre: dec.More() no ve un «]» o «}»
	// suelto (los toma por cierre de un contenedor); una
	// segunda decodificación debe dar EOF y nada más
	// (bajas familia 3, 2026-12-15).
	var extra json.RawMessage
	if err := dec.Decode(&extra); err != io.EOF {
		return fmt.Errorf("JSON extra tras el cuerpo")
	}
	return nil
}
