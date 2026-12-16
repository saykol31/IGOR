// Lanzar las manos de fotos en la Legion: la ruta de
// ejecución que Esequiel falló el 2026-12-01. Igor organiza
// y redistribuye — la orden entra por su API con la llave de
// Esequiel, el brazo manda a la mano (el recolector, en Go)
// y la corrida trabaja en segundo plano mientras Igor
// vigila. Igor no sube una sola foto: ordena, espera y da fe.
package remote

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"
)

// binRecolector es la mano instalada en la Legion.
const binRecolector = "/usr/local/bin/recolector"

// comillar envuelve un valor en comillas simples de shell,
// escapando las que traiga dentro.
func comillar(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ComandoLanzarIngreso construye el lanzamiento del modo
// ingresar: segundo plano, registro en la carpeta de salida
// y prueba de arranque — devuelve el PID y, dos segundos
// después, si el proceso sigue vivo («arrancado») o no
// («no-arranco»). Un «lanzado» sin proceso detrás no prueba
// nada (H): el eco salía bien aunque el binario no
// existiera, y la aprobación se consumía igual.
func ComandoLanzarIngreso(dirSalida, biblioteca string) string {
	return "nohup " + binRecolector +
		" -ingresar -biblioteca " + comillar(biblioteca) +
		" -salida " + comillar(dirSalida) +
		" > " + comillar(dirSalida+"/ingreso-corrida.log") +
		" 2>&1 < /dev/null & echo $!; sleep 2; kill -0 $! 2>/dev/null && echo arrancado || echo no-arranco"
}

// ComandoLanzarInventario construye el lanzamiento del modo
// fotos: el inventario que cierra el ciclo y alimenta la
// comprobación, con la misma prueba de arranque del
// ingreso (H).
func ComandoLanzarInventario(dirSalida, biblioteca string) string {
	return "nohup " + binRecolector +
		" -fotos -biblioteca " + comillar(biblioteca) +
		" -salida " + comillar(dirSalida) +
		" > " + comillar(dirSalida+"/inventario-corrida.log") +
		" 2>&1 < /dev/null & echo $!; sleep 2; kill -0 $! 2>/dev/null && echo arrancado || echo no-arranco"
}

// ComandoVigilar pregunta si la mano sigue corriendo. El
// patrón lleva el modo entre corchetes a propósito: el
// comando viaja en la línea de órdenes de la propia shell
// que lo ejecuta, y sin el corchete la vigilia se vería a sí
// misma y diría «sí» para siempre.
func ComandoVigilar(ingresar bool) string {
	patron := "recolector -[f]otos"
	if ingresar {
		patron = "recolector -[i]ngresar"
	}
	return "pgrep -f " + comillar(patron) + " >/dev/null && echo si || echo no"
}

// InterpretarVigilia lee la respuesta de la vigilia: solo el
// «si» exacto es corriendo. La subcadena convertía cualquier
// ruido («sin proceso») en vigilia corriendo (bajas familia 6).
func InterpretarVigilia(salida string) bool {
	return strings.TrimSpace(salida) == "si"
}

// ejecutar corre un comando corto: por SSH en la máquina
// destino, o en la propia si el brazo es local.
func (b *Brazo) ejecutar(ctx context.Context, comando string) (string, error) {
	if b.ejecutarFn != nil {
		return b.ejecutarFn(ctx, comando)
	}
	if b.Local {
		ctx2, cancelar := context.WithTimeout(ctx, 2*time.Minute)
		defer cancelar()
		cmd := exec.CommandContext(ctx2, "sh", "-c", comando)
		return salidaConTope(cmd, cancelar)
	}
	return b.EjecutarSSH(ctx, comando)
}

// LanzarIngreso ordena a la mano pasar las únicas del
// último inventario a Immich. Vuelve en cuanto la corrida
// queda lanzada; vigilarla es otro paso.
func (b *Brazo) LanzarIngreso(ctx context.Context) error {
	if b.Biblioteca == "" || b.DirInstantaneas == "" {
		return fmt.Errorf("sin biblioteca o carpeta de salida configurada: no se puede lanzar el ingreso")
	}
	salida, err := b.ejecutar(ctx, ComandoLanzarIngreso(b.DirInstantaneas, b.Biblioteca))
	if err != nil {
		return err
	}
	return comprobarArranque(salida, "ingreso-corrida.log")
}

// LanzarInventarioFotos ordena a la mano mirar de nuevo la
// biblioteca: el inventario posterior al ingreso.
func (b *Brazo) LanzarInventarioFotos(ctx context.Context) error {
	if b.Biblioteca == "" || b.DirInstantaneas == "" {
		return fmt.Errorf("sin biblioteca o carpeta de salida configurada: no se puede lanzar el inventario")
	}
	salida, err := b.ejecutar(ctx, ComandoLanzarInventario(b.DirInstantaneas, b.Biblioteca))
	if err != nil {
		return err
	}
	return comprobarArranque(salida, "inventario-corrida.log")
}

// RecolectorCorriendo dice si la mano está en marcha en la
// Legion, en el modo preguntado.
func (b *Brazo) RecolectorCorriendo(ctx context.Context, ingresar bool) (bool, error) {
	salida, err := b.ejecutar(ctx, ComandoVigilar(ingresar))
	if err != nil {
		return false, err
	}
	switch strings.TrimSpace(salida) {
	case "si":
		return true, nil
	case "no":
		return false, nil
	default:
		return false, fmt.Errorf("la vigilia contestó ilegible (%q): no sé si la mano corre", strings.TrimSpace(salida))
	}
}

// comprobarArranque lee la vuelta del lanzamiento (H): sin
// la palabra «arrancado» no hubo proceso vivo tras lanzar,
// y el lanzamiento es un fracaso con nombre — no un éxito
// que el ciclo vigila durante horas.
func comprobarArranque(salida, nombreLog string) error {
	arrancado, noArranco := false, false
	for _, linea := range strings.Split(salida, "\n") {
		switch strings.TrimSpace(linea) {
		case "arrancado":
			arrancado = true
		case "no-arranco":
			noArranco = true
		}
	}
	if arrancado && !noArranco {
		return nil
	}
	return fmt.Errorf("la mano no llegó a arrancar: sin proceso vivo tras el lanzamiento; su registro es %s", nombreLog)
}

// salidaConTope: ninguna sonda remota llena la memoria de
// Igor; pasado el tope se declara, no se trunca en silencio.
const topeSalidaRemota = 16 << 20

// bufferTope es el mismo escritor para Stdout y Stderr:
// sus Write pueden llegar de goroutines distintas, así que
// el buffer y la marca de tope van bajo llave (familia 8).
type bufferTope struct {
	mu       sync.Mutex
	buf      bytes.Buffer
	pasado   bool
	cancelar context.CancelFunc
}

func (b *bufferTope) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.buf.Len()+len(p) > topeSalidaRemota {
		if !b.pasado && b.cancelar != nil {
			b.cancelar()
		}
		b.pasado = true
		return len(p), nil
	}
	return b.buf.Write(p)
}

// texto devuelve lo acumulado y si pasó el tope, bajo la
// misma llave que Write.
func (b *bufferTope) texto() (string, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String(), b.pasado
}

func salidaConTope(cmd *exec.Cmd, cancelar context.CancelFunc) (string, error) {
	buf := bufferTope{cancelar: cancelar}
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := cmd.Run()
	salida, pasado := buf.texto()
	if pasado {
		return salida, fmt.Errorf("salida remota pasa el tope de %d bytes", topeSalidaRemota)
	}
	return salida, err
}
