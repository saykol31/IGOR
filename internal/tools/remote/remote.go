// El brazo de Igor: su alcance fuera de la MSI.
package remote

import (
	"context"

	"igor/internal/contrato"
	"igor/internal/tools"
)

// Brazo es la configuración del alcance remoto de Igor: a qué
// máquina llega por SSH y dónde guarda el recolector las
// instantáneas. Todo por configuración: la máquina se reconoce
// por su nombre en la tailnet y la huella de su llave, no por
// una IP escrita en el código.
type Brazo struct {
	// DestinoSSH es el destino de ssh (p. ej. "esequiel@omv").
	DestinoSSH string
	// DirInstantaneas es el directorio de instantáneas en la Legion.
	DirInstantaneas string
	// Biblioteca es la carpeta library/ de Immich en la Legion:
	// la que las manos de fotos miran y a la que pasan las
	// únicas. Sin ella no se puede lanzar ninguna corrida.
	Biblioteca string
	// Local indica que las instantáneas se leen del disco local
	// (cuando Igor corre en la misma máquina que el recolector).
	Local bool
	// HuellaSSH es la huella SHA256 esperada de la llave de la
	// máquina destino (la de HOUSE.md): sin ella no hay SSH (R-3).
	HuellaSSH string
	// ArchivoHosts es el known_hosts PROPIO de Igor: la llave de
	// la Legion entra ahí una vez, verificada contra la huella, y
	// ssh comprueba contra ese archivo en modo estricto.
	ArchivoHosts string
	// LlaveSSH es la llave privada DEDICADA de Igor (T-01):
	// cuando está configurada (IGOR_SSH_LLAVE), ssh sale solo
	// con ella (IdentitiesOnly), no con la identidad general
	// del usuario del sistema.
	LlaveSSH string
	// URLJellyfin es la dirección del Jellyfin de la casa: la
	// sonda HTTP que remoto.servicios cruza con el contenedor
	// de la Legion para dar un solo veredicto.
	URLJellyfin string
}

// Registrar añade las herramientas del brazo al registro.
func (b *Brazo) Registrar(r *tools.Registro) {
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.instantaneas",
		DescripcionH: "Lista las instantáneas que el recolector ha dejado en la Legion, incluidas las atrasadas.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			nombres, err := b.ListarInstantaneas(ctx)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{
				Texto: "Instantáneas disponibles: " + textoLista(nombres),
				Datos: nombres,
			}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.leer_instantanea",
		DescripcionH: "Lee una instantánea por su nombre de archivo (argumento: nombre).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "nombre", Tipo: tools.ArgTexto}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			inst, err := b.LeerInstantanea(ctx, args.Texto("nombre"))
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: Resumen(inst), Datos: inst}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.servicios",
		DescripcionH: "Estado de los servicios de la Legion leídos por el brazo (SSH): docker, samba, poste y jellyfin. El de jellyfin es el veredicto cruzado de su sonda HTTP y su contenedor. Úsala para responder cómo está un servicio de la Legion; los servicios no viven en esta máquina.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			lista := b.ServiciosConVeredicto(ctx)
			return tools.Resultado{Texto: textoServicios(lista), Datos: lista}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.correo",
		DescripcionH: "Cuenta los correos de cada buzón de la casa en poste (Legion): total, los de hoy y los sin leer. Úsala para responder cuántos correos hay; el correo vive en la Legion, no en esta máquina, y la cuenta sale de la mano, no de la memoria.",
		PermisoH:     tools.PermisoLectura,
		Funcion: func(ctx context.Context, _ tools.Argumentos) (tools.Resultado, error) {
			lista, err := b.ContarCorreo(ctx)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: textoCorreo(lista), Datos: lista}, nil
		},
	})
}

// Resumen cuenta una instantánea en pocas líneas: lo que el cerebro
// y el informe necesitan sin abrir el JSON entero.
func Resumen(inst contrato.Instantanea) string {
	texto := "Instantánea del " + inst.Fecha + " (" + inst.Corrida + ") tomada en " + inst.Maquina + "."
	for _, v := range inst.Volumenes {
		texto += "\n- " + v.Ruta + ": " + itoa(v.UsadoPct) + "% usado"
	}
	for _, s := range inst.SMART {
		texto += "\n- SMART " + s.Dispositivo + ": " + s.Salud
		if s.ErrorDisponible != "" {
			texto += " (no disponible: " + s.ErrorDisponible + ")"
		} else {
			texto += ", " + itoa(s.TemperaturaC) + " °C, pendientes " + itoa(s.SectoresPendientes) + ", reasignados " + itoa(s.SectoresReasignados)
		}
	}
	for _, s := range inst.Servicios {
		texto += "\n- " + s.Nombre + ": " + s.Estado
	}
	return texto
}

func textoLista(nombres []string) string {
	if len(nombres) == 0 {
		return "ninguna"
	}
	s := ""
	for i, n := range nombres {
		if i > 0 {
			s += ", "
		}
		s += n
	}
	return s
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var digitos []byte
	for n > 0 {
		digitos = append([]byte{byte('0' + n%10)}, digitos...)
		n /= 10
	}
	if neg {
		return "-" + string(digitos)
	}
	return string(digitos)
}
