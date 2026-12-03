// Arranque y apagado ordenado de todos los servicios internos.
package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"igor/internal/brain"
	"igor/internal/jobs"
	"igor/internal/memory"
	"igor/internal/monitor"
	"igor/internal/planner"
	"igor/internal/scheduler"
	"igor/internal/security"
	"igor/internal/tools"
	"igor/internal/tools/files"
	"igor/internal/tools/remote"
	"igor/internal/tools/services"
	"igor/internal/tools/storage"
	"igor/internal/tools/system"
)

// Arrancar levanta a Igor por pisos: configuración, bitácora,
// memoria, cerebro, manos, puerta, coordinación y vigilias.
// Cada pieza que falta degrada con nombre, no en silencio.
func Arrancar(dirBase string) (*Igor, error) {
	cfg, err := Cargar(dirBase)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(cfg.DirDatos(), 0o755); err != nil {
		return nil, err
	}
	log, err := AbrirBitacora(cfg.DirDatos())
	if err != nil {
		return nil, err
	}
	log.Info("Igor despierta en %s", dirBase)

	mem, err := memory.Abrir(cfg.RutaBaseDeDatos())
	if err != nil {
		return nil, fmt.Errorf("abrir la memoria: %w", err)
	}

	// El cerebro: el mismo Qwen en las dos cajas, tras el cauce
	// serial. Si su configuración falta, Igor vive en modo script.
	var cliente *brain.ClienteQwen
	var cerebro brain.Cerebro
	var cauce *brain.CauceSerial
	if cfgModelos, err := brain.CargarConfigModelos(dirBase); err == nil {
		cliente = brain.NuevoClienteQwen(cfgModelos)
		cauce = brain.NuevoCauceSerial(cliente)
		cauce.Arrancar()
		cerebro = cauce
	} else {
		log.Aviso("sin configuración de modelos: Igor nace en modo script (%v)", err)
	}

	// Las manos: el registro completo de herramientas.
	registro := tools.NuevoRegistro()
	system.Registrar(registro)
	storage.Registrar(registro)
	urlJellyfin := os.Getenv("IGOR_JELLYFIN_URL")
	if urlJellyfin == "" {
		urlJellyfin = "http://127.0.0.1:8096"
	}
	services.Registrar(registro, urlJellyfin)
	raices := raicesArchivos(cfg)
	files.Registrar(registro, files.Raices(raices))
	brazo := &remote.Brazo{
		DestinoSSH:      os.Getenv("IGOR_SSH_DESTINO"),
		DirInstantaneas: getenv("IGOR_INSTANTANEAS_DIR", "/Igor/instantaneas"),
		Biblioteca:      os.Getenv("IGOR_BIBLIOTECA_IMMICH"),
		Local:           os.Getenv("IGOR_INSTANTANEAS_LOCAL") == "1",
		HuellaSSH:       os.Getenv("IGOR_SSH_HUELLA"),
		ArchivoHosts:    getenv("IGOR_SSH_KNOWN_HOSTS", filepath.Join(cfg.BaseDir, "data", "known_hosts")),
	}
	brazo.Registrar(registro)

	// La puerta: la ley determinista entre el plan y las manos.
	aprobaciones := security.NuevasAprobaciones()
	puerta := security.NuevaPuerta(security.PoliticaDeLaCasa(), aprobaciones)

	arena := brain.Presupuesto{
		VentanaTotal: cfg.Presupuesto.VentanaTotal,
		Reserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
		Regiones:     cfg.Presupuesto.Regiones,
	}
	arrend := NuevoArrendamiento()
	coordinador := NuevoCoordinador(cfg, log, mem, cerebro,
		planner.NuevoPlanificador(cerebro, registro, arena, ""), // la identidad la fija el coordinador abajo
		planner.NuevoEjecutor(registro, puerta, mem, log), brazo, arrend)
	// El planificador comparte la identidad que el coordinador leyó.
	planificador := planner.NuevoPlanificador(cerebro, registro, arena, coordinador.Identidad())
	coordinador.planificador = planificador

	cola := jobs.NuevaCola(mem)
	ctx, cancelar := context.WithCancel(context.Background())
	ig := &Igor{
		Cfg: cfg, Log: log, Memoria: mem,
		Cerebro: cerebro, ClienteQwen: cliente, Arrendamiento: arrend,
		URLJellyfin: urlJellyfin,
		Registro:    registro, Brazo: brazo, Puerta: puerta, Aprobaciones: aprobaciones,
		Planificador: planificador, Ejecutor: coordinador.ejecutor,
		Cola: cola, Coordinador: coordinador,
		cancelar: cancelar,
	}
	ig.Monitor = monitor.NuevoMonitor(log, ig.Salud, nil, 0)

	// Los procesos de fondo: trabajador, vigilias y monitor.
	trabajador := jobs.NuevoTrabajador(cola, ig.Ejecutor, log)
	ig.wg.Add(3)
	go func() { defer ig.wg.Done(); trabajador.Servir(ctx) }()
	go func() {
		defer ig.wg.Done()
		scheduler.NuevoPlanificadorConEstado(cola, scheduler.VigiliasDeLaCasa(), log,
			filepath.Join(cfg.DirDatos(), "vigilias.json")).Servir(ctx)
	}()
	go func() { defer ig.wg.Done(); ig.Monitor.Vigilar(ctx) }()

	if cauce != nil {
		ig.wg.Add(1)
		go func() { <-ctx.Done(); cauce.Cerrar(); ig.wg.Done() }()
	}

	log.Info("Igor está en pie: %d herramientas registradas", len(registro.Lista()))
	return ig, nil
}

// raicesArchivos decide dónde pueden mirar las herramientas de
// archivos: el disco de Igor y su propio directorio, o lo que el
// entorno IGOR_RAICES nombre (separado por dos puntos).
func raicesArchivos(cfg *Config) []string {
	if v := os.Getenv("IGOR_RAICES"); v != "" {
		return strings.Split(v, ":")
	}
	raices := []string{cfg.BaseDir}
	if cfg.DiscoDeIgor != "" {
		raices = append(raices, cfg.DiscoDeIgor)
	}
	return raices
}

func getenv(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}

// Cerrar apaga a Igor en orden: se detienen las vigilias y el
// trabajador, se agota el cauce del cerebro y se cierra la memoria.
func (i *Igor) Cerrar() {
	i.Log.Info("Igor se acuesta: apagado ordenado")
	i.cancelar()
	i.wg.Wait()
	_ = i.Memoria.Cerrar()
	_ = i.Log.Cerrar()
}
