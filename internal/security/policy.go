// La política: qué puede Igor hacer solo y qué necesita autorización.
package security

import (
	"strings"
	"time"
)

// Politica reúne los interruptores de la ley de la casa. Vive en
// código y en configuración, nunca en el modelo.
type Politica struct {
	// TTL de una aprobación expresa para acciones destructivas:
	// pasada esa ventana, la aprobación caduca y hay que pedirla
	// otra vez. Una aprobación no es un permiso para siempre.
	TTLDestructiva time.Duration
	// Herramientas prohibidas siempre, por nombre, aunque haya
	// aprobación: la lista negra de la casa.
	Prohibidas map[string]bool
	// PatronesProhibidos son los fragmentos de acción que no
	// pasan nunca, aunque haya aprobación (R): la lista la
	// firmó Esequiel el 2026-12-05, tal cual — borrar en
	// recursivo sobre rutas absolutas (el sistema y /Igor),
	// crear sistemas de archivos, volcar sobre dispositivos,
	// apagar o reiniciar la Legion y cambios recursivos de
	// permisos o dueño sobre rutas absolutas. Lo que no está
	// aquí no está prohibido: prohibir de más sería la casa
	// atacando el trabajo de su dueño.
	PatronesProhibidos []string
}

// PoliticaDeLaCasa es la política con la que Igor nace.
func PoliticaDeLaCasa() Politica {
	return Politica{
		TTLDestructiva: 15 * time.Minute,
		Prohibidas:     map[string]bool{},
		PatronesProhibidos: []string{
			"rm -rf /", "rm -fr /",
			"mkfs",
			"of=/dev/", "> /dev/sd",
			"shutdown", "reboot",
			"chmod -R /", "chown -R /",
		},
	}
}

// Prohibida dice si una herramienta está en la lista negra.
func (p Politica) Prohibida(nombre string) bool {
	return p.Prohibidas != nil && p.Prohibidas[nombre]
}

// ProhibidoElComando dice si la clave de una acción — en
// remoto.comando, el comando mismo — contiene un patrón de
// la lista prohibida (R). La puerta lo consulta con la
// clave real, la que sale de los argumentos (S-02), tanto
// al autorizar como al consultar en seco: la evaluación
// previa caza el comando firmado antes del primer efecto.
func (p Politica) ProhibidoElComando(clave string) bool {
	if clave == "" {
		return false
	}
	for _, patron := range p.PatronesProhibidos {
		if strings.Contains(clave, patron) {
			return true
		}
	}
	return false
}
