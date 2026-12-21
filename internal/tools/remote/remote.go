// El brazo de Igor: su alcance fuera de la MSI.
package remote

import (
	"context"
	"fmt"
	"strconv"
	"strings"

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
	// ejecutarFn es la costura examinadora de los tests: si
	// está, ejecutar la usa en vez de SSH/local. En
	// producción va nil siempre.
	ejecutarFn func(ctx context.Context, comando string) (string, error)
}

// identidadCorreo exige Esequiel o Muse con delegación en
// la petición que originó la llamada (fallo 2026-12-15):
// por herramienta no se salta la puerta del correo.
func identidadCorreo(ctx context.Context) (string, error) {
	pet, ok := tools.PeticionDe(ctx)
	if !ok || (pet.Quien != contrato.QuienEsequiel && pet.Quien != contrato.QuienMuse) {
		return "", fmt.Errorf("el correo exige identidad de Esequiel o de Muse con delegación registrada")
	}
	return pet.Quien, nil
}

func falloCorreo(args tools.Argumentos) (string, error) {
	autorizacion := strings.TrimSpace(args.Texto("autorizacion"))
	if autorizacion == "" {
		return "", fmt.Errorf("marcar y archivar exigen el fallo por lote de Esequiel, citado en autorizacion")
	}
	return autorizacion, nil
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
			if _, err := identidadCorreo(ctx); err != nil {
				return tools.Resultado{}, err
			}
			lista, err := b.ContarCorreo(ctx)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: textoCorreo(lista), Datos: lista}, nil
		},
	})
	// Manos completas del correo (fallo 2026-12-14):
	// leer libre; marcar y archivar son escritura y
	// pasan por la puerta de aprobación. Sin borrar,
	// sin enviar, sin desuscribir: esas manos no existen.
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.correo_listar",
		DescripcionH: "Lista los correos recientes de un buzón de poste: uid interno (no se dice), remitente, asunto, fecha y si está leído. Argumentos: buzon (opcional), limite (opcional).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "buzon", Tipo: tools.ArgTexto, Opcional: true}, {Nombre: "limite", Tipo: tools.ArgEntero, Opcional: true}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			if _, err := identidadCorreo(ctx); err != nil {
				return tools.Resultado{}, err
			}
			lista, err := b.ListarCorreo(ctx, args.Texto("buzon"), args.Entero("limite"))
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: textoListaCorreo(lista), Datos: lista}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.correo_leer",
		DescripcionH: "Abre un correo nombrado por su uid y devuelve remitente, asunto y cuerpo. Argumentos: uid, buzon (opcional).",
		PermisoH:     tools.PermisoLectura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "uid", Tipo: tools.ArgEntero}, {Nombre: "buzon", Tipo: tools.ArgTexto, Opcional: true}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			if _, err := identidadCorreo(ctx); err != nil {
				return tools.Resultado{}, err
			}
			leido, err := b.LeerCorreo(ctx, args.Texto("buzon"), args.Entero("uid"))
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: leido.De + " · " + leido.Asunto + "\n" + leido.Cuerpo, Datos: leido}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.correo_marcar",
		DescripcionH: "Marca leído un lote nombrado de uids (texto separado por comas). Solo Esequiel o Muse con delegación y fallo por lote citado en autorizacion. smart-tag.net incluido (ley derogada 2026-12-20).",
		PermisoH:     tools.PermisoEscritura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "uids", Tipo: tools.ArgTexto}, {Nombre: "autorizacion", Tipo: tools.ArgTexto}, {Nombre: "buzon", Tipo: tools.ArgTexto, Opcional: true}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			quien, err := identidadCorreo(ctx)
			if err != nil {
				return tools.Resultado{}, err
			}
			autorizacion, err := falloCorreo(args)
			if err != nil {
				return tools.Resultado{}, err
			}
			uids, err := parsearUIDs(args.Texto("uids"))
			if err != nil {
				return tools.Resultado{}, err
			}
			lista, err := b.MarcarLeidoCorreo(ctx, args.Texto("buzon"), uids)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: "Marcados leídos por " + quien + " con fallo citado: " + autorizacion + ". " + textoListaCorreo(lista), Datos: lista}, nil
		},
	})
	r.DebeRegistrar(tools.HerramientaFunc{
		NombreH:      "remoto.correo_archivar",
		DescripcionH: "Archiva un lote nombrado de uids (texto separado por comas) a la carpeta Archive. Solo Esequiel o Muse con delegación y fallo por lote citado en autorizacion. Nunca borra. smart-tag.net incluido (ley derogada 2026-12-20).",
		PermisoH:     tools.PermisoEscritura,
		ArgumentosH:  []tools.ArgumentoSpec{{Nombre: "uids", Tipo: tools.ArgTexto}, {Nombre: "autorizacion", Tipo: tools.ArgTexto}, {Nombre: "buzon", Tipo: tools.ArgTexto, Opcional: true}},
		Funcion: func(ctx context.Context, args tools.Argumentos) (tools.Resultado, error) {
			quien, err := identidadCorreo(ctx)
			if err != nil {
				return tools.Resultado{}, err
			}
			autorizacion, err := falloCorreo(args)
			if err != nil {
				return tools.Resultado{}, err
			}
			uids, err := parsearUIDs(args.Texto("uids"))
			if err != nil {
				return tools.Resultado{}, err
			}
			lista, err := b.ArchivarCorreo(ctx, args.Texto("buzon"), uids)
			if err != nil {
				return tools.Resultado{}, err
			}
			return tools.Resultado{Texto: "Archivados por " + quien + " con fallo citado: " + autorizacion + ". " + textoListaCorreo(lista), Datos: lista}, nil
		},
	})
}

// Resumen cuenta una instantánea en pocas líneas: lo que el cerebro
// y el informe necesitan sin abrir el JSON entero.
func Resumen(inst contrato.Instantanea) string {
	texto := "Instantánea del " + inst.Fecha + " (" + inst.Corrida + ") tomada en " + inst.Maquina + "."
	for _, v := range inst.Volumenes {
		texto += "\n- " + v.Ruta + ": " + strconv.Itoa(v.UsadoPct) + "% usado"
	}
	for _, s := range inst.SMART {
		texto += "\n- SMART " + s.Dispositivo + ": " + s.Salud
		if s.ErrorDisponible != "" {
			texto += " (no disponible: " + s.ErrorDisponible + ")"
		} else {
			// Solo lo medido: el hueco no sale como 0.
			if s.TemperaturaC != nil {
				texto += ", " + strconv.Itoa(*s.TemperaturaC) + " °C"
			}
			if s.SectoresPendientes != nil {
				texto += ", pendientes " + strconv.Itoa(*s.SectoresPendientes)
			}
			if s.SectoresReasignados != nil {
				texto += ", reasignados " + strconv.Itoa(*s.SectoresReasignados)
			}
			if s.RepuestosPct != nil {
				texto += ", repuestos " + strconv.Itoa(*s.RepuestosPct) + "%"
			}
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
