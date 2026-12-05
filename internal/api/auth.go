// Autenticación de la petición (la del dispositivo la hace WireGuard).
package api

import (
	"context"
	"crypto/subtle"
	"net/http"
	"strings"

	"igor/internal/core"
	"igor/internal/memory"
)

// identidad es lo que la autenticación deja en la petición.
type identidad struct {
	Quien string
}

// claveDe extrae la llave presentada: cabecera X-Igor-Key o
// Authorization: Bearer.
func claveDe(r *http.Request) string {
	if k := r.Header.Get("X-Igor-Key"); k != "" {
		return k
	}
	if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
		return strings.TrimPrefix(a, "Bearer ")
	}
	return ""
}

// claveContexto es la llave del contexto donde autenticar guarda
// la identidad demostrada por la llave presentada.
type claveContexto struct{}

// identidadDe devuelve el quién demostrado en autenticar. La
// identidad nace de la credencial, nunca de una cabecera que el
// cliente declare; sin identidad demostrada, el quién es el
// sistema: el defecto jamás es el señor de la casa.
func identidadDe(r *http.Request) string {
	if id, ok := r.Context().Value(claveContexto{}).(identidad); ok && id.Quien != "" {
		return id.Quien
	}
	return core.QuienSistema
}

// quienAutenticado resuelve la llave presentada contra las
// credenciales por identidad: cada quién tiene la suya y la llave
// presentada dice quién llama. Sin coincidencia no hay identidad.
func (s *Servidor) quienAutenticado(dada string) (string, bool) {
	coincide := func(llave string) bool {
		return llave != "" && subtle.ConstantTimeCompare([]byte(dada), []byte(llave)) == 1
	}
	switch {
	case coincide(s.igor.Cfg.APIKeyEsequiel):
		return core.QuienEsequiel, true
	case coincide(s.igor.Cfg.APIKeyClaude):
		return core.QuienMuse, true
	}
	// Las llaves con nombre (W): la base guarda su huella
	// y dice de quién es y si sigue viva. Una revocada es
	// una desconocida más.
	if s.igor.Memoria != nil && dada != "" {
		l, ok, err := s.igor.Memoria.LlavePorHuella(context.Background(), memory.HuellaLlave(dada))
		if err == nil && ok && !l.Revocada {
			return l.Quien, true
		}
	}
	return "", false
}

// autenticar envuelve un manejador exigiendo una llave con
// identidad: la llave presentada fija el quién de la petición y
// viaja en el contexto. Sin ninguna llave configurada, la API se
// niega a servir: una puerta sin llave no se deja abierta por
// descuido. Lo no reconocido no hereda el canal de nadie: sin
// identidad válida no hay petición.
func (s *Servidor) autenticar(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.igor.Cfg.APIKeyEsequiel == "" && s.igor.Cfg.APIKeyClaude == "" {
			escribirError(w, http.StatusServiceUnavailable, "la API no tiene llaves configuradas (IGOR_API_KEY_ESEQUIEL e IGOR_API_KEY_CLAUDE, o config.local.json)")
			return
		}
		quien, ok := s.quienAutenticado(claveDe(r))
		if !ok {
			escribirError(w, http.StatusUnauthorized, "llave no válida")
			return
		}
		ctx := context.WithValue(r.Context(), claveContexto{}, identidad{Quien: quien})
		next(w, r.WithContext(ctx))
	}
}
