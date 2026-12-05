// Los acuses de estado de los trabajos: cada cambio de estado de
// una tarea se publica como evento del difusor, con la frase del
// banco de la sección del estado y el título de la tarea como
// detalle — el acuse nombra el estado Y la tarea. Sin frase en
// la sección, el título del evento es la palabra del estado: el
// estado se dice igual, sin inventar frases.
package communication

// estadoTrabajo ata el estado que reporta la cola con la
// sección del banco donde viven sus frases y con la palabra que
// se dice cuando la sección no tiene ninguna.
type estadoTrabajo struct {
	seccion string
	palabra string
}

var estadosTrabajo = map[string]estadoTrabajo{
	"aceptado":               {"aceptado", "Aceptado"},
	"en-cola":                {"en-cola", "En cola"},
	"ejecutando":             {"en-proceso", "Ejecutando"},
	"esperando-autorizacion": {"esperando-autorizacion", "Esperando autorización"},
	"verificando":            {"verificando", "Verificando"},
	"cumplido":               {"entrega", "Cumplido"},
	"fallido":                {"fallido", "Fallido"},
	"no-verificable":         {"sin-resultado", "No verificable"},
}

// AvisadorDeTrabajos es el adaptador entre la cola de trabajos y
// el difusor: cumple el AvisadorTrabajos de la cola sin que la
// cola conozca los eventos ni el banco.
type AvisadorDeTrabajos struct {
	difusor *Difusor
	banco   *BancoAcuses
}

// NuevoAvisadorDeTrabajos crea el adaptador. El banco puede ser
// nil (sin archivo de acuses): los estados se dicen por su
// palabra.
func NuevoAvisadorDeTrabajos(d *Difusor, b *BancoAcuses) *AvisadorDeTrabajos {
	return &AvisadorDeTrabajos{difusor: d, banco: b}
}

// AvisarPregunta publica la duda de una tarea como
// pregunta a Esequiel (Z): el evento lleva el detalle de
// lo que no se pudo demostrar y la tarea que espera su
// fallo — por el cauce de eventos llega al chat como
// cualquier aviso de Igor llamando.
func (a *AvisadorDeTrabajos) AvisarPregunta(id int64, titulo, detalle string) {
	texto := detalle
	if titulo != "" {
		texto = "«" + titulo + "» — " + detalle
	}
	a.difusor.Publicar(Evento{
		Tipo: "pregunta", Titulo: "Tengo una duda con un trabajo", Detalle: texto, TrabajoID: id,
	})
}

// AvisarTrabajo publica el cambio de estado de una tarea.
func (a *AvisadorDeTrabajos) AvisarTrabajo(id int64, titulo, estado string) {
	e, ok := estadosTrabajo[estado]
	if !ok {
		e = estadoTrabajo{seccion: estado, palabra: estado}
	}
	frase := a.banco.Decir(e.seccion)
	if frase == "" {
		frase = e.palabra
	}
	a.difusor.Publicar(Evento{
		Tipo: "trabajo", Titulo: frase, Detalle: titulo, TrabajoID: id,
	})
}
