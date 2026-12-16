// La conmutación entre los dos cerebros: arrendamiento con latido,
// época creciente y token de cercado. El suplente solo asciende
// cuando el arrendamiento caduca; la memoria rechaza escrituras
// con época vieja. El tercer voto es la Surface despierta;
// si no está, el tercer voto es Esequiel.
package core

import (
	"sync"
	"time"
)

// Arrendamiento reparte el papel de cerebro activo entre los dos
// extremos de Qwen. Un solo escritor en dos pisos: solo el titular
// del arrendamiento piensa y escribe, y cada ascenso sube la época.
type Arrendamiento struct {
	mu      sync.Mutex
	titular string
	epoca   uint64
	expira  time.Time
}

// NuevoArrendamiento crea un arrendamiento vacío.
func NuevoArrendamiento() *Arrendamiento { return &Arrendamiento{} }

// Reclamar intenta tomar el arrendamiento. Lo consigue el titular
// actual (renovación) o cualquiera si el anterior ya caducó. Cada
// cambio de titular sube la época: ese número es el token de cercado.
func (a *Arrendamiento) Reclamar(titular string, ttl time.Duration) (epoca uint64, ok bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	ahora := time.Now()
	if a.titular != "" && a.titular != titular && ahora.Before(a.expira) {
		return a.epoca, false
	}
	// Cambio de titular o reclamo tras caducar: época
	// nueva. El mismo titular reviviendo con la época
	// vieja dejaba válido al pensamiento zombi de antes
	// de la caducidad (medias repasada 2026-12-15).
	if a.titular != titular || !ahora.Before(a.expira) {
		a.epoca++
		a.titular = titular
	}
	a.expira = ahora.Add(ttl)
	return a.epoca, true
}

// Latido renueva el arrendamiento del titular con su época. Una
// época vieja no renueva nada: ese cerebro ya no es el activo.
func (a *Arrendamiento) Latido(titular string, epoca uint64, ttl time.Duration) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Caducado no revive por latido: hay que reclamar, y
	// el reclamo sube la época que cerca al zombi.
	if a.titular != titular || a.epoca != epoca || !time.Now().Before(a.expira) {
		return false
	}
	a.expira = time.Now().Add(ttl)
	return true
}

// Vigente dice si la época dada es la del cerebro activo y el
// arrendamiento no ha caducado. La memoria consulta esto antes de
// aceptar escrituras de un ciclo de pensamiento.
func (a *Arrendamiento) Vigente(epoca uint64) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return epoca != 0 && a.epoca == epoca && time.Now().Before(a.expira)
}

// Titular devuelve quién es el cerebro activo y con qué época.
func (a *Arrendamiento) Titular() (string, uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.titular, a.epoca
}

// Liberar suelta el arrendamiento si lo tiene el titular con esa época.
func (a *Arrendamiento) Liberar(titular string, epoca uint64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.titular == titular && a.epoca == epoca {
		a.titular = ""
		a.expira = time.Time{}
	}
}
