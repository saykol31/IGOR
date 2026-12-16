package monitor

import (
	"context"
	"sync"
	"time"

	"igor/internal/contador"
)

// ChequeoContador es la función que la vigía usa para recoger
// el veredicto del contador; el arranque la provee con la mano
// real (contador.Leer) y las pruebas con una de mentira.
type ChequeoContador func(ctx context.Context) (contador.Informe, error)

// VigiaContador es la vigía del contador de la corriente:
// recoge su veredicto cuando el dato del día ya aterrizó y
// manda el aviso por el mismo canal que el monitor (el flujo
// 2). No calcula ni decide: el contador calcula, la vigía
// pone la voz — y en banda calla.
//
// El ritmo: la cadena de datos se cierra a las 14:00 (la
// recogida de SMT y la traída de la MSI), así que la vigía
// solo mira a partir de las 14:15. El mismo aviso no se
// repite: la clave del estado se guarda en memoria, como la
// memoria de alertas del monitor (C-04) — un reinicio de Igor
// dentro de la ventana lo reenviaría una vez, y se acepta.
type VigiaContador struct {
	bitacora Registro
	chequeo  ChequeoContador
	avisador Avisador
	mu       sync.RWMutex
	periodo  time.Duration
	ahora    func() time.Time

	// La memoria del último aviso enviado: solo la toca la
	// goroutine de la vigía.
	ultimaClave string
	// El enfriamiento del ruido de lectura: el mismo error no
	// se escribe en cada pasada (familia 6).
	errorActivo    bool
	errorAvisadoEn time.Time
}

// NuevaVigiaContador crea la vigía. El periodo por defecto es
// de media hora: el veredicto cambia una vez al día.
func NuevaVigiaContador(b Registro, chequeo ChequeoContador, periodo time.Duration) *VigiaContador {
	if periodo <= 0 {
		periodo = 30 * time.Minute
	}
	return &VigiaContador{bitacora: b, chequeo: chequeo, periodo: periodo,
		ahora: time.Now}
}

// FijarAvisador conecta el difusor cuando nace, como el del
// monitor (C-07): la fijación va bajo llave.
func (v *VigiaContador) FijarAvisador(a Avisador) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.avisador = a
}

// Vigilar corre el bucle hasta que el contexto se cancela.
func (v *VigiaContador) Vigilar(ctx context.Context) {
	reloj := time.NewTicker(v.periodo)
	defer reloj.Stop()
	v.unaPasada(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-reloj.C:
			v.unaPasada(ctx)
		}
	}
}

// horaDeMirar dice si ya aterrizó el dato del día: antes de
// las 14:15 el veredicto sería el de ayer, y avisar con el
// dato viejo es avisar mal.
func horaDeMirar(t time.Time) bool {
	return t.Hour() > 14 || (t.Hour() == 14 && t.Minute() >= 15)
}

func (v *VigiaContador) unaPasada(ctx context.Context) {
	if v.chequeo == nil || !horaDeMirar(v.ahora()) {
		return
	}
	inf, err := v.chequeo(ctx)
	if err != nil {
		if v.bitacora != nil && (!v.errorActivo ||
			v.ahora().Sub(v.errorAvisadoEn) >= enfriamientoAviso) {
			v.bitacora.Error("vigía del contador: %v", err)
			v.errorAvisadoEn = v.ahora()
		}
		v.errorActivo = true
		return
	}
	v.errorActivo = false
	nivel, titulo, detalle, hay := inf.Aviso()
	if !hay {
		// Solo volver a la banda limpia la clave. Un hueco de
		// datos (SinDatos) no es banda: si limpiara, la misma
		// alerta se reenviaría al volver el dato (familia 6).
		if !inf.SinDatos {
			v.ultimaClave = ""
		}
		return
	}
	clave := inf.Clave()
	if clave == v.ultimaClave {
		return
	}
	v.mu.RLock()
	avisador := v.avisador
	v.mu.RUnlock()
	if avisador == nil {
		// Sin avisador el aviso no se consume: al
		// conectar el difusor, el pase aún se anuncia.
		return
	}
	v.ultimaClave = clave
	avisador.Avisar(Alerta{Nivel: nivelDe(nivel), Titulo: titulo, Detalle: detalle})
}

// nivelDe traduce la palabra del contador al nivel de la casa.
func nivelDe(palabra string) Nivel {
	switch palabra {
	case "actuar":
		return NivelActuar
	case "vigilar":
		return NivelVigilar
	default:
		return NivelInfo
	}
}
