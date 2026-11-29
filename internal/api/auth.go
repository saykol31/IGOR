// Autenticación de la petición (la del dispositivo la hace WireGuard).
package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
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

// quienDe lee la identidad declarada: esequiel o Muse. La llave
// autentica la petición; el quién elige el registro de permisos.
func quienDe(r *http.Request) string {
	q := r.Header.Get("X-Igor-Quien")
	if q == "esequiel" || q == "Muse" {
		return q
	}
	return "esequiel" // el canal por defecto es el del señor de la casa
}

// autenticar envuelve un manejador exigiendo la llave de la API.
// Sin llave configurada, la API se niega a servir rutas con
// llave: una puerta sin llave no se deja abierta por descuido.
func (s *Servidor) autenticar(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if s.igor.Cfg.APIKey == "" {
			escribirError(w, http.StatusServiceUnavailable, "la API no tiene llave configurada (IGOR_API_KEY o config.local.json)")
			return
		}
		dada := claveDe(r)
		if subtle.ConstantTimeCompare([]byte(dada), []byte(s.igor.Cfg.APIKey)) != 1 {
			escribirError(w, http.StatusUnauthorized, "llave no válida")
			return
		}
		next(w, r)
	}
}
