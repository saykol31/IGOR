// Las autorizaciones: se piden, se registran, no se suponen.
package security

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// Solicitud es una aprobación expresa pedida y concedida: para
// qué herramienta, con qué clave de acción, cuándo y hasta cuándo.
type Solicitud struct {
	ID          string    `json:"id"`
	Herramienta string    `json:"herramienta"`
	ClaveAccion string    `json:"clave_accion,omitempty"`
	Descripcion string    `json:"descripcion"`
	Concedida   time.Time `json:"concedida"`
	Expira      time.Time `json:"expira"`
	Consumida   bool      `json:"consumida"`
}

// Aprobaciones es el registro en memoria de las aprobaciones
// expresas vigentes. Conceder una es acto de Esequiel (o de su
// delegación aprobada); Igor solo las consulta y las consume.
type Aprobaciones struct {
	mu          sync.Mutex
	ttl         time.Duration
	solicitudes map[string]*Solicitud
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

// Conceder registra una aprobación expresa y devuelve su ficha.
func (a *Aprobaciones) Conceder(herramienta, claveAccion, descripcion string) Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	s := &Solicitud{
		ID:          nuevoID(),
		Herramienta: herramienta,
		ClaveAccion: claveAccion,
		Descripcion: descripcion,
		Concedida:   ahora,
		Expira:      ahora.Add(a.ttl),
	}
	a.solicitudes[s.ID] = s
	return *s
}

// Vigente dice si existe una aprobación sin consumir y sin caducar
// para esa herramienta (y esa clave de acción, si se dio al conceder).
func (a *Aprobaciones) Vigente(herramienta, claveAccion string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	for _, s := range a.solicitudes {
		if s.Herramienta != herramienta || s.Consumida || ahora.After(s.Expira) {
			continue
		}
		if s.ClaveAccion != "" && claveAccion != "" && s.ClaveAccion != claveAccion {
			continue
		}
		return true
	}
	return false
}

// Consumir marca como usada la aprobación vigente de una acción:
// una aprobación sirve para la acción aprobada, no para la familia.
func (a *Aprobaciones) Consumir(herramienta, claveAccion string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	for _, s := range a.solicitudes {
		if s.Herramienta != herramienta || s.Consumida || ahora.After(s.Expira) {
			continue
		}
		if s.ClaveAccion != "" && claveAccion != "" && s.ClaveAccion != claveAccion {
			continue
		}
		s.Consumida = true
		return true
	}
	return false
}

// Pendientes lista las aprobaciones vigentes sin consumir.
func (a *Aprobaciones) Pendientes() []Solicitud {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	var salida []Solicitud
	for _, s := range a.solicitudes {
		if !s.Consumida && ahora.Before(s.Expira) {
			salida = append(salida, *s)
		}
	}
	return salida
}

func nuevoID() string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
