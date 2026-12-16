// El contador de la corriente: la mano que lee su veredicto.
//
// El contador (el programa Go de TXU-ENERGY) calcula y decide;
// Igor solo recoge su informe en JSON y pone la voz del aviso.
// Lo cerrado va a script y lo abierto va a Igor: esto es lo
// cerrado entrando por la puerta de los informes, sin tocar
// nada — Igor reporta, no ejecuta (la ley de la etapa).
package contador

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"time"
)

// Config es dónde vive el contador y qué ciclo corre. Llega
// por el entorno, como el destino del brazo: sin binario no
// hay vigía, y el arranque lo dice.
type Config struct {
	Bin       string // el ejecutable del contador
	CSV       string // el datos.csv que la cadena alimenta
	Inicio    string // AAAA-MM-DD
	Fin       string // AAAA-MM-DD
	Historial string // el historial.json de las facturas
}

// ConfigDesdeEntorno lee la configuración del contador. Bin
// vacío significa «sin contador»: la vigía no nace.
func ConfigDesdeEntorno() Config {
	return Config{
		Bin:       os.Getenv("IGOR_CONTADOR_BIN"),
		CSV:       os.Getenv("IGOR_CONTADOR_CSV"),
		Inicio:    os.Getenv("IGOR_CONTADOR_INICIO"),
		Fin:       os.Getenv("IGOR_CONTADOR_FIN"),
		Historial: os.Getenv("IGOR_CONTADOR_HISTORIAL"),
	}
}

// Informe es el veredicto del contador, tal como su modo -json
// lo emite. Solo los campos que el aviso necesita.
type Informe struct {
	Inicio        string  `json:"inicio"`
	Fin           string  `json:"fin"`
	DiaDelCiclo   int     `json:"dia_del_ciclo"`
	DiasTotales   int     `json:"dias_totales"`
	Proyeccion    float64 `json:"proyeccion"`
	PBanda        float64 `json:"p_banda"`
	Credito       float64 `json:"credito"`
	Factura       float64 `json:"factura_estimada"`
	Guardia       string  `json:"guardia"`
	Alerta        string  `json:"alerta"`
	AlertaMensaje string  `json:"alerta_mensaje"`
	SinDatos      bool    `json:"sin_datos"`
}

// Leer corre el contador en modo -json y recoge su informe.
// El núcleo tarda milisegundos; el contexto pone el techo.
func Leer(ctx context.Context, cfg Config) (Informe, error) {
	var inf Informe
	if cfg.Bin == "" || cfg.CSV == "" || cfg.Inicio == "" || cfg.Fin == "" {
		return inf, fmt.Errorf("contador: configuración incompleta")
	}
	ctx, cancelar := context.WithTimeout(ctx, 30*time.Second)
	defer cancelar()
	args := []string{"-inicio", cfg.Inicio, "-fin", cfg.Fin, "-json"}
	if cfg.Historial != "" {
		args = append(args, "-historial", cfg.Historial)
	}
	args = append(args, cfg.CSV)
	salida, err := exec.CommandContext(ctx, cfg.Bin, args...).Output()
	if err != nil {
		return inf, fmt.Errorf("contador: al correr el núcleo: %w", err)
	}
	if err := json.Unmarshal(salida, &inf); err != nil {
		return inf, fmt.Errorf("contador: informe ilegible: %w", err)
	}
	if err := inf.validar(); err != nil {
		return Informe{}, err
	}
	// El veredicto debe ser del ciclo pedido: un informe de
	// otra ventana —o sin ventana declarada— no entra como
	// vigente.
	if inf.Inicio != cfg.Inicio || inf.Fin != cfg.Fin {
		return Informe{}, fmt.Errorf("contador: informe de otro ciclo (%s a %s, pedido %s a %s)",
			inf.Inicio, inf.Fin, cfg.Inicio, cfg.Fin)
	}
	return inf, nil
}

// TechoKwhDia es el techo anti-basura de un día de la casa
// (medias repasada 2026-12-15): la banda del ciclo es
// 1.000–1.050 kWh al mes y un día real anda en decenas;
// 500 es media banda en un día. Una lectura acumulada
// colada por desplazamiento de columna no entra como día.
const TechoKwhDia = 500.0

// validar: ningún número roto entra como veredicto.
func (inf Informe) validar() error {
	for _, v := range []float64{inf.Proyeccion, inf.PBanda, inf.Credito, inf.Factura} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return fmt.Errorf("contador: informe con número inválido")
		}
	}
	if inf.PBanda > 1 || inf.DiasTotales < 0 || inf.DiaDelCiclo < 0 ||
		(inf.DiasTotales > 0 && inf.DiaDelCiclo > inf.DiasTotales) ||
		(inf.DiasTotales > 0 && inf.Proyeccion > TechoKwhDia*float64(inf.DiasTotales)) {
		return fmt.Errorf("contador: informe fuera de rango")
	}
	return nil
}

// Aviso traduce el informe al aviso que Igor debe mandar, si
// lo hay. En banda y sin guardas no hay aviso: silencio. El
// nivel sale en palabra («actuar», «vigilar», «info») para que
// este paquete no dependa del monitor; la vigía lo traduce.
func (inf Informe) Aviso() (nivel, titulo, detalle string, hay bool) {
	if inf.SinDatos {
		return "", "", "", false
	}
	hechos := fmt.Sprintf("Proyección: %.0f kWh (banda 1.000–1.050, probabilidad %.0f%%) · factura estimada $%.2f · día %d de %d.",
		inf.Proyeccion, inf.PBanda*100, inf.Factura, inf.DiaDelCiclo, inf.DiasTotales)
	switch {
	case inf.Alerta == "PASE":
		return "actuar", "La corriente: te pasaste de la banda",
			inf.AlertaMensaje + " " + hechos, true
	case inf.Alerta == "EMPUJE":
		return "vigilar", "La corriente: falta empuje",
			inf.AlertaMensaje + " " + hechos, true
	case inf.Alerta == "FUERA DE ALCANCE":
		return "vigilar", "La corriente: la banda quedó fuera de alcance",
			inf.AlertaMensaje + " " + hechos, true
	case inf.Guardia == "roja":
		return "vigilar", "La corriente: guardia roja",
			"Chequeo formal del ciclo. " + hechos, true
	case inf.Guardia == "amarilla":
		return "info", "La corriente: guardia amarilla",
			"Mitad de ciclo: este es el rumbo. " + hechos, true
	}
	return "", "", "", false
}

// Clave identifica el estado del aviso para no repetirlo: la
// alerta manda por su nivel (el mismo nivel no se reenvía
// aunque los números se muevan); la guardia es un evento de
// su día. La clave lleva el inicio del ciclo: el mismo
// nivel en el ciclo siguiente es otro aviso, no uno
// suprimido por el anterior. Y solo hay clave si hay
// aviso: un estado que Aviso calla (sin datos, alerta o
// guardia desconocidas) no genera una clave que suprima
// el aviso de verdad que venga detrás.
func (inf Informe) Clave() string {
	if inf.SinDatos {
		return ""
	}
	switch inf.Alerta {
	case "PASE", "EMPUJE", "FUERA DE ALCANCE":
		return fmt.Sprintf("alerta:%s:%s", inf.Inicio, inf.Alerta)
	}
	switch inf.Guardia {
	case "roja", "amarilla":
		return fmt.Sprintf("guardia:%s:%s:%d", inf.Inicio, inf.Guardia, inf.DiaDelCiclo)
	}
	return ""
}
