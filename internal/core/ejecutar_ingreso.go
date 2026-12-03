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
	c.mu.Lock()
	if c.corridaFotos {
		c.mu.Unlock()
		return ErrCorridaEnCurso
	}
	c.corridaFotos = true
	// La corrida nace con su freno (C-03): un contexto propio
	// que CancelarIngreso puede cancelar. Ya no cuelga de un
	// Background sin dueño hasta que un plazo la cierre.
	ctxCorrida, cancelar := context.WithCancel(context.Background())
	c.cancelarCorrida = cancelar
	c.mu.Unlock()

	// La mano pudo lanzarse por otra vía (a mano, por
	// terminal): si ya corre, esta orden no la pisa.
	if corriendo, err := c.brazo.RecolectorCorriendo(ctx, true); err == nil && corriendo {
		c.finCorrida()
		return ErrCorridaEnCurso
	}
	if err := c.brazo.LanzarIngreso(ctx); err != nil {
		c.finCorrida()
		return err
	}
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelInfo,
		Titulo:  "Ingreso de fotos lanzado",
		Detalle: "La mano está pasando las únicas a Immich; la cuenta y la comprobación llegan al cerrar el ciclo.",
	})
	c.log.Evento("ingreso", "corrida lanzada por la ruta de ejecución")
	go c.cicloIngreso(ctxCorrida)
	return nil
}

func (c *Coordinador) finCorrida() {
	c.mu.Lock()
	c.corridaFotos = false
	c.cancelarCorrida = nil
	c.mu.Unlock()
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
// presenta la cuenta con la comprobación.
func (c *Coordinador) cicloIngreso(ctx context.Context) {
	defer c.finCorrida()
	if !c.esperarMano(ctx, true, 3*time.Hour) {
		if ctx.Err() != nil {
			c.avisarCancelada()
			return
		}
		c.avisarFalloCiclo("El ingreso no cerró en 3 horas; la mano puede seguir en la Legion y su cuenta llegará en el ingreso que deje escrito.")
		return
	}
	if err := c.brazo.LanzarInventarioFotos(ctx); err != nil {
		c.avisarFalloCiclo("El ingreso terminó pero el inventario posterior no se pudo lanzar: " + err.Error())
		return
	}
	if !c.esperarMano(ctx, false, 45*time.Minute) {
		if ctx.Err() != nil {
			c.avisarCancelada()
			return
		}
		c.avisarFalloCiclo("El inventario posterior al ingreso no cerró en 45 minutos.")
		return
	}
	_, _ = c.ProcesarIngresos(ctx)
	_, _ = c.ProcesarInventarios(ctx)
	c.presentarCiclo(ctx)
}

// esperarMano vigila hasta que la mano para o vence el
// plazo. Un fallo de SSH no mata la vigilia: se sigue
// preguntando hasta el plazo.
func (c *Coordinador) esperarMano(ctx context.Context, ingresar bool, plazo time.Duration) bool {
	// La mano tarda un respiro en existir; la espera mira el
	// contexto (C-03): una cancelación la corta en el acto,
	// no al vencimiento del plazo ni al final del sueño.
	select {
	case <-ctx.Done():
		return false
	case <-time.After(10 * time.Second):
	}
	limite := time.Now().Add(plazo)
	for time.Now().Before(limite) {
		corriendo, err := c.brazo.RecolectorCorriendo(ctx, ingresar)
		if err == nil && !corriendo {
			return true
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(30 * time.Second):
		}
	}
	return false
}

func (c *Coordinador) avisarFalloCiclo(detalle string) {
	c.avisar(monitor.Alerta{
		Nivel:   monitor.NivelActuar,
		Titulo:  "Ciclo de ingreso de fotos incompleto",
		Detalle: detalle,
	})
	c.log.Aviso("coordinador: %s", detalle)
}

// presentarCiclo busca el último ingreso y los inventarios
// que lo rodean, y presenta la cuenta con la comprobación:
// el veredicto sale de las manos, no del modelo.
func (c *Coordinador) presentarCiclo(ctx context.Context) {
	nombresIng, err := c.brazo.ListarIngresos(ctx)
	if err != nil || len(nombresIng) == 0 {
		return
	}
	ing, err := c.brazo.LeerIngreso(ctx, nombresIng[len(nombresIng)-1])
	if err != nil {
		return
	}
	detalle := fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
		ing.Subidas, ing.YaEstaban, ing.Fallidas)

	nombresInv, err := c.brazo.ListarInventarios(ctx)
	if err != nil {
		c.presentarCuenta(ing, detalle, true)
		return
	}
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
	if anterior == nil || posterior == nil {
		c.presentarCuenta(ing, detalle, true)
		return
	}
	lineas := fotos.Comprobar(*anterior, *posterior, ing)
	cuadra := true
	for _, l := range lineas {
		if strings.Contains(l, "NO cuadra") {
			cuadra = false
		}
	}
	detalle += ". Comprobación: " + strings.Join(lineas, "; ")
	c.presentarCuenta(ing, detalle, cuadra)
}

func (c *Coordinador) presentarCuenta(ing contrato.IngresoFotos, detalle string, cuadra bool) {
	nivel := monitor.NivelInfo
	titulo := "Ingreso de fotos: la cuenta cuadra"
	if !cuadra {
		nivel = monitor.NivelActuar
		titulo = "Ingreso de fotos: la cuenta NO cuadra"
	}
	c.avisar(monitor.Alerta{Nivel: nivel, Titulo: titulo, Detalle: detalle})
	c.log.Evento("ingreso", titulo+": "+detalle)
}
