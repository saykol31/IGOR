// Arranque y apagado ordenado de todos los servicios internos.
package core

import (
	"context"
	"fmt"
	"igor/internal/utilidades"
	"os"
	"path/filepath"
	"strings"

	"igor/internal/brain"
	"igor/internal/contador"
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
	if err := utilidades.AsegurarDirectorioPrivado(cfg.DirDatos()); err != nil {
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

	// La memoria Markdown y el conocimiento entran al arrancar
	// (M-01, M-02, y el fallo de sincronización del
	// 2026-12-04): la sincronización importa los archivos
	// de hechos e indexa el documento contextual, el diario
	// DAILY/ reflejará lo que Igor aprenda, y los documentos
	// de knowledge/ quedan indexados para la búsqueda. Lo
	// que Esequiel escribe a mano, Igor lo sabe.
	mem.FijarDiario(filepath.Join(cfg.DirMemoria(), "DAILY"))
	sincronizarMemoriaMarkdown(context.Background(), mem, cfg.DirMemoria(), log)
	ingerirConocimiento(context.Background(), mem, filepath.Join(cfg.BaseDir, "knowledge"), log)

	// El dataset de ejemplos (la pieza del dataset): el
	// archivo donde lo que Esequiel marca como bueno se
	// guarda para el adaptador del futuro. Abrirlo relee lo
	// ya guardado: la deduplicación sobrevive a los
	// reinicios, y su cuenta se rinde al arrancar.
	ds, err := memory.AbrirDataset(filepath.Join(cfg.DirDatos(), "dataset.jsonl"))
	if err != nil {
		return nil, fmt.Errorf("abrir el dataset: %w", err)
	}
	if ds.Total() > 0 {
		log.Info("dataset: %d ejemplos guardados", ds.Total())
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
		// El adaptador declarado se rinde en el arranque (M-03):
		// la declaración ya no es letra muerta que nadie lee.
		if cfgModelos.AdaptadorArchivo != "" {
			log.Info("adaptador LoRA: %s en %s (lo carga llama.cpp al arrancar con --lora)", cfgModelos.AdaptadorArchivo, cfgModelos.AdaptadorLoRA.Ruta)
		} else {
			log.Info("adaptador LoRA: declarado en %s, aún sin archivo; el modo de la casa vive en los archivos", cfgModelos.AdaptadorLoRA.Ruta)
		}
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
		DirInstantaneas: utilidades.Getenv("IGOR_INSTANTANEAS_DIR", "/Igor/instantaneas"),
		Biblioteca:      os.Getenv("IGOR_BIBLIOTECA_IMMICH"),
		Local:           os.Getenv("IGOR_INSTANTANEAS_LOCAL") == "1",
		HuellaSSH:       os.Getenv("IGOR_SSH_HUELLA"),
		ArchivoHosts:    utilidades.Getenv("IGOR_SSH_KNOWN_HOSTS", filepath.Join(cfg.BaseDir, "data", "known_hosts")),
		LlaveSSH:        os.Getenv("IGOR_SSH_LLAVE"),
		URLJellyfin:     urlJellyfin,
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
	arena.ResumidorCtx = brain.ResumidorConCerebroCtx(cerebro)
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
		Cfg: cfg, Log: log, Memoria: mem, Dataset: ds,
		Cerebro: cerebro, ClienteQwen: cliente, Arrendamiento: arrend,
		URLJellyfin: urlJellyfin,
		Registro:    registro, Brazo: brazo, Puerta: puerta, Aprobaciones: aprobaciones,
		Planificador: planificador, Ejecutor: coordinador.ejecutor,
		Cola: cola, Coordinador: coordinador,
		cancelar: cancelar,
	}
	coordinador.FijarDataset(ds)

	// El cerebro primitivo (rebanada 4): el arranque lo
	// construye del entorno, como el brazo — la variable
	// IGOR_PRIMITIVO_PESOS nombra el archivo de pesos; sin
	// nombre o con pesos que no cargan, el servicio nace
	// ausente y se declara por la bitácora: la casa sigue
	// por médula, como hasta hoy, sin cambiar de conducta.
	rutaPrimitivo := os.Getenv("IGOR_PRIMITIVO_PESOS")
	primitivo := brain.NuevoServicioPrimitivo(rutaPrimitivo)
	coordinador.FijarPrimitivo(primitivo)
	primitivo.Iniciar()
	if primitivo.Presente() {
		log.Info("cerebro primitivo: presente (pesos %s)", rutaPrimitivo)
	} else {
		log.Aviso("cerebro primitivo: ausente; la casa sigue por médula")
	}
	ig.Monitor = monitor.NuevoMonitor(log, ig.Salud, nil, 0)
	// La vigía del contador de la corriente: nace solo si el
	// entorno nombra el binario (IGOR_CONTADOR_BIN y su
	// familia); sin contador configurado no hay vigía, y el
	// arranque sigue sin ella.
	if cfgContador := contador.ConfigDesdeEntorno(); cfgContador.Bin != "" {
		ig.VigiaContador = monitor.NuevaVigiaContador(log,
			func(ctx context.Context) (contador.Informe, error) {
				// Cada lectura se alimenta primero de la
				// Legion: el brazo trae la copia vigente
				// del CSV y la deja en la ruta local que
				// el contador come (contador_datos.go).
				sincronizarDatosCorriente(ctx, brazo, cfgContador.CSV, log)
				// La ventana guardada por fallo de Esequiel
				// manda sobre la del entorno, también en
				// el aviso: nuevo ciclo, nuevo cálculo.
				cfg := cfgContador
				if ini, fin, ok := ventanaCicloGuardada(ctx, mem); ok {
					cfg.Inicio, cfg.Fin = ini, fin
				}
				return contador.Leer(ctx, cfg)
			}, 0)
		log.Info("vigía del contador en pie: %s", cfgContador.Bin)
	}

	// Los procesos de fondo: trabajador, vigilias y monitor.
	trabajador := jobs.NuevoTrabajador(cola, ig.Ejecutor, log)
	trabajador.FijarCiclo(planificador)
	ig.wg.Add(3)
	go func() { defer ig.wg.Done(); trabajador.Servir(ctx) }()
	go func() {
		defer ig.wg.Done()
		scheduler.NuevoPlanificadorConEstado(cola, scheduler.VigiliasDeLaCasa(), log,
			filepath.Join(cfg.DirDatos(), "vigilias.json")).Servir(ctx)
	}()
	go func() { defer ig.wg.Done(); ig.Monitor.Vigilar(ctx) }()
	if ig.VigiaContador != nil {
		ig.wg.Add(1)
		go func() { defer ig.wg.Done(); ig.VigiaContador.Vigilar(ctx) }()
	}

	// El vigía de la red (fallo del 2026-12-04): cada
	// cinco minutos juzga el censo nuevo contra la
	// libreta de HOUSE.md y avisa si alguien desconocido
	// se conectó. Sin brazo no hay censos: la ronda lo
	// comprueba y calla.
	ig.wg.Add(1)
	go func() { defer ig.wg.Done(); ig.Coordinador.VigilarRed(ctx, cfg.DirMemoria()) }()

	// El vigía de partes (fallo del 2026-12-10, capa
	// reverberante): juzga la edad de los partes al
	// arrancar y cada hora; parte viejo propone su
	// ingreso y espera el fallo, nunca ingresa solo.
	ig.wg.Add(1)
	go func() { defer ig.wg.Done(); ig.Coordinador.VigilarPartes(ctx) }()

	// El vigía del correo (fallo del 2026-12-10, piso 2
	// del circuito del correo): remitente desconocido
	// con 5 correos en 7 días propone su clasificación
	// y espera el fallo; la libreta es REMITENTES.md.
	ig.wg.Add(1)
	go func() { defer ig.wg.Done(); ig.Coordinador.VigilarCorreo(ctx, cfg.DirMemoria()) }()

	// El parte de correo de las 8:30 (fallo 2026-12-15):
	// cada mañana, por el difusor/outbox de siempre, el
	// resumen medular con lo importante. Una vez al día,
	// America/Chicago, sin duplicar al reiniciar.
	ig.wg.Add(1)
	go func() { defer ig.wg.Done(); ig.Coordinador.VigilarParteCorreo830(ctx) }()

	if cauce != nil {
		ig.wg.Add(1)
		go func() { <-ctx.Done(); cauce.Cerrar(); ig.wg.Done() }()
	}

	log.Info("Igor está en pie: %d herramientas registradas", len(registro.Lista()))
	return ig, nil
}

// sincronizarMemoriaMarkdown aplica el fallo de
// sincronización de la memoria (2026-12-04): al arrancar,
// MEMORY.md, HOUSE.md y DECISIONS.md entran como hechos
// — lo que Esequiel escribe a mano, Igor lo sabe, y cada
// hecho guarda de qué archivo vino —. EXPERIENCES.md
// entra como documento contextual: indexado entero para
// recuperarlo cuando una conversación lo pida, nunca
// deshecho en hechos sueltos. TASKS.md no se importa: es
// histórico humano-solo; la autoridad de las tareas
// vivas es la base SQLite, no ese archivo.
func sincronizarMemoriaMarkdown(ctx context.Context, mem *memory.Almacen, dirMemoria string, log *Bitacora) {
	for _, nombre := range []string{"MEMORY.md", "HOUSE.md", "DECISIONS.md"} {
		n, err := mem.ImportarMD(ctx, filepath.Join(dirMemoria, nombre))
		if err != nil {
			log.Aviso("memoria: importar %s: %v", nombre, err)
		} else if n > 0 {
			log.Info("memoria: %d líneas leídas de %s", n, nombre)
		}
	}
	if crudo, err := os.ReadFile(filepath.Join(dirMemoria, "EXPERIENCES.md")); err == nil && len(crudo) > 0 {
		if err := mem.IndexarDocumento(ctx, "EXPERIENCES.md", string(crudo)); err != nil {
			log.Aviso("memoria: indexar EXPERIENCES.md: %v", err)
		} else {
			log.Info("memoria: EXPERIENCES.md indexado como documento contextual")
		}
	}
}

// ingerirConocimiento mete los documentos de knowledge/ en el
// índice de búsqueda (M-02): .md y .txt, solo la primera
// planta. Sin carpeta o sin documentos, no pasa nada.
func ingerirConocimiento(ctx context.Context, mem *memory.Almacen, dir string, log *Bitacora) {
	entradas, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	n := 0
	for _, e := range entradas {
		if e.IsDir() {
			continue
		}
		nombre := e.Name()
		if !strings.HasSuffix(nombre, ".md") && !strings.HasSuffix(nombre, ".txt") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, nombre))
		if err != nil {
			continue
		}
		if err := mem.IndexarDocumento(ctx, nombre, string(b)); err == nil {
			n++
		}
	}
	if n > 0 {
		log.Info("conocimiento: %d documentos indexados desde knowledge/", n)
	}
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

// Cerrar apaga a Igor en orden: se detienen las vigilias y el
// trabajador, se agota el cauce del cerebro y se cierra la memoria.
func (i *Igor) Cerrar() {
	i.Log.Info("Igor se acuesta: apagado ordenado")
	if i.Coordinador != nil {
		i.Coordinador.DetenerPrimitivo()
	}
	i.cancelar()
	if i.Coordinador != nil {
		i.Coordinador.DetenerIngreso()
	}
	i.wg.Wait()
	_ = i.Memoria.Cerrar()
	_ = i.Log.Cerrar()
}
