// La interfaz del brazo (rebanada 2026-12-15): core no
// conoce el brazo concreto de la Legion, conoce solo las
// manos que realmente llama — el censo de llamadas
// `brazo.` en internal/core, ni una más. El *remote.Brazo
// real la cumple sin cambiar conducta; en los tests entra
// un brazo de mentira que registra llamadas y devuelve
// respuestas preparadas, y los flujos de integración
// quedan juzgables por mutator.
package core

import (
	"context"

	"igor/internal/contrato"
	"igor/internal/tools/remote"
)

// BrazoCasa es el contrato mínimo entre el núcleo y el
// brazo de la Legion: listar y leer lo que las manos
// dejan escrito, contar correo y actualizaciones, lanzar
// las manos de fotos y vigilar si corren, y el veredicto
// de servicios. Registrar no entra: eso lo hace el
// arranque con el brazo concreto, no el núcleo.
type BrazoCasa interface {
	// Lo que las manos dejan escrito en la Legion.
	ListarInstantaneas(ctx context.Context) ([]string, error)
	LeerInstantanea(ctx context.Context, nombre string) (contrato.Instantanea, error)
	ListarInventarios(ctx context.Context) ([]string, error)
	LeerInventario(ctx context.Context, nombre string) (contrato.InventarioFotos, error)
	ListarIngresos(ctx context.Context) ([]string, error)
	LeerIngreso(ctx context.Context, nombre string) (contrato.IngresoFotos, error)
	ListarMultimedia(ctx context.Context) ([]string, error)
	LeerMultimedia(ctx context.Context, nombre string) (contrato.InventarioMultimedia, error)
	ListarCensos(ctx context.Context) ([]string, error)
	LeerCenso(ctx context.Context, nombre string) (contrato.CensoRed, error)
	LeerDatosCorriente(ctx context.Context) ([]byte, error)

	// Correo: contar, listar, leer y las manos con puerta.
	ContarCorreo(ctx context.Context) ([]remote.BuzonCorreo, error)
	ContarRemitentes(ctx context.Context) (map[string]int, error)
	ListarCorreo(ctx context.Context, buzon string, limite int) ([]remote.CorreoResumen, error)
	LeerCorreo(ctx context.Context, buzon string, uid int) (remote.CorreoLeido, error)
	MarcarLeidoCorreo(ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error)
	ArchivarCorreo(ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error)

	// Actualizaciones y servicios de la Legion.
	ContarActualizaciones(ctx context.Context) ([]string, error)
	ServiciosConVeredicto(ctx context.Context) []contrato.Servicio

	// Las manos de fotos: lanzar y vigilar.
	LanzarIngreso(ctx context.Context) error
	LanzarInventarioFotos(ctx context.Context) error
	RecolectorCorriendo(ctx context.Context, ingresar bool) (bool, error)
}

// El brazo real cumple el contrato: si un método cambia
// de firma en remote, esto deja de compilar aquí, con
// nombre, en vez de fallar en un flujo de la casa.
var _ BrazoCasa = (*remote.Brazo)(nil)
