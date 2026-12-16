// Estado de Jellyfin.
package services

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/utilidades"
)

// EstadoJellyfin consulta el /health de Jellyfin: responde
// "Healthy" sin credenciales y es la señal que el panel usa.
func EstadoJellyfin(ctx context.Context, baseURL string) contrato.Servicio {
	s := contrato.Servicio{Nombre: "jellyfin", Estado: "desconocido"}
	if baseURL == "" {
		s.Detalle = "sin dirección configurada"
		return s
	}
	direccion, err := utilidades.UnirURLBase(baseURL, "/health")
	if err != nil {
		s.Detalle = err.Error()
		return s
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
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
	cuerpo, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	switch {
	case resp.StatusCode == http.StatusOK && strings.TrimSpace(string(cuerpo)) == "Healthy":
		s.Estado = "activo"
	case resp.StatusCode == http.StatusOK:
		// Cualquier 200 no es Jellyfin (bajas familia 6): un
		// portal cautivo u otro servicio en ese puerto también
		// responde 200. Sin el «Healthy» de su /health, el
		// estado se declara desconocido, no activo.
		s.Detalle = "respondió 200 sin «Healthy»"
		if muestra := strings.Join(strings.Fields(string(cuerpo)), " "); muestra != "" {
			if runas := []rune(muestra); len(runas) > 60 {
				muestra = string(runas[:60]) + "…"
			}
			s.Detalle += ": " + muestra
		}
	default:
		s.Estado = "caido"
		s.Detalle = resp.Status
	}
	return s
}
