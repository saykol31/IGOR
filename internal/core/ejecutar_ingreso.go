// La ruta de ejecución del ingreso (fallo de Esequiel,
// 2026-12-01): Igor es el organizador — recibe la orden por
// su API, con la llave de Esequiel, manda al brazo lanzar la
// mano en la Legion y vigila el ciclo completo: ingreso,
// inventario posterior, procesado de ambos y presentación de
// la cuenta con su comprobación. La orden es la ruta con
// llave, no una frase al pasar: el chat pregunta, la llave
// ordena.
package core

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"igor/internal/contrato"
	"igor/internal/fotos"
	"igor/internal/monitor"
)

// ErrCorridaEnCurso dice que ya hay una corrida de fotos en
// marcha: dos a la vez pisarían la misma biblioteca.
var ErrCorridaEnCurso = errors.New("ya hay una corrida de fotos en marcha")

// EjecutarIngreso lanza el ciclo y vuelve enseguida: la
// corrida trabaja en la Legion y su resultado llega por el
// difusor cuando el ciclo cierra.
func (c *Coordinador) EjecutarIngreso(ctx context.Context) error {
	if c.brazo == nil {
		return fmt.Errorf("sin brazo configurado")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.ingresoCerrado {
		c.mu.Unlock()
		return fmt.Errorf("Igor se está apagando: no lanzo una corrida nueva")
	}
	if c.corridaFotos {
		c.mu.Unlock()
		return ErrCorridaEnCurso
	}
	c.corridaFotos = true
	c.corridaWG.Add(1)
	// La corrida nace con su freno (C-03): un contexto propio
	// que CancelarIngreso puede cancelar. Ya no cuelga de un
	// Background sin dueño hasta que un plazo la cierre.
	ctxCorrida, cancelar := context.WithCancel(context.Background())
	c.cancelarCorrida = cancelar
	c.mu.Unlock()

	// La foto previa de la corrida (C-02): el último
	// ingreso que ya estaba en el disco ANTES de lanzar la
	// mano. Al cerrar el ciclo, la cuenta solo se presenta
	// como de esta corrida si el ingreso leído es nuevo
	// respecto de la foto: el de una corrida anterior no se
	// presenta como el suyo.
	previo, previoOK := "", false
	if nombres, err := c.brazo.ListarIngresos(ctx); err == nil {
		previoOK = true
		if len(nombres) > 0 {
			previo = nombres[len(nombres)-1]
		}
	}

	// La mano pudo lanzarse por otra vía (a mano, por
	// terminal): si ya corre, esta orden no la pisa.
	corriendo, err := c.brazo.RecolectorCorriendo(ctx, true)
	if err != nil {
		c.finCorrida()
		return fmt.Errorf("no pude comprobar si la mano ya corría, no lanzo a ciegas: %w", err)
	}
	if corriendo {
		c.finCorrida()
		return ErrCorridaEnCurso
	}
	// Cancelar antes de lanzar impide lanzar (medias
	// repasada): la orden cancelada o la corrida frenada
	// durante las comprobaciones no lanzan la mano. El
	// lanzamiento mismo cuelga de los dos frenos.
	if err := ctx.Err(); err != nil {
		c.finCorrida()
		return err
	}
	if err := ctxCorrida.Err(); err != nil {
		c.finCorrida()
		return err
	}
	ctxLanzar, cancelarLanzar := context.WithCancel(ctx)
	parar := context.AfterFunc(ctxCorrida, cancelarLanzar)
	err = c.brazo.LanzarIngreso(ctxLanzar)
	parar()
	cancelarLanzar()
	if err != nil {
		c.finCorrida()
		return err
	}
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Ingreso de fotos lanzado",
		Detalle: "La mano está pasando las únicas a Immich; la cuenta y la comprobación llegan al cerrar el ciclo.",
	})
	c.log.Evento("ingreso", "corrida lanzada por la ruta de ejecución")
	go c.cicloIngreso(ctxCorrida, previo, previoOK)
	return nil
}

func (c *Coordinador) finCorrida() {
	c.mu.Lock()
	if !c.corridaFotos {
		c.mu.Unlock()
		return
	}
	c.corridaFotos = false
	c.cancelarCorrida = nil
	c.mu.Unlock()
	c.corridaWG.Done()
}

// DetenerIngreso es el apagado de la corrida (medias
// repasada): ninguna corrida nueva nace, la viva se cancela
// y se la espera entera — lanzamiento incluido — antes de
// cerrar la memoria bajo sus pies.
func (c *Coordinador) DetenerIngreso() {
	c.mu.Lock()
	c.ingresoCerrado = true
	cancelar := c.cancelarCorrida
	c.mu.Unlock()
	if cancelar != nil {
		cancelar()
	}
	c.corridaWG.Wait()
}

// CancelarIngreso detiene la corrida de fotos en curso
// (C-03): cancela su contexto y la vigilia sale en segundos.
// Devuelve false si no había corrida que cancelar.
func (c *Coordinador) CancelarIngreso() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.corridaFotos || c.cancelarCorrida == nil {
		return false
	}
	c.cancelarCorrida()
	return true
}

// avisarCancelada deja constancia de una corrida cancelada a
// orden de Esequiel (C-03): no es un fallo, es un freno.
func (c *Coordinador) avisarCancelada() {
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Corrida de ingreso cancelada",
		Detalle: "La vigilia se detuvo por orden de Esequiel; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.",
	})
	c.log.Evento("ingreso", "corrida cancelada por orden de Esequiel")
}

// cicloIngreso vigila la corrida hasta que la mano para,
// pide el inventario posterior, procesa ambos informes y
// presenta la cuenta con la comprobación. previo/previoOK
// son la foto de los ingresos tomada antes de lanzar la
// mano (C-02): atan la cuenta a esta corrida.
func (c *Coordinador) cicloIngreso(ctx context.Context, previo string, previoOK bool) {
	defer c.finCorrida()
	switch c.esperarMano(ctx, true, 3*time.Hour) {
	case manoCancelada:
		c.avisarCancelada()
		return
	case manoNoVista:
		c.avisarFalloCiclo("La mano del ingreso no se vio trabajar tras el lanzamiento: arrancó y murió al nacer, o el vigilante no la encuentra. No hay cuenta de esta corrida.")
		return
	case manoSinCerrar:
		c.avisarFalloCiclo("El ingreso no cerró en 3 horas; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.")
		return
	}
	if ctx.Err() != nil {
		c.avisarCancelada()
		return
	}
	if err := c.brazo.LanzarInventarioFotos(ctx); err != nil {
		c.avisarFalloCiclo("El ingreso terminó pero el inventario posterior no se pudo lanzar: " + err.Error())
		return
	}
	switch c.esperarMano(ctx, false, 45*time.Minute) {
	case manoCancelada:
		c.avisarCancelada()
		return
	case manoNoVista:
		c.avisarFalloCiclo("La mano del inventario posterior no se vio trabajar tras el lanzamiento: arrancó y murió al nacer, o el vigilante no la encuentra.")
		return
	case manoSinCerrar:
		c.avisarFalloCiclo("El inventario posterior al ingreso no cerró en 45 minutos.")
		return
	}
	if _, err := c.ProcesarIngresos(ctx); err != nil {
		c.avisarFalloCiclo("El ingreso terminó pero procesarlo falló: " + err.Error())
	}
	if _, err := c.ProcesarInventarios(ctx); err != nil {
		c.avisarFalloCiclo("El inventario posterior terminó pero procesarlo falló: " + err.Error())
	}
	c.presentarCiclo(ctx, previo, previoOK)
}

// resultadoMano es el desenlace de vigilar una mano (H):
// la ausencia del proceso solo dice «terminó» si antes se
// la vio trabajar. Si nunca se la vio, el desenlace es
// otro — arrancó y murió al nacer, o el vigilante no la
// encuentra — y el ciclo no sigue como si hubiera cuenta
// que presentar.
type resultadoMano int

const (
	manoTerminada resultadoMano = iota
	manoNoVista
	manoSinCerrar
	manoCancelada
)

// esperarMano vigila la mano del brazo hasta que para o
// vence el plazo, distinguiendo si llegó a trabajar.
func (c *Coordinador) esperarMano(ctx context.Context, ingresar bool, plazo time.Duration) resultadoMano {
	return vigilarMano(ctx, func(ctx context.Context) (bool, error) {
		return c.brazo.RecolectorCorriendo(ctx, ingresar)
	}, 5*time.Second, time.Minute, 30*time.Second, plazo)
}

// vigilarMano corre en dos fases: primero comprueba que la
// mano EXISTE — se la ve corriendo dentro del plazo de
// vista —; después espera a que pare dentro del plazo
// total. Un fallo de SSH no mata la vigilia: se sigue
// preguntando hasta el plazo que toque. La espera mira el
// contexto (C-03): una cancelación la corta en el acto.
func vigilarMano(ctx context.Context, sonda func(context.Context) (bool, error), intervaloVista, plazoVista, intervaloEspera, plazoTotal time.Duration) resultadoMano {
	limiteVista := time.Now().Add(plazoVista)
	for {
		if ctx.Err() != nil {
			return manoCancelada
		}
		if corriendo, err := sonda(ctx); err == nil && corriendo {
			break
		}
		if time.Now().After(limiteVista) {
			return manoNoVista
		}
		select {
		case <-ctx.Done():
			return manoCancelada
		case <-time.After(intervaloVista):
		}
	}
	limite := time.Now().Add(plazoTotal)
	for time.Now().Before(limite) {
		if corriendo, err := sonda(ctx); err == nil && !corriendo {
			return manoTerminada
		}
		select {
		case <-ctx.Done():
			return manoCancelada
		case <-time.After(intervaloEspera):
		}
	}
	return manoSinCerrar
}

func (c *Coordinador) avisarFalloCiclo(detalle string) {
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelActuar,
		Titulo:  "Ciclo de ingreso de fotos incompleto",
		Detalle: detalle,
	})
	c.log.Aviso("coordinador: %s", detalle)
}

// veredictoCuenta es el resultado de presentar la cuenta
// de un ingreso (C-02): tres desenlaces, y la ausencia de
// evidencia es el suyo propio — nunca un «cuadra» prestado.
type veredictoCuenta int

const (
	cuentaCuadra veredictoCuenta = iota
	cuentaNoCuadra
	cuentaNoVerificable
)

// resolverCuenta decide el veredicto con los hechos del
// ciclo (C-02): si el ingreso no quedó atado a esta corrida
// (problemaEnlace no vacío), si los inventarios no se
// pudieron listar o si falta alguno de los dos que rodean
// al ingreso, la cuenta es NO VERIFICABLE y el motivo lo
// dice; solo con la comprobación delante hay «cuadra» o
// «NO cuadra».
func resolverCuenta(problemaEnlace string, invListados, hayAnterior, hayPosterior bool, lineas []string) (veredictoCuenta, string) {
	switch {
	case problemaEnlace != "":
		return cuentaNoVerificable, problemaEnlace
	case !invListados:
		return cuentaNoVerificable, "no se pudieron listar los inventarios"
	case !hayAnterior && !hayPosterior:
		return cuentaNoVerificable, "faltan los inventarios que rodean al ingreso"
	case !hayAnterior:
		return cuentaNoVerificable, "falta el inventario anterior al ingreso"
	case !hayPosterior:
		return cuentaNoVerificable, "falta el inventario posterior al ingreso"
	}
	for _, l := range lineas {
		if strings.Contains(l, "NO cuadra") {
			return cuentaNoCuadra, ""
		}
	}
	return cuentaCuadra, ""
}

// presentarCiclo lee el último ingreso del disco, comprueba
// que sea el de ESTA corrida contra la foto previa, junta
// los inventarios que lo rodean y presenta la cuenta con su
// veredicto: el veredicto sale de las manos, no del modelo,
// y la evidencia que falta se dice, no se disfraza (C-02).
func (c *Coordinador) presentarCiclo(ctx context.Context, previo string, previoOK bool) {
	nombresIng, err := c.brazo.ListarIngresos(ctx)
	if err != nil {
		c.avisarFalloCiclo("No pude listar los ingresos para presentar la cuenta: " + err.Error())
		return
	}
	if len(nombresIng) == 0 {
		c.avisarFalloCiclo("La corrida cerró sin dejar ingreso en el disco: no hay cuenta que presentar.")
		return
	}
	ultimo := nombresIng[len(nombresIng)-1]
	ing, err := c.brazo.LeerIngreso(ctx, ultimo)
	if err != nil {
		c.avisarFalloCiclo("No pude leer el ingreso " + ultimo + " para presentar la cuenta: " + err.Error())
		return
	}
	detalle := fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
		ing.Subidas, ing.YaEstaban, ing.Fallidas)

	// El enlace con la corrida: sin foto previa, o con el
	// mismo último ingreso que ya estaba, este ingreso no
	// se puede presentar como el de esta corrida.
	problemaEnlace := ""
	switch {
	case !previoOK:
		problemaEnlace = "no se pudo fijar qué ingreso había en el disco antes de la corrida"
	case ultimo == previo:
		problemaEnlace = "la corrida no dejó un ingreso nuevo: el último del disco es de una corrida anterior"
	}

	invListados, hayAnterior, hayPosterior := false, false, false
	var lineas []string
	if problemaEnlace == "" {
		if nombresInv, err := c.brazo.ListarInventarios(ctx); err == nil {
			invListados = true
			var anterior, posterior *contrato.InventarioFotos
			for _, nombre := range nombresInv {
				inv, err := c.brazo.LeerInventario(ctx, nombre)
				if err != nil {
					continue
				}
				copia := inv
				if inv.Fecha < ing.Fecha {
					anterior = &copia
				}
				if inv.Fecha >= ing.Fecha && posterior == nil {
					posterior = &copia
				}
			}
			hayAnterior = anterior != nil
			hayPosterior = posterior != nil
			if hayAnterior && hayPosterior {
				lineas = fotos.Comprobar(*anterior, *posterior, ing)
			}
		}
	}

	veredicto, motivo := resolverCuenta(problemaEnlace, invListados, hayAnterior, hayPosterior, lineas)
	if len(lineas) > 0 {
		detalle += ". Comprobación: " + strings.Join(lineas, "; ")
	} else if motivo != "" {
		detalle += ". Comprobación: NO VERIFICABLE — " + motivo + "."
	}
	c.presentarCuenta(ing, detalle, veredicto)
}

func (c *Coordinador) presentarCuenta(ing contrato.IngresoFotos, detalle string, veredicto veredictoCuenta) {
	nivel := monitor.NivelInfo
	titulo := "Ingreso de fotos: la cuenta cuadra"
	switch veredicto {
	case cuentaNoCuadra:
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO cuadra"
	case cuentaNoVerificable:
		// Nivel Actuar: la cuenta no se pudo comprobar y
		// eso también necesita los ojos de Esequiel (C-02).
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO VERIFICABLE"
	}
	c.avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
	c.log.Evento("ingreso", titulo+": "+detalle)
}
