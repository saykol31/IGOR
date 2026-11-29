// Estado de Jellyfin.
package services

import (
	"context"
	"net/http"
	"strings"
	"time"

	"igor/internal/contrato"
)

// EstadoJellyfin consulta el /health de Jellyfin: responde
// "Healthy" sin credenciales y es la señal que el panel usa.
func EstadoJellyfin(ctx context.Context, baseURL string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "jellyfin", Estado: "desconocido"}
	if baseURL == "" {
		s.Detalle = "sin dirección configurada"
		return s
	}
	url := strings.TrimSuffix(baseURL, "/") + "/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		s.Detalle = err.Error()
		return s
	}
	cliente := &http.Client{Timeout: 5 * time.Second}
	resp, err := cliente.Do(req)
	if err != nil {
		s.Estado = "caido"
		s.Detalle = "no responde"
		return s
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		s.Estado = "activo"
	} else {
		s.Estado = "caido"
		s.Detalle = resp.Status
	}
	return s
}
