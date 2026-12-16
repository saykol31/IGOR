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

// clavesDe extrae las llaves presentadas: cabecera
// X-Igor-Key y Authorization: Bearer, las dos si vienen
// (familia 5: una errónea no tapa a la buena; se prueban
// todas y la identidad debe salir única). El esquema no
// distingue mayúsculas — bearer, Bearer y BEARER valen
// (RFC 7235) — y una llave de solo espacios no es llave.
func clavesDe(r *http.Request) []string {
	var claves []string
	if k := strings.TrimSpace(r.Header.Get("X-Igor-Key")); k != "" {
		claves = append(claves, k)
	}
	if a := strings.TrimSpace(r.Header.Get("Authorization")); a != "" {
		esquema, resto, hay := strings.Cut(a, " ")
		if hay && strings.EqualFold(esquema, "bearer") {
			if k := strings.TrimSpace(resto); k != "" && !strings.ContainsAny(k, " \t") {
				claves = append(claves, k)
			}
		}
	}
	return claves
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
	// Identidad ambigua no autentica como nadie: si la misma
	// llave casa con dos identidades, la puerta cierra.
	quienes := map[string]bool{}
	if coincide(s.igor.Cfg.APIKeyEsequiel) {
		quienes[core.QuienEsequiel] = true
	}
	if coincide(s.igor.Cfg.APIKeyClaude) {
		quienes[core.QuienMuse] = true
	}
	// Las llaves con nombre (W): la base guarda su huella
	// y dice de quién es y si sigue viva. Una revocada es
	// una desconocida más.
	if s.igor.Memoria != nil && dada != "" {
		l, ok, err := s.igor.Memoria.LlavePorHuella(context.Background(), memory.HuellaLlave(dada))
		if err == nil && ok && !l.Revocada {
			quienes[l.Quien] = true
		}
	}
	if len(quienes) != 1 {
		return "", false
	}
	for quien := range quienes {
		return quien, true
	}
	return "", false
}

// hayLlaveViva dice si existe alguna credencial que la
// puerta pueda reconocer: una llave de configuración o una
// llave con nombre sin revocar. Sin ninguna, la API no
// tiene a quién dejar pasar y lo declara; con alguna, una
// desconocida es simplemente una desconocida (401).
func (s *Servidor) hayLlaveViva(ctx context.Context) (bool, error) {
	if s.igor.Cfg.APIKeyEsequiel != "" || s.igor.Cfg.APIKeyClaude != "" {
		return true, nil
	}
	if s.igor.Memoria == nil {
		return false, nil
	}
	lista, err := s.igor.Memoria.ListarLlaves(ctx)
	if err != nil {
		return false, err
	}
	for _, l := range lista {
		if !l.Revocada {
			return true, nil
		}
	}
	return false, nil
}

// autenticar envuelve un manejador exigiendo una llave con
// identidad: la llave presentada fija el quién de la petición y
// viaja en el contexto. Lo configurado funciona — también
// una llave con nombre sin llaves de configuración, que
// antes quedaba muerta tras un 503 (medias repasada) — y lo
// no configurado se declara: sin ninguna llave viva la API
// se niega a servir con 503, porque una puerta sin llave no
// se deja abierta por descuido. Lo no reconocido no hereda
// el canal de nadie: sin identidad válida no hay petición.
func (s *Servidor) autenticar(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Cada credencial presentada se prueba; la identidad
		// que entre debe ser única — dos llaves buenas de
		// identidades distintas a la vez son ambiguas y la
		// puerta cierra, como con las llaves iguales.
		quienes := map[string]bool{}
		for _, clave := range clavesDe(r) {
			if quien, ok := s.quienAutenticado(clave); ok {
				quienes[quien] = true
			}
		}
		if len(quienes) == 1 {
			for quien := range quienes {
				ctx := context.WithValue(r.Context(), claveContexto{}, identidad{Quien: quien})
				next(w, r.WithContext(ctx))
				return
			}
		}
		if s.igor.Cfg.APIKeyEsequiel != "" && s.igor.Cfg.APIKeyEsequiel == s.igor.Cfg.APIKeyClaude {
			escribirError(w, http.StatusServiceUnavailable, "las llaves de Esequiel y Muse son iguales: identidad ambigua, la API no sirve")
			return
		}
		viva, err := s.hayLlaveViva(r.Context())
		if err != nil {
			escribirError(w, http.StatusServiceUnavailable, "no se pudo comprobar si hay llaves con nombre vivas: "+err.Error())
			return
		}
		if !viva {
			escribirError(w, http.StatusServiceUnavailable, "la API no tiene llaves configuradas ni llaves con nombre vivas (IGOR_API_KEY_ESEQUIEL e IGOR_API_KEY_CLAUDE, o config.local.json)")
			return
		}
		escribirError(w, http.StatusUnauthorized, "llave no válida")
	}
}
