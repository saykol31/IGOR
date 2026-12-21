// Coordina cerebro, planificador, herramientas y memoria.
package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"

	"igor/internal/brain"
	"igor/internal/contrato"
	"igor/internal/fotos"
	"igor/internal/memory"
	"igor/internal/monitor"
	"igor/internal/planner"
	"igor/internal/tools/remote"
)

// Coordinador es el cerebelo de la casa: recibe peticiones e
// instantáneas y las mueve por el ciclo completo — observar,
// interpretar, recordar, decidir, ejecutar, verificar, registrar.
type Coordinador struct {
	cfg          *Config
	log          *Bitacora
	memoria      *memory.Almacen
	cerebro      brain.Cerebro
	planificador *planner.Planificador
	ejecutor     *planner.Ejecutor
	brazo        BrazoCasa
	arena        brain.Presupuesto
	identidad    string

	mu              sync.Mutex
	conversaciones  map[string]int64   // canal|persona → conversación en curso (M-04)
	ultimaInst      *Instantanea       // última instantánea procesada (para diferencias)
	corridaFotos    bool               // una corrida de ingreso en marcha (ruta de ejecución)
	cancelarCorrida context.CancelFunc // el freno de esa corrida (C-03): lo guarda quien la lanza
	corridaWG       sync.WaitGroup     // la corrida entera, lanzamiento incluido: Cerrar la espera
	ingresoCerrado  bool               // apagando: ninguna corrida nueva nace

	// El arrendamiento del cerebro (R-5): qué extremo de Qwen es
	// el cerebro con autoridad y con qué época escribe.
	arrend *Arrendamiento
	// La época se lee y se escribe desde caminos que corren
	// en paralelo (peticiones, ciclos, instantáneas): es
	// atómica, no un entero desnudo (G).
	epoca atomic.Uint64

	// avisador es el difusor del flujo 2 (R-6): por él salen las
	// alertas de las instantáneas, como las del monitor. Se lee
	// y se fija bajo muAvisador (C-07): el difusor se conecta
	// después del arranque, con los servicios ya corriendo.
	avisador   monitor.Avisador
	muAvisador sync.RWMutex

	// El dataset de ejemplos (la pieza del dataset): lo que
	// Esequiel marca como bueno queda guardado para el
	// adaptador del futuro. Se conecta al arrancar
	// (FijarDataset); sin él, marcar devuelve error.
	dataset *memory.Dataset

	// El servicio del cerebro primitivo (rebanada 4): la
	// formación reticular es su única puerta. Se conecta
	// al arrancar (FijarPrimitivo); sin él, todo
	// acontecimiento cae al respaldo de la médula.
	primitivo *brain.ServicioPrimitivo
}

// NuevoCoordinador crea el coordinador y lee la identidad de la
// memoria: Igor no recuerda quién es, lo relee en cada arranque.
func NuevoCoordinador(cfg *Config, log *Bitacora, m *memory.Almacen, cerebro brain.Cerebro,
	pl *planner.Planificador, ej *planner.Ejecutor, brazo BrazoCasa, arrend *Arrendamiento) *Coordinador {
	arena := brain.Presupuesto{
		VentanaTotal: cfg.Presupuesto.VentanaTotal,
		Reserva:      cfg.Presupuesto.Techo("respuesta_reserva_intocable"),
		Regiones:     cfg.Presupuesto.Regiones,
	}
	// La ventana resume lo que no cabe (B-01): con el cerebro
	// como resumidor; sin cerebro, recorta con marca.
	arena.ResumidorCtx = brain.ResumidorConCerebroCtx(cerebro)
	if arena.Reserva <= 0 {
		arena.Reserva = 256
	}
	if arena.VentanaTotal <= 0 {
		arena.VentanaTotal = 4096
	}
	return &Coordinador{
		cfg: cfg, log: log, memoria: m, cerebro: cerebro,
		planificador: pl, ejecutor: ej, brazo: brazo, arrend: arrend,
		arena: arena, identidad: leerIdentidad(cfg.DirMemoria()),
		conversaciones: map[string]int64{},
	}
}

// leerIdentidad compone la identidad desde memory/: IDENTITY.md y
// el extracto operativo de PERSONALITY.md. Si falta el archivo,
// Igor nace con una identidad mínima declarada, no inventada.
func leerIdentidad(dirMemoria string) string {
	var partes []string
	if b, err := os.ReadFile(filepath.Join(dirMemoria, "IDENTITY.md")); err == nil {
		partes = append(partes, string(b))
	}
	if b, err := os.ReadFile(filepath.Join(dirMemoria, "PERSONALITY.md")); err == nil {
		partes = append(partes, extractoPersonalidad(string(b)))
	}
	if len(partes) == 0 {
		return "Eres Igor, el mayordomo de esta casa. Sirves a Esequiel. Nada irreversible sin su autorización."
	}
	return strings.Join(partes, "\n\n")
}

// extractoPersonalidad toma del perfil las secciones operativas
// (el equilibrio y la frase operativa), que son las que caben en
// la región de identidad de la arena.
func extractoPersonalidad(perfil string) string {
	lineas := strings.Split(perfil, "\n")
	var fuera []string
	dentro := false
	for _, l := range lineas {
		if titulo, esSeccion := tituloDeSeccion(l); esSeccion {
			t := strings.ToLower(titulo)
			dentro = strings.Contains(t, "equilibrio") || strings.Contains(t, "frase operativa") ||
				strings.Contains(t, "principios") || strings.Contains(t, "estilo")
		}
		if dentro {
			fuera = append(fuera, l)
		}
	}
	if len(fuera) == 0 {
		return perfil
	}
	return strings.Join(fuera, "\n")
}

// tituloDeSeccion reconoce los encabezados del perfil:
// «## Título» de markdown y «N. TÍTULO EN MAYÚSCULAS» del
// PERSONALITY.md real — sin lo segundo el extractor no
// encontraba ninguna sección y devolvía el perfil entero,
// y la identidad desbordaba su región siempre (medias
// repasada 2026-12-15).
func tituloDeSeccion(linea string) (string, bool) {
	if strings.HasPrefix(linea, "## ") {
		return linea[3:], true
	}
	i := 0
	for i < len(linea) && linea[i] >= '0' && linea[i] <= '9' {
		i++
	}
	if i == 0 || i+1 >= len(linea) || linea[i] != '.' {
		return "", false
	}
	titulo := strings.TrimSpace(linea[i+1:])
	letras, mayusculas := 0, 0
	for _, r := range titulo {
		if r >= 'A' && r <= 'Z' || r > 127 && strings.ToUpper(string(r)) == string(r) && strings.ToLower(string(r)) != string(r) {
			letras++
			mayusculas++
		} else if r >= 'a' && r <= 'z' {
			letras++
		}
	}
	// Encabezado numerado: título corto y en mayúsculas en
	// su mayor parte; una lista numerada de frases no lo es.
	if letras < 4 || mayusculas*2 < letras || len([]rune(titulo)) > 80 {
		return "", false
	}
	return titulo, true
}

// conversacionDe devuelve (o abre) la conversación de un
// interlocutor en un canal (M-04): la clave es canal y
// persona. Por «api» entran Esequiel y Muse, y compartir la
// conversación mezclaba el historial reciente de uno en el
// contexto del otro; cada quien tiene la suya.
//
// El mapa es solo la caché del proceso: al fallar, el hilo
// se resucita de la memoria antes de abrir uno nuevo (M).
// Sin esto, cada reinicio partía la conversación — el
// historial persistía en SQLite, pero la ventana reciente
// nacía vacía y el hilo vivo era otro.
func (c *Coordinador) conversacionDe(ctx context.Context, pet Peticion) int64 {
	clave := pet.Canal + "|" + pet.Quien
	c.mu.Lock()
	defer c.mu.Unlock()
	if id, ok := c.conversaciones[clave]; ok {
		return id
	}
	if id, ok, err := c.memoria.UltimaConversacion(ctx, clave); err == nil && ok {
		c.conversaciones[clave] = id
		return id
	}
	id, err := c.memoria.NuevaConversacion(ctx, clave)
	if err != nil {
		c.log.Error("coordinador: abrir conversación: %v", err)
		return 0
	}
	c.conversaciones[clave] = id
	return id
}

// Atender responde a una petición conversacional. Es el flujo 1
// completo: la petición ya viene autenticada; aquí se interpreta,
// se pasa por la puerta si actúa, se registra y se responde.
// epocaRespuesta lleva en el contexto la época del cerebro
// que produjo ESTA respuesta (medias repasada): la época no
// es una global compartida que otro camino mueve entre el
// pensamiento y la escritura. Sin cerebro (medular/script)
// queda en cero y la respuesta es de la casa.
type claveEpocaRespuesta struct{}
type epocaRespuesta struct{ epoca uint64 }

func (c *Coordinador) Atender(ctx context.Context, pet Peticion, texto string) (string, error) {
	epocaDeEsta := &epocaRespuesta{}
	ctx = context.WithValue(ctx, claveEpocaRespuesta{}, epocaDeEsta)
	convID := c.conversacionDe(ctx, pet)
	if convID != 0 {
		_, _ = c.memoria.AnotarMensaje(ctx, convID, "usuario", texto)
	}
	respuesta, err := c.responder(ctx, pet, convID, texto)
	if err != nil {
		return "", err
	}
	// Libro contable RAA (rebanada 1, 2026-12-14): toda
	// interacción atendida deja asiento crudo sin puntuar;
	// no cambia la respuesta ni la conducta.
	c.anotarLibroRAA(ctx, pet, texto, respuesta)
	if convID != 0 {
		// La época de ESTA respuesta, la que aseguró el
		// cerebro que la produjo: otro camino que mueva
		// la global no la reescribe ni la bloquea.
		epoca := epocaDeEsta.epoca
		switch {
		case epoca == 0:
			// Sin cerebro que haya hablado (modo script), no
			// hay época que cercar: la respuesta es de la casa.
			_, _ = c.memoria.AnotarMensaje(ctx, convID, "igor", respuesta)
		case c.arrend != nil && !c.arrend.Vigente(epoca):
			// La época ya no está vigente (C-06): el
			// arrendamiento caducó o el titular cambió. La
			// memoria no puede consultar el arrendamiento
			// sin un ciclo de paquetes, así que igualdad y
			// caducidad se comprueban aquí, en el punto de
			// escritura: las palabras de un cerebro relevado
			// no se anotan por ninguna vía.
			c.log.Aviso("coordinador: respuesta no anotada: la época %d ya no está vigente", epoca)
		default:
			// Las palabras del cerebro escriben con su época
			// (R-5): si ya fue relevado, la memoria las rechaza.
			if _, err := c.memoria.AnotarMensajeConEpoca(ctx, epoca, convID, "igor", respuesta); err != nil {
				c.log.Aviso("coordinador: respuesta no anotada: %v", err)
			}
		}
	}
	return respuesta, nil
}

// responder decide el camino: lo cerrado va a regla; lo abierto,
// al cerebro; sin cerebro, modo script con informe seco marcado.
func (c *Coordinador) responder(ctx context.Context, pet Peticion, convID int64, texto string) (string, error) {
	minusculas := strings.ToLower(texto)
	// Sombra de ruta (rebanada 1, 2026-12-14): anota la
	// ruta que habría tomado; no cambia comportamiento.
	c.anotarSombraRuta(pet, texto)
	// La nota dictada va antes que las demás rutas: lo
	// que sigue al «anota» es cuerpo de nota, no una
	// orden — un «anota: revisa la casa» anota esa
	// frase, no revisa nada. La escribe el sistema, con
	// su sello y su fuente, y la confirmación trae la
	// nota entera: lo que quedó escrito, a la vista.
	if cuerpo, pedida := notaPedida(texto); pedida {
		if cuerpo == "" {
			return "Sin texto no hay nota: dime qué anoto.", nil
		}
		fuente := ""
		switch pet.Quien {
		case QuienEsequiel:
			fuente = "de Esequiel"
		case QuienMuse:
			fuente = "de Muse"
		default:
			return "Sin identidad demostrada no anoto: la nota llevaría un dueño falso.", nil
		}
		nota, err := c.AnotarNota(ctx, fuente, cuerpo)
		if err != nil {
			return "", err
		}
		return "Anotado. " + nota, nil
	}
	// Marcar correo leído (fallo 2026-12-15): orden y
	// aprobación son ruta medular con lote nombrado y
	// puerta; el motor no inventa la prohibición ni marca.
	// Nuevo ciclo de corriente (fallo 2026-12-20):
	// Esequiel dicta inicio y fin, Igor propone y solo
	// con su aprobación cambia la ventana y recalcula.
	if respuesta, atendido := c.rutaNuevoCiclo(ctx, pet, minusculas); atendido {
		return respuesta, nil
	}
	if respuesta, atendido := c.rutaMarcarCorreo(ctx, pet, minusculas); atendido {
		return respuesta, nil
	}
	// Qué dice un remitente (fallo de Esequiel,
	// 2026-12-20): resume solo su correo más reciente, con
	// el cuerpo cercado como dato; nunca literal. Si el
	// término no casa con un remitente y la pregunta no
	// nombró el correo, no secuestra la frase.
	if termino, pide := pideResumenCorreoRemitente(minusculas); pide {
		if respuesta, atendido := c.rutaResumenCorreoRemitente(ctx, termino, pet.Quien, resumenCorreoExplicito(minusculas)); atendido {
			return respuesta, nil
		}
	}
	// Quiénes escribieron hoy (fallo de Esequiel,
	// 2026-12-20): remitentes agrupados en vivo desde su
	// buzón, antes de captura, ficha y motor.
	if pideRemitentesCorreoHoy(minusculas) {
		return c.respuestaRemitentesCorreoHoy(ctx, pet.Quien), nil
	}
	// La captura de hechos dictados: el dueño cuenta un
	// hecho sin decir «anota» y la médula propone
	// guardarlo; escribe solo con su «bien» (fallo del
	// 2026-12-11: Atlas contado y no escrito).
	if respuesta, capturado := c.capturarDictado(ctx, pet, texto, minusculas); capturado {
		return respuesta, nil
	}
	// Cero inventado (2026-12-15): si el parte vigente no se
	// puede leer, el hueco se dice; no cae al cerebro ni se
	// disfraza de «aún no hay parte».
	if hueco := c.huecoParteIlegible(ctx, minusculas); hueco != "" {
		return hueco, nil
	}
	// Búsqueda por remitente antes que conteo, ficha y
	// revisión (fallo de campo 2026-12-16, Killough): la
	// mano lista en vivo y filtra; si falla se declara,
	// sin caer al motor ni a la ficha del parte.
	if termino, busca := busquedaCorreoRemitente(minusculas); busca {
		if !identidadCorreoValida(pet.Quien) {
			return "El correo solo lo leen Esequiel o Muse con delegación registrada.", nil
		}
		resp, err := c.buscarCorreoRemitente(ctx, termino, pet.Quien)
		if err != nil {
			return "No pude buscar el correo de «" + termino + "» con la mano: " + err.Error() + ". No te doy el parte del conteo en su lugar.", nil
		}
		return resp, nil
	}
	// Correo nuevo de hoy (fallo de Esequiel, 2026-12-20):
	// cuenta en vivo y respuesta corta natural, antes de
	// ficha, descerebrado y parte entero.
	if pideCorreoNuevoHoy(minusculas) {
		return c.respuestaCorreoNuevoHoy(ctx, pet.Quien), nil
	}
	// Correo sin leer (fallo de Esequiel, 2026-12-20):
	// cuenta en vivo y respuesta corta natural, sin
	// parte entero ni andamiaje interno.
	if pideCorreoSinLeer(minusculas) {
		return c.respuestaCorreoSinLeer(ctx, pet.Quien), nil
	}
	// Total de su buzón (fallo de Esequiel, 2026-12-20):
	// cuenta en vivo solo ezekiel, no la suma de la casa
	// desde la ficha vieja.
	if pideCorreoTotal(minusculas) {
		return c.respuestaCorreoTotal(ctx, pet.Quien), nil
	}
	// Rebanada 5 (2026-12-14): descerebrado honesto. Sin
	// motor primario ni secundario, reflejo declarado con
	// la frase textual; con motor, no intercepta nada.
	if respuesta, descerebrado := c.reflejoDescerebrado(ctx, pet, texto, minusculas); descerebrado {
		return respuesta, nil
	}
	// Rebanada 3 (2026-12-14): ficha como dato. Doctrina
	// va motor-solo sin robo medular; parte-estado sube
	// la ficha como dato y el motor la dice. Sin motor o
	// confianza baja, camino de siempre.
	if respuesta, interceptado := c.rutaFichaDato(ctx, pet, convID, texto, minusculas); interceptado {
		return respuesta, nil
	}
	// Lo cerrado: la revisión de la casa es siempre el mismo plan.
	// Pero «revisa el correo…» es del correo: si el texto
	// pide el parte diario o la cuenta, la revisión no lo
	// secuestra y cae a su ruta de correo, más abajo
	// (bajas familia 2, 2026-12-15).
	if (strings.Contains(minusculas, "revisa") || strings.Contains(minusculas, "revisión") ||
		strings.Contains(minusculas, "estado de la casa") || strings.Contains(minusculas, "cómo está la casa") ||
		strings.Contains(minusculas, "como esta la casa")) &&
		!pideParteDiarioCorreo(minusculas) && !preguntaDeCorreo(minusculas) {
		inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanRevisionCasa())
		return inf.Texto(), nil
	}
	// Lo cerrado también: el estado de un servicio de la casa
	// se consulta, no se delibera. Sin esta ruta, la pregunta
	// caía al cerebro, que al responder no ejecuta herramientas
	// y contestaba de la conversación — así nació el informe
	// inventado de Jellyfin (2026-12-03).
	// El conteo de las fotos: su respuesta vive en el parte
	// vigente que el ciclo de inventarios fija al procesar
	// — un solo estado que pisa al anterior —, no en la
	// pila de informes de la memoria, donde cada búsqueda
	// cose un parte distinto (fallo del 2026-12-04). Desde
	// la cirugía del 2026-12-05 la ruta es MEDULAR, como
	// el reloj: el parte se dice tal cual, sin pasar por
	// el cerebro — cuando el cerebro lo «expresaba»,
	// llegó a negar que el parte existiera, dos veces,
	// con una doctrina inventada sobre inventarios. Y
	// sin parte, la verdad de script: aún no lo hay y
	// cómo nace — nunca la doctrina del cerebro.
	if preguntaDeFotos(minusculas) {
		if parte, err := c.memoria.Estado(ctx, "fotos"); err == nil {
			if parte != "" {
				return parte, nil
			}
			return "Aún no hay un parte vigente de fotos: se fija cuando se procesa un inventario de la biblioteca.", nil
		}
	}
	// El contenido de Jellyfin: su respuesta vive en el
	// parte vigente del multimedia, como el conteo de
	// fotos — la ruta es medular (cirugía del reloj del
	// 2026-12-05): el parte se dice tal cual, y sin parte,
	// la verdad de script. Es el territorio donde la mano
	// ejecutora va a trabajar: ahí el cerebro no expresa
	// ni niega — el dato fijado manda.
	if preguntaDeMultimedia(minusculas) {
		if parte, err := c.memoria.Estado(ctx, "multimedia"); err == nil {
			if parte != "" {
				return parte, nil
			}
			return "Aún no hay un parte vigente del multimedia de Jellyfin: se fija cuando el recolector inventaría su catálogo y se procesa.", nil
		}
	}
	// La cuenta del correo: su respuesta vive en el
	// parte vigente del correo, como el conteo de fotos
	// — la ruta es medular: el parte se dice tal cual, y
	// sin parte, la verdad de script. Nació del fallo
	// del 2026-12-10: sin mano ni parte, el cerebro
	// inventó que el servidor de correo no existía.
	// Las actualizaciones pendientes: el parte vigente
	// las cuenta con los índices frescos (fallo del
	// 2026-12-11: sin refresco decía 5 y eran 22).
	if preguntaDeActualizaciones(minusculas) {
		if parte, err := c.memoria.Estado(ctx, "actualizaciones"); err == nil {
			if parte != "" {
				return parte, nil
			}
			return "Aún no hay un parte vigente de actualizaciones: se fija cuando la mano refresca los índices y cuenta.", nil
		}
	}
	// Los ojos: quién está delante se dice tal cual,
	// sin motor (fallo del 2026-12-11: verborrea con
	// el nombre delante).
	if respuesta, esDeOjos := respuestaDeOjos(pet, texto, minusculas); esDeOjos {
		return respuesta, nil
	}
	// Manos completas del correo (fallo 2026-12-14):
	// pedir remitentes, asuntos o el parte diario no es
	// pedir la cuenta: la mano lista en vivo y la médula
	// dice el parte con importancia, sin motor.
	if pideParteDiarioCorreo(minusculas) {
		if !identidadCorreoValida(pet.Quien) {
			return "El correo solo lo leen Esequiel o Muse con delegación registrada.", nil
		}
		parte, err := c.ParteDiarioCorreo(ctx, "ezekiel", pet.Quien)
		if err != nil {
			// La mano falló: se declara. Caer al motor aquí
			// era la falla del 2026-12-15: números viejos
			// con fecha falsa.
			return "No pude leer el correo con la mano: " + err.Error() + ". No te doy números de memoria.", nil
		}
		return parte, nil
	}
	if preguntaDeCorreo(minusculas) {
		if parte, err := c.memoria.Estado(ctx, "correo"); err == nil {
			if parte != "" {
				return parte, nil
			}
			return "Aún no hay un parte vigente del correo: se fija cuando la mano cuenta los buzones y se procesa.", nil
		}
	}
	// La salida de qBittorrent: cirugía del reloj del
	// 2026-12-10. La IP de salida es volátil y el
	// cerebro, sin el dato delante, inventaba una
	// dirección local en cada batería. La ruta es
	// medular: la sonda mide y la médula dice.
	if preguntaDeTunel(minusculas) {
		return c.respuestaDeTunel(ctx), nil
	}
	// La presencia en la red: su respuesta vive en el
	// parte vigente del censo, como el conteo de fotos
	// y el catálogo de Jellyfin — la ruta es medular
	// (cirugía del reloj del 2026-12-05): el parte se
	// refresca en cada lectura y se dice tal cual; sin
	// parte, la verdad de script. El censo solo lista a
	// los que respondieron: el parte no concluye nada
	// sobre los ausentes, y la médula tampoco.
	if preguntaDeCenso(minusculas) {
		if parte, err := c.estadoDeCenso(ctx); err == nil {
			if parte != "" {
				return parte, nil
			}
			return "Aún no hay un parte vigente del censo de red: se fija cuando el recolector barre la red y se procesa.", nil
		}
	}
	// El consumo de la corriente: su respuesta vive en
	// el parte vigente del consumo, como el conteo de
	// fotos, el catálogo de Jellyfin y el censo de red
	// — la ruta es medular (cirugía del reloj del
	// 2026-12-05): el parte se refresca en cada lectura
	// trayendo el CSV por el brazo y se dice tal cual;
	// sin parte, la verdad de script. La vigía del
	// contador sigue hablando solo por guardas; esta es
	// la boca que le faltaba, y los números salen del
	// archivo, nunca del modelo.
	if preguntaDeConsumo(minusculas) {
		if parte, err := c.estadoDeConsumo(ctx); err == nil {
			if parte != "" {
				return respuestaConsumo(minusculas, parte), nil
			}
			return "Aún no hay un parte vigente del consumo de la corriente.", nil
		}
	}
	// Un servicio concreto nombrado: su estado se lee con
	// la misma mano cerrada, pero lo expresa el cerebro
	// desde la observación — la línea de ese servicio en
	// su ventana —, no el informe entero (fallo del
	// 2026-12-04: «no quiero un informe completo; quiero
	// que sea capaz de expresar uno en concreto a través
	// del motor de Qwen»). Sin cerebro, la degradación
	// honesta es la línea sola.
	if clave, ok := servicioNombrado(minusculas); ok && !esPreguntaDeDato(minusculas) {
		inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanServicios())
		if linea := lineaDelServicio(inf.Texto(), clave); linea != "" {
			if clave == "jellyfin" {
				// Cirugía del reloj (2026-12-05): la línea
				// de Jellyfin se dice tal cual, sin pasar
				// por el cerebro — su estado es un dato del
				// territorio de la mano ejecutora, no una
				// expresión. Los demás servicios se siguen
				// expresando como se falló el 2026-12-04.
				return linea, nil
			}
			if c.cerebro != nil {
				if _, despierto := c.cerebro.Salud(ctx); despierto {
					return c.pensarRespuestaObs(ctx, convID, texto, linea)
				}
			}
			return linea, nil
		}
		return inf.Texto(), nil
	}
	if nombraServicioDeLaCasa(minusculas) && !esPreguntaDeDato(minusculas) {
		inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanServicios())
		return inf.Texto(), nil
	}
	// Lo abierto: el cerebro interpreta con la arena repartida.
	if c.cerebro != nil {
		if _, despierto := c.cerebro.Salud(ctx); despierto {
			return c.pensarRespuesta(ctx, convID, texto)
		}
	}
	// Degradación honesta: Qwen caído → modo script, informe seco.
	c.log.Aviso("coordinador: cerebro no disponible; modo script")
	inf := c.ejecutor.Ejecutar(ctx, pet, planner.PlanRevisionCasa())
	return "Sin cerebro, informe básico.\n" + inf.Texto(), nil
}

// pideParteDiarioCorreo dice si el texto pide las manos
// del correo: remitentes, asuntos, la lista, los últimos
// o el parte diario. Es el mismo predicado que guarda la
// revisión de la casa de secuestrar un «revisa el correo».
func pideParteDiarioCorreo(minusculas string) bool {
	if !contienePalabra(minusculas, "correo", "correos", "buzón", "buzon", "buzones") {
		return false
	}
	// Orden de enviar/escribir no es pedir el parte:
	// «envía el resumen por correo» va por otra ruta.
	if contienePalabra(minusculas, "envía", "envia", "manda", "escribe", "redacta") {
		return false
	}
	return strings.Contains(minusculas, "parte diario") ||
		contienePalabra(minusculas, "resumen", "resumir", "resúmeme", "resumeme",
			"importante", "importantes", "novedades", "remitente", "remitentes",
			"asunto", "asuntos", "lista", "últimos", "ultimos")
}

// palabrasDe parte el texto (ya en minúsculas) en palabras:
// letras y dígitos pegados; todo lo demás separa. Es la
// normalización que hay: no se pliegan acentos.
func palabrasDe(minusculas string) []string {
	return strings.FieldsFunc(minusculas, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
}

// contienePalabra dice si alguna de las palabras aparece
// entera, no como substring de otra: «llamada» no es
// «llama», «tipo» no es «ip», «credencial» no es «red»
// (bajas familia 2, 2026-12-15).
func contienePalabra(minusculas string, palabras ...string) bool {
	for _, palabra := range palabrasDe(minusculas) {
		for _, buscada := range palabras {
			if palabra == buscada {
				return true
			}
		}
	}
	return false
}

// contieneNombreServicio: «llama» solo entera —«llamada»
// no nombra el servicio; «llama.cpp» sí, el punto separa—.
// Los demás nombres siguen por substring, como siempre
// («servidores» nombra al servidor).
func contieneNombreServicio(minusculas, nombre string) bool {
	if nombre == "llama" {
		return contienePalabra(minusculas, "llama")
	}
	return strings.Contains(minusculas, nombre)
}

// nombraServicioDeLaCasa dice si el texto nombra un servicio
// de los que el brazo vigila en la Legion: su estado es una
// consulta cerrada, con una herramienta que lo lee de verdad.
func nombraServicioDeLaCasa(minusculas string) bool {
	for _, nombre := range []string{"jellyfin", "poste", "samba", "docker", "omv", "legion", "servidor", "immich", "qbittorrent", "qbitorrent", "llama", "qwen", "cerebro", "nwaku", "waku", "actualizaciones"} {
		if contieneNombreServicio(minusculas, nombre) {
			return true
		}
	}
	return false
}

// preguntaDeFotos dice si el texto pregunta por el
// conteo de las fotos de la casa (cuántas, el total, el
// inventario, las huérfanas…): eso se responde del parte
// vigente. Preguntar por fotos concretas («las fotos de
// la playa») no es un conteo y no pasa por aquí.
func preguntaDeFotos(minusculas string) bool {
	if !strings.Contains(minusculas, "foto") {
		return false
	}
	for _, palabra := range []string{"cuántas", "cuantas", "cuántos", "cuantos", "total", "inventario", "huérfanas", "huerfanas", "únicas", "unicas", "raras", "registradas"} {
		if strings.Contains(minusculas, palabra) {
			return true
		}
	}
	return false
}

// servicioNombrado devuelve la clave del tablero cuando
// el texto nombra exactamente un servicio concreto de la
// Legion. «legion» y «servidor» no son servicios: son el
// lugar. Dos servicios nombrados tampoco son uno.
func servicioNombrado(minusculas string) (string, bool) {
	alias := map[string]string{
		"jellyfin": "jellyfin", "poste": "poste", "samba": "samba",
		"docker": "docker", "omv": "omv", "immich": "immich",
		"qbittorrent": "qbittorrent", "qbitorrent": "qbittorrent",
		"llama": "llama", "qwen": "llama", "cerebro": "llama",
		"nwaku": "nwaku", "waku": "nwaku",
		"actualizaciones": "actualizaciones",
	}
	encontrado := ""
	for nombre, clave := range alias {
		if contieneNombreServicio(minusculas, nombre) {
			if encontrado != "" && encontrado != clave {
				return "", false
			}
			encontrado = clave
		}
	}
	return encontrado, encontrado != ""
}

// esPreguntaDeDato dice si el texto pide un dato de la
// casa (la IP, el hostname) y no el estado de un servicio:
// eso se responde de la memoria, no del tablero.
func esPreguntaDeDato(minusculas string) bool {
	return strings.Contains(minusculas, " ip ") ||
		strings.Contains(minusculas, "ip de") ||
		strings.Contains(minusculas, "hostname") ||
		strings.Contains(minusculas, "dirección de") ||
		strings.Contains(minusculas, "direccion de")
}

// lineaDelServicio extrae del tablero la línea de un
// servicio («- jellyfin: activo — …»): la observación
// que el cerebro expresa cuando se le pregunta por uno
// en concreto.
func lineaDelServicio(tablero, clave string) string {
	marca := "- " + clave + ":"
	i := strings.Index(tablero, marca)
	if i < 0 {
		return ""
	}
	resto := tablero[i:]
	if j := strings.Index(resto[len(marca):], "\n- "); j >= 0 {
		resto = resto[:len(marca)+j]
	}
	return strings.TrimSpace(resto)
}

// pensarRespuesta arma la arena y pide la respuesta al cerebro.
func (c *Coordinador) pensarRespuesta(ctx context.Context, convID int64, texto string) (string, error) {
	return c.pensarRespuestaObs(ctx, convID, texto, "")
}

// pensarRespuestaObs es pensarRespuesta con una
// observación en la ventana: lo que una mano cerrada
// acaba de leer — la línea de un servicio — y el cerebro
// expresa con su voz.
func (c *Coordinador) pensarRespuestaObs(ctx context.Context, convID int64, texto string, observacion string) (string, error) {
	// Memoria recuperada: lo que el índice sabe del tema —
	// hechos y documentos, NUNCA mensajes. La conversación
	// reciente ya tiene su región; recuperar mensajes viejos
	// como «memoria» es una cámara de eco donde cualquier
	// respuesta mala se vuelve precedente eterno (la negativa
	// de la hora, 2026-12-04: Igor se copiaba a sí mismo
	// negándose, con la voz del propio sistema). Se piden de
	// más (18) para llenar las 6 líneas con clases que sí son
	// memoria aunque el índice devuelva ecos primero.
	var memoriaTxt string
	if hallazgos, err := c.memoria.Buscar(ctx, texto, 18); err == nil {
		var lineas []string
		for _, h := range hallazgos {
			if h.Clase == "mensaje" {
				continue
			}
			lineas = append(lineas, "- ("+h.Clase+") "+h.Texto)
			if len(lineas) == 6 {
				break
			}
		}
		memoriaTxt = strings.Join(lineas, "\n")
	}
	// Conversación reciente de este hilo.
	var conv []brain.Mensaje
	if convID != 0 {
		if recientes, err := c.memoria.UltimosMensajes(ctx, convID, 8); err == nil {
			for _, m := range recientes {
				papel := "user"
				if m.Papel == "igor" {
					papel = "assistant"
				}
				conv = append(conv, brain.Mensaje{Papel: papel, Contenido: estamparHoraHistoria(m)})
			}
		}
	}
	sistema, mensajes := c.arena.EnsamblarCtx(ctx, brain.Partes{
		Identidad: c.identidad, Tarea: texto, Memoria: memoriaTxt, Observacion: observacion, Conversacion: conv,
	})
	resp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
	if err != nil {
		return "", fmt.Errorf("el cerebro no respondió: %w", err)
	}
	epoca, asegurado := c.asegurarCerebroConEpoca(resp.Extremo)
	if !asegurado {
		// Respondió un cerebro sin el arrendamiento (G):
		// sus palabras no son la palabra de la casa y no
		// se usan, ni siquiera como respuesta.
		return "", fmt.Errorf("respondió %s sin el arrendamiento vigente: su respuesta no se usa", resp.Extremo)
	}
	if epocaDeEsta, ok := ctx.Value(claveEpocaRespuesta{}).(*epocaRespuesta); ok {
		epocaDeEsta.epoca = epoca
	}
	// La estampa de la historia orienta al motor dentro de
	// la ventana; si la imita en su respuesta, se retira
	// antes de que salga al chat o se anote (2026-12-20).
	// Igual el uid de correo: identificador interno, no
	// se dice; se nombra remitente y asunto.
	return limpiarUIDCorreoRespuesta(limpiarEstampaHistoriaRespuesta(resp.Texto)), nil
}

// FijarAvisador conecta el difusor (el flujo 2): las alertas
// de las instantáneas salen por él, igual que las del monitor
// (R-6). La fijación va bajo llave (C-07): llega después del
// arranque, mientras los ciclos de fondo ya pueden avisar.
func (c *Coordinador) FijarAvisador(a monitor.Avisador) {
	c.muAvisador.Lock()
	defer c.muAvisador.Unlock()
	c.avisador = a
}

// FijarDataset conecta el dataset de ejemplos al
// coordinador: desde ahí, marcar un intercambio lo guarda.
func (c *Coordinador) FijarDataset(d *memory.Dataset) {
	c.dataset = d
}

// Dataset devuelve el dataset conectado (o nil).
func (c *Coordinador) Dataset() *memory.Dataset {
	return c.dataset
}

// MarcarParaDataset guarda en el dataset el último
// intercambio completo de la conversación de quien pide
// (la última petición y la respuesta que la cerró): es el
// gesto de Esequiel diciendo «esta respuesta es de las
// buenas». Devuelve el ejemplo y si de verdad se agregó
// (marcar dos veces el mismo intercambio no lo duplica).
func (c *Coordinador) MarcarParaDataset(ctx context.Context, canal, quien string) (memory.Ejemplo, bool, error) {
	if c.dataset == nil {
		return memory.Ejemplo{}, false, fmt.Errorf("el dataset no está conectado")
	}
	clave := canal + "|" + quien
	c.mu.Lock()
	convID, ok := c.conversaciones[clave]
	c.mu.Unlock()
	if !ok || convID == 0 {
		// El mapa nace vacío en cada arranque: si el hilo no
		// está vivo, se resuelve desde la memoria — la
		// conversación más reciente de esta clave, cuyos
		// mensajes siguen en SQLite tras el reinicio.
		id, hay, err := c.memoria.UltimaConversacion(ctx, clave)
		if err != nil {
			return memory.Ejemplo{}, false, err
		}
		if !hay {
			return memory.Ejemplo{}, false, fmt.Errorf("no hay conversación de %s en el canal %s que marcar", quien, canal)
		}
		convID = id
	}
	msgs, err := c.memoria.UltimosMensajes(ctx, convID, 20)
	if err != nil {
		return memory.Ejemplo{}, false, err
	}
	// El último par usuario→igor, leído del final hacia atrás.
	var peticion, respuesta string
	for i := len(msgs) - 1; i >= 0; i-- {
		switch {
		case msgs[i].Papel == "igor" && respuesta == "":
			respuesta = msgs[i].Contenido
		case msgs[i].Papel == "usuario" && respuesta != "":
			peticion = msgs[i].Contenido
		}
		if peticion != "" {
			break
		}
	}
	if peticion == "" || respuesta == "" {
		return memory.Ejemplo{}, false, fmt.Errorf("la conversación no tiene un intercambio completo que marcar")
	}
	e := memory.Ejemplo{
		Quien: quien, Canal: canal, Origen: "marcada",
		Sistema: c.identidad, Peticion: peticion, Respuesta: respuesta,
	}
	agregado, err := c.dataset.Agregar(e)
	return e, agregado, err
}

// avisar entrega una alerta al difusor si está conectado: es
// el único camino de salida de las alertas del coordinador,
// y lee el avisador bajo la misma llave que lo fija (C-07).
func (c *Coordinador) avisar(a monitor.Alerta) bool {
	c.muAvisador.RLock()
	av := c.avisador
	c.muAvisador.RUnlock()
	if av == nil {
		return false
	}
	av.Avisar(a)
	return true
}

// ttlArrendamiento es la ventana del arrendamiento del cerebro:
// cada pensamiento que acierta lo renueva con su latido.
const ttlArrendamiento = 10 * time.Minute

// asegurarCerebro registra qué extremo respondió como cerebro
// con autoridad (R-5): si cambió el titular, el arrendamiento
// sube la época y la memoria levanta el cercado a esa época —
// las palabras del cerebro relevado ya no escriben. Dice si
// el extremo que respondió es ese cerebro con autoridad: sin
// arrendamiento que lo ampare, su respuesta no se usa (G).
// Antes el fracaso se tragaba y la respuesta seguía
// circulando como si fuera de la casa.
func (c *Coordinador) asegurarCerebro(maquina string) bool {
	_, ok := c.asegurarCerebroConEpoca(maquina)
	return ok
}

// asegurarCerebroConEpoca es asegurarCerebro devolviendo la
// época asegurada para ESTA respuesta: el latido usa la época
// del arrendamiento, no la global que otro camino pudo mover.
func (c *Coordinador) asegurarCerebroConEpoca(maquina string) (uint64, bool) {
	if c.arrend == nil || maquina == "" {
		// Sin arrendamiento no hay cercado que pedir: un
		// solo cerebro, o ninguno.
		return 0, true
	}
	titular, epocaActual := c.arrend.Titular()
	if titular == maquina && c.arrend.Latido(maquina, epocaActual, ttlArrendamiento) {
		c.epoca.Store(epocaActual)
		return epocaActual, true
	}
	if epoca, ok := c.arrend.Reclamar(maquina, ttlArrendamiento); ok {
		c.epoca.Store(epoca)
		c.memoria.FijarEpocaMinima(epoca)
		return epoca, true
	}
	c.log.Aviso("coordinador: %s respondió sin poder reclamar el arrendamiento (titular: %s): su respuesta no se usa", maquina, titular)
	return 0, false
}

// ProcesarInstantanea corre el ciclo completo sobre una
// instantánea: evalúa umbrales, pide interpretación al cerebro,
// registra hechos y alertas, y devuelve el informe. Con el
// cerebro caído, el informe es seco y va marcado.
func (c *Coordinador) ProcesarInstantanea(ctx context.Context, inst Instantanea) (string, error) {
	c.mu.Lock()
	anterior := c.ultimaInst
	copia := inst
	c.ultimaInst = &copia
	c.mu.Unlock()

	alertas := monitor.EvaluarInstantanea(&inst, anterior)
	resumen := remote.Resumen(inst)

	// Recordar: la instantánea entra en la memoria como hechos.
	_ = c.memoria.Aprender(ctx, "instantaneas", "Instantánea "+inst.Corrida+" del "+inst.Fecha+" tomada en "+inst.Maquina, "recolector")
	for _, a := range alertas {
		_ = c.memoria.Aprender(ctx, "alertas", a.Titulo+": "+a.Detalle, "umbrales")
	}
	// Las alertas salen también al difusor (R-6): el flujo 2 no
	// espera a que pregunten; Igor llama.
	for _, a := range alertas {
		c.avisar(a)
	}

	var informe string
	cerebroVivo := false
	if c.cerebro != nil {
		_, cerebroVivo = c.cerebro.Salud(ctx)
	}
	if cerebroVivo {
		sistema, mensajes := c.arena.EnsamblarCtx(ctx, brain.Partes{
			Identidad:   c.identidad,
			Tarea:       "Interpreta esta instantánea de la casa. Primero la diferencia contra la corrida anterior, después lo que importa y por qué. No inventes números: usa solo los de la observación.",
			Observacion: resumen,
		})
		resp, err := c.cerebro.Pensar(ctx, brain.Peticion{Sistema: sistema, Mensajes: mensajes, MaxTokens: c.arena.Reserva})
		if err == nil && c.asegurarCerebro(resp.Extremo) {
			// Sin arrendamiento, la interpretación se
			// descarta (G): el informe sigue sin ella, por
			// el camino seco de abajo.
			informe = resp.Texto
		}
	}
	if informe == "" {
		var sb strings.Builder
		sb.WriteString("Sin cerebro, informe básico.\n")
		sb.WriteString(resumen)
		for _, a := range alertas {
			sb.WriteString("\nAlerta: " + a.Titulo + " — " + a.Detalle)
		}
		informe = sb.String()
	}
	c.log.Evento("instantanea", "procesada la del "+inst.Fecha+" con "+fmt.Sprint(len(alertas))+" alertas")
	return informe, nil
}

// ProcesarPendientes recoge las instantáneas sin procesar del
// brazo y corre el ciclo sobre cada una, en orden de fecha.
func (c *Coordinador) ProcesarPendientes(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarInstantaneas(ctx)
	if err != nil {
		return 0, err
	}
	sort.Strings(nombres)
	procesadas := 0
	for _, nombre := range nombres {
		// Lo ya procesado no se reprocesa (C-01): ni cerebro,
		// ni alertas, ni informe otra vez. La marca vive en
		// la memoria y sobrevive al proceso.
		ya, err := c.memoria.YaProcesado(ctx, "instantanea", nombre)
		if err != nil {
			c.log.Aviso("coordinador: no sé si la instantánea %s ya se procesó: %v", nombre, err)
			continue
		}
		if ya {
			continue
		}
		inst, err := c.brazo.LeerInstantanea(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: instantánea %s ilegible: %v", nombre, err)
			continue
		}
		if _, err := c.ProcesarInstantanea(ctx, inst); err != nil {
			return procesadas, err
		}
		if err := c.memoria.MarcarProcesado(ctx, "instantanea", nombre); err != nil {
			c.log.Error("coordinador: marcar procesada la instantánea %s: %v", nombre, err)
		}
		procesadas++
	}
	return procesadas, nil
}

// ProcesarInventarios recoge los inventarios de fotos del
// brazo y deja su informe en la memoria y en el difusor: la
// tarea de las fotos se presenta sola cuando la mano la ha
// mirado. El inventario no mueve nada: el informe es lo que
// Esequiel falla antes de que una sola foto cambie de sitio.
// Si entre el inventario anterior y este hubo un ingreso, el
// informe trae la comprobación: las cuentas cuadran o no.
func (c *Coordinador) ProcesarInventarios(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarInventarios(ctx)
	if err != nil {
		return 0, err
	}
	var ingresos []contrato.IngresoFotos
	if nombresIng, err := c.brazo.ListarIngresos(ctx); err == nil {
		for _, nombreIng := range nombresIng {
			if ing, err := c.brazo.LeerIngreso(ctx, nombreIng); err == nil {
				ingresos = append(ingresos, ing)
			}
		}
	}
	// En orden: el parte vigente es el inventario más
	// nuevo, no el último que la lista trajo.
	sort.Strings(nombres)
	procesados := 0
	var anterior *contrato.InventarioFotos
	for _, nombre := range nombres {
		inv, err := c.brazo.LeerInventario(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: inventario %s ilegible: %v", nombre, err)
			continue
		}
		resumen := remote.ResumenInventario(inv)
		if anterior != nil {
			for _, ing := range ingresos {
				if anterior.Fecha < ing.Fecha && ing.Fecha <= inv.Fecha {
					resumen += "\nComprobación del ingreso del " + ing.Fecha + ":"
					for _, linea := range fotos.Comprobar(*anterior, inv, ing) {
						resumen += "\n- " + linea
					}
				}
			}
		}
		// El informe solo se presenta la primera vez (C-01);
		// la cadena del «anterior» se mantiene siempre, para
		// que la comprobación del próximo inventario nuevo
		// tenga contra qué cruzar.
		// El parte vigente se refresca con CADA inventario
		// leído, no solo con el que se presenta (cirugía
		// del 2026-12-05): fijarlo solo dentro del «primera
		// vez» convertía un fallo transitorio — el contexto
		// de la petición cancelado a mitad de la pasada —
		// en un daño permanente, porque el inventario ya
		// constaba procesado y nadie volvía a fijarlo: el
		// parte del 2026-12-04 se anunció y nunca aterrizó
		// en la base. Refrescar es idempotente — el último
		// inventario de la lista manda — y cualquier
		// procesamiento posterior repara un parte ausente.
		// Y el error se dice: un parte que no se fija en
		// silencio es una casa que se cree sin fotos.
		fijado := true
		if err := c.memoria.FijarEstado(ctx, "fotos", textoParteVigente(inv)); err != nil {
			c.log.Error("coordinador: fijar el parte de fotos del inventario %s: %v", nombre, err)
			fijado = false
		}
		ya, errYa := c.memoria.YaProcesado(ctx, "inventario", nombre)
		if errYa != nil {
			c.log.Aviso("coordinador: no sé si el inventario %s ya se procesó: %v", nombre, errYa)
		}
		if errYa == nil && !ya {
			aprendido := true
			if err := c.memoria.Aprender(ctx, "inventarios", resumen, "inventario"); err != nil {
				c.log.Error("coordinador: aprender el inventario %s: %v", nombre, err)
				aprendido = false
			}
			c.avisar(monitor.Alerta{
				Nivel:  monitor.NivelInfo,
				Titulo: "Inventario de fotos listo",
				Detalle: fmt.Sprintf("%d registradas, %d huérfanas: %d ya en Immich, %d únicas, %d raras",
					inv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras),
			})
			c.log.Evento("inventario", "procesado el del "+inv.Fecha)
			// Marca solo si el parte fijó y el informe
			// aprendió: marcar lo que no aterrizó lo
			// perdía para siempre.
			if fijado && aprendido {
				if err := c.memoria.MarcarProcesado(ctx, "inventario", nombre); err != nil {
					c.log.Error("coordinador: marcar procesado el inventario %s: %v", nombre, err)
				}
			}
			procesados++
		}
		copia := inv
		anterior = &copia
	}
	return procesados, nil
}

// textoParteVigente compone el parte vigente de las
// fotos desde un inventario: el único texto que responde
// por el conteo de la casa hasta que otro inventario lo
// pise. Lleva las palabras de su pregunta — fotos,
// registradas, huérfanas, únicas, raras — y su fecha:
// un parte sin fecha sería una mentira a medias.
func textoParteVigente(inv contrato.InventarioFotos) string {
	return fmt.Sprintf("Fotos en la casa — parte vigente del inventario del %s: %d registradas en Immich, %d huérfanas en disco (%d ya en Immich, %d únicas, %d raras). En disco: %d archivos.",
		inv.Fecha, inv.Registradas, inv.Huerfanas, inv.Duplicadas, inv.Unicas, inv.Raras, inv.EnDisco)
}

// ProcesarIngresos recoge los ingresos de fotos del brazo y
// deja su cuenta en la memoria y en el difusor: lo que entró
// en Immich por la puerta, dicho por la mano que lo subió.
func (c *Coordinador) ProcesarIngresos(ctx context.Context) (int, error) {
	if c.brazo == nil {
		return 0, fmt.Errorf("sin brazo configurado")
	}
	nombres, err := c.brazo.ListarIngresos(ctx)
	if err != nil {
		return 0, err
	}
	sort.Strings(nombres)
	procesados := 0
	for _, nombre := range nombres {
		// Lo ya procesado no se vuelve a presentar (C-01).
		ya, err := c.memoria.YaProcesado(ctx, "ingreso", nombre)
		if err != nil {
			c.log.Aviso("coordinador: no sé si el ingreso %s ya se procesó: %v", nombre, err)
			continue
		}
		if ya {
			continue
		}
		ing, err := c.brazo.LeerIngreso(ctx, nombre)
		if err != nil {
			c.log.Aviso("coordinador: ingreso %s ilegible: %v", nombre, err)
			continue
		}
		if err := c.memoria.Aprender(ctx, "inventarios", remote.ResumenIngreso(ing), "ingreso"); err != nil {
			c.log.Error("coordinador: aprender el ingreso %s: %v; no se marca procesado", nombre, err)
			continue
		}
		c.avisar(monitor.Alerta{
			Nivel:  monitor.NivelInfo,
			Titulo: "Ingreso de fotos terminado",
			Detalle: fmt.Sprintf("%d subidas, %d ya estaban, %d fallidas",
				ing.Subidas, ing.YaEstaban, ing.Fallidas),
		})
		c.log.Evento("ingreso", "procesado el del "+ing.Fecha)
		if err := c.memoria.MarcarProcesado(ctx, "ingreso", nombre); err != nil {
			c.log.Error("coordinador: marcar procesado el ingreso %s: %v", nombre, err)
		}
		procesados++
	}
	return procesados, nil
}

// Identidad devuelve la identidad cargada en el arranque.
func (c *Coordinador) Identidad() string { return c.identidad }

// Arena devuelve el presupuesto de contexto en vigor.
func (c *Coordinador) Arena() brain.Presupuesto { return c.arena }
