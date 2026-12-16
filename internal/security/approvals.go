// Las autorizaciones: se piden, se registran, no se suponen.
package security

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Solicitud es una aprobación expresa pedida y concedida: para
// qué herramienta, con qué clave de acción, cuándo y hasta cuándo.
type Solicitud struct {
	ID           string    `json:"id"`
	Herramienta  string    `json:"herramienta"`
	ClaveAccion  string    `json:"clave_accion,omitempty"`
	Descripcion  string    `json:"descripcion"`
	Destinatario string    `json:"destinatario"`
	Concedida    time.Time `json:"concedida"`
	Expira       time.Time `json:"expira"`
	Consumida    bool      `json:"consumida"`
	orden        uint64    // orden de concesión: Pendientes estable
}

// Aprobaciones es el registro en memoria de las aprobaciones
// expresas vigentes. Conceder una es acto de Esequiel (o de su
// delegación aprobada); Igor solo las consulta y las consume.
type Aprobaciones struct {
	mu          sync.Mutex
	ttl         time.Duration
	solicitudes map[string]*Solicitud
	secuencia   uint64 // desempata IDs: ninguno sobrescribe a otro
}

// NuevasAprobaciones crea el registro con el TTL de la política.
func NuevasAprobaciones() *Aprobaciones {
	return &Aprobaciones{
		ttl:         PoliticaDeLaCasa().TTLDestructiva,
		solicitudes: make(map[string]*Solicitud),
	}
}

// ConTTL ajusta la ventana de vigencia.
func (a *Aprobaciones) ConTTL(ttl time.Duration) *Aprobaciones {
	a.mu.Lock()
	defer a.mu.Unlock()
	if ttl > 0 {
		a.ttl = ttl
	}
	return a
}

// ClaveAccionCanonica ata una aprobación a la acción exacta:
// herramienta, etiqueta declarada y argumentos. «lote-1» ya
// no autoriza cualquier argumento que declare «lote-1»
// (repasada 2026-12-15).
func ClaveAccionCanonica(herramienta, etiqueta string, argumentos any) string {
	if argumentos == nil {
		argumentos = map[string]any{}
	}
	crudo, err := json.Marshal(argumentos)
	if err != nil {
		// Lo no serializable no comparte el hash de «null»
		// con otro argumento distinto (bajas familia 4): su
		// tipo y su forma quedan en la clave.
		crudo = []byte(fmt.Sprintf("no-serializable:%T:%#v", argumentos, argumentos))
	}
	h := sha256.New()
	for _, parte := range []string{herramienta, etiqueta, string(crudo)} {
		h.Write([]byte(parte))
		h.Write([]byte{0})
	}
	return etiqueta + "|args:" + hex.EncodeToString(h.Sum(nil))
}

// Conceder registra una aprobación expresa y devuelve su ficha.
func (a *Aprobaciones) Conceder(herramienta, claveAccion, descripcion string) Solicitud {
	return a.ConcederPara(herramienta, claveAccion, descripcion, "esequiel")
}

// ConcederPara registra para un destinatario nombrado: solo
// quien la recibió puede gastarla.
func (a *Aprobaciones) ConcederPara(herramienta, claveAccion, descripcion, destinatario string) Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	a.purgarCaducadas(ahora)
	a.secuencia++
	s := &Solicitud{
		// La secuencia desempata: ni una colisión del azar ni
		// un rand que falle (ID cero repetido) sobrescriben
		// una aprobación viva (medias repasada 2026-12-15).
		ID:           generarID() + "-" + strconv.FormatUint(a.secuencia, 10),
		Herramienta:  herramienta,
		ClaveAccion:  claveAccion,
		Descripcion:  descripcion,
		Destinatario: destinatario,
		Concedida:    ahora,
		Expira:       ahora.Add(a.ttl),
		orden:        a.secuencia,
	}
	a.solicitudes[s.ID] = s
	return *s
}

// casa dice si esta solicitud sirve para la llamada: misma
// herramienta, sin consumir, sin caducar, y la clave de acción
// EXACTA (R-2): si la aprobación trae clave, la llamada debe
// traer la misma; una llamada sin clave no casa nunca con una
// aprobación con clave, ni al revés.
func (s *Solicitud) casa(herramienta, claveAccion, destinatario string, ahora time.Time) bool {
	if s.Herramienta != herramienta || s.Destinatario != destinatario || s.Consumida || ahora.After(s.Expira) {
		return false
	}
	return s.ClaveAccion == claveAccion
}

// Vigente dice si existe una aprobación sin consumir y sin caducar
// para esa herramienta y esa clave de acción exacta.
func (a *Aprobaciones) Vigente(herramienta, claveAccion, destinatario string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	a.purgarCaducadas(ahora)
	for _, s := range a.solicitudes {
		if s.casa(herramienta, claveAccion, destinatario, ahora) {
			return true
		}
	}
	return false
}

// Consumir marca como usada la aprobación que casa con la
// acción, en la misma operación atómica en que la encuentra:
// comprobar y consumir son un solo acto bajo el mismo cerrojo, y
// una aprobación sirve para UNA ejecución de la acción aprobada,
// no para la familia (R-2).
func (a *Aprobaciones) Consumir(herramienta, claveAccion, destinatario string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	a.purgarCaducadas(ahora)
	for _, s := range a.solicitudes {
		if s.casa(herramienta, claveAccion, destinatario, ahora) {
			s.Consumida = true
			return true
		}
	}
	return false
}

// ContarVigentes cuenta aprobaciones vivas para la acción:
// el supervisor las cuenta antes del primer efecto.
func (a *Aprobaciones) ContarVigentes(herramienta, claveAccion, destinatario string) int {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	a.purgarCaducadas(ahora)
	n := 0
	for _, s := range a.solicitudes {
		if s.casa(herramienta, claveAccion, destinatario, ahora) {
			n++
		}
	}
	return n
}

// Pendientes lista las aprobaciones vigentes sin consumir.
func (a *Aprobaciones) Pendientes() []Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	a.purgarCaducadas(ahora)
	var salida []Solicitud
	for _, s := range a.solicitudes {
		if !s.Consumida && ahora.Before(s.Expira) {
			salida = append(salida, *s)
		}
	}
	// Orden estable: por concesión y luego ID, nunca el
	// orden del mapa (bajas familia 4).
	sort.Slice(salida, func(i, j int) bool {
		return salida[i].orden < salida[j].orden
	})
	return salida
}

// purgarCaducadas borra las solicitudes vencidas: el TTL
// caduca la vigencia y también la retención — el registro
// no crece sin cota durante la vida del proceso (medias
// repasada 2026-12-15). Las consumidas viven hasta expirar:
// son el registro de lo gastado.
func (a *Aprobaciones) purgarCaducadas(ahora time.Time) {
	for id, s := range a.solicitudes {
		if !ahora.Before(s.Expira) {
			delete(a.solicitudes, id)
		}
	}
}

// generarID es la costura del azar: las pruebas la fuerzan
// a repetir para probar que ningún ID sobrescribe a otro.
var generarID = nuevoID

func nuevoID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
