package core

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"igor/internal/tools/remote"
)

// Las manos completas del correo, lado coordinador
// (fallo de Esequiel, 2026-12-14): leer, archivar y
// marcar leído, sin borrar, sin enviar, sin
// desuscribir. Cada acción queda registrada en la
// bitácora y en la memoria; archivar y marcar solo
// corren con lote nombrado y autorización declarada
// (el fallo por lote de Esequiel, citado en la orden).

// registrarAccionCorreo deja la acción en bitácora y
// memoria: qué mano, qué lote, con qué autorización.
func (c *Coordinador) registrarAccionCorreo(accion, buzon, quien, autorizacion string, lista []remote.CorreoResumen) {
	var uids []string
	for _, correo := range lista {
		uids = append(uids, fmt.Sprintf("%d(%s)", correo.UID, correo.Dominio))
	}
	delegacion := ""
	if quien == QuienMuse {
		delegacion = " (delegación de Esequiel)"
	}
	detalle := fmt.Sprintf("correo %s en %s: %s. Autoriza %s%s. Fallo citado: %s",
		accion, buzon, strings.Join(uids, ", "), quien, delegacion, autorizacion)
	c.log.Evento("correo", detalle)
	_ = c.memoria.Aprender(context.Background(), "correo", detalle, "correo-manos")
}

// identidadCorreoValida: leer buzones es de Esequiel o de
// Muse con delegación (fallo 2026-12-15); cualquier otra
// identidad autenticada no lee buzones ajenos.
func identidadCorreoValida(quien string) bool {
	return quien == QuienEsequiel || quien == QuienMuse
}

func exigirIdentidadCorreo(quien string) error {
	if !identidadCorreoValida(quien) {
		return fmt.Errorf("el correo exige identidad de Esequiel o de Muse con delegación registrada")
	}
	return nil
}

// ListarCorreoManos lista remitentes y asuntos recientes.
func (c *Coordinador) ListarCorreoManos(ctx context.Context, buzon string, limite int, quien string) ([]remote.CorreoResumen, error) {
	if err := exigirIdentidadCorreo(quien); err != nil {
		return nil, err
	}
	if c.brazo == nil {
		return nil, fmt.Errorf("sin brazo configurado")
	}
	return c.brazo.ListarCorreo(ctx, buzon, limite)
}

// LeerCorreoManos abre un correo nombrado y registra la
// lectura.
func (c *Coordinador) LeerCorreoManos(ctx context.Context, buzon string, uid int, quien string) (remote.CorreoLeido, error) {
	if err := exigirIdentidadCorreo(quien); err != nil {
		return remote.CorreoLeido{}, err
	}
	if c.brazo == nil {
		return remote.CorreoLeido{}, fmt.Errorf("sin brazo configurado")
	}
	leido, err := c.brazo.LeerCorreo(ctx, buzon, uid)
	if err != nil {
		return leido, err
	}
	c.log.Evento("correo", fmt.Sprintf("correo leído por %s en %s: uid %d de %s, asunto %q",
		quien, buzon, leido.UID, leido.Dominio, leido.Asunto))
	return leido, nil
}

// verboCorreoManos parametriza la única vía de escritura
// del correo: mismo brazo, misma autorización declarada
// y mismo registro; solo cambia el verbo. La forma de
// la autorización no se decide en esta rebanada.
type verboCorreoManos struct {
	nombre string
	accion string
	mano   func(BrazoCasa, context.Context, string, []int) ([]remote.CorreoResumen, error)
}

func (c *Coordinador) correoManos(ctx context.Context, verbo verboCorreoManos, buzon string, uids []int, quien, autorizacion string) ([]remote.CorreoResumen, error) {
	if c.brazo == nil {
		return nil, fmt.Errorf("sin brazo configurado")
	}
	if err := exigirIdentidadCorreo(quien); err != nil {
		return nil, fmt.Errorf("%s: %w", verbo.nombre, err)
	}
	if strings.TrimSpace(autorizacion) == "" {
		return nil, fmt.Errorf("%s exige el fallo por lote de Esequiel, citado en la orden", verbo.nombre)
	}
	lista, err := verbo.mano(c.brazo, ctx, buzon, uids)
	if err != nil {
		return nil, err
	}
	c.registrarAccionCorreo(verbo.accion, buzon, quien, autorizacion, lista)
	return lista, nil
}

// MarcarLeidoManos marca leído el lote, solo con
// autorización declarada.
func (c *Coordinador) MarcarLeidoManos(ctx context.Context, buzon string, uids []int, quien, autorizacion string) ([]remote.CorreoResumen, error) {
	return c.correoManos(ctx, verboCorreoManos{
		nombre: "marcar", accion: "marcado leído",
		mano: func(b BrazoCasa, ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error) {
			return b.MarcarLeidoCorreo(ctx, buzon, uids)
		},
	}, buzon, uids, quien, autorizacion)
}

// ArchivarManos archiva el lote, solo con autorización
// declarada. Nunca borra.
func (c *Coordinador) ArchivarManos(ctx context.Context, buzon string, uids []int, quien, autorizacion string) ([]remote.CorreoResumen, error) {
	return c.correoManos(ctx, verboCorreoManos{
		nombre: "archivar", accion: "archivado",
		mano: func(b BrazoCasa, ctx context.Context, buzon string, uids []int) ([]remote.CorreoResumen, error) {
			return b.ArchivarCorreo(ctx, buzon, uids)
		},
	}, buzon, uids, quien, autorizacion)
}

// clasesRemitentes lee REMITENTES.md por secciones:
// importantes y ruido. Lo demás es conocido o nuevo.
func clasesRemitentes(dirMemoria string) (importantes, ruido map[string]bool, err error) {
	importantes, ruido = map[string]bool{}, map[string]bool{}
	crudo, err := os.ReadFile(filepath.Join(dirMemoria, "REMITENTES.md"))
	if err != nil {
		return importantes, ruido, err
	}
	seccion := ""
	for _, linea := range strings.Split(string(crudo), "\n") {
		baja := strings.ToLower(linea)
		if strings.HasPrefix(baja, "## ") {
			seccion = claseDeSeccion(baja)
			continue
		}
		for _, dominio := range reDominio.FindAllString(baja, -1) {
			switch seccion {
			case "importantes":
				importantes[dominio] = true
			case "ruido":
				ruido[dominio] = true
			}
		}
	}
	return importantes, ruido, nil
}

// claseDeSeccion lee el encabezado de la libreta por
// palabras enteras: «## Importantes» y «## Ruido»
// clasifican; una sección negada —«## No importantes»,
// «## No ruido»— no clasifica en ninguna de las dos: lo
// de ahí queda otro/nuevo, no importante por substring
// (bajas familia 2, 2026-12-15).
func claseDeSeccion(encabezado string) string {
	palabras := palabrasDe(encabezado)
	if len(palabras) > 0 && palabras[0] == "no" {
		return ""
	}
	if contienePalabra(encabezado, "importantes") {
		return "importantes"
	}
	if contienePalabra(encabezado, "ruido") {
		return "ruido"
	}
	return ""
}

// correoEsDeHoy parsea la fecha que trae el correo
// (date.received de doveadm, con o sin zona) y la
// compara en la zona local: el prefijo del texto mentía
// junto a medianoche cuando la zona del sello no era la
// de esta máquina, y una fecha ilegible con prefijo de
// hoy contaba como de hoy (bajas familia 3). Sin zona en
// el texto se lee como hora local, como hasta ahora.
func correoEsDeHoy(fecha string, ahora time.Time) bool {
	fecha = strings.TrimSpace(fecha)
	for _, formato := range []string{
		time.RFC3339,
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05 -07:00",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02",
	} {
		if instante, err := time.ParseInLocation(formato, fecha, ahora.Location()); err == nil {
			ano, mes, dia := instante.In(ahora.Location()).Date()
			anoHoy, mesHoy, diaHoy := ahora.Date()
			return ano == anoHoy && mes == mesHoy && dia == diaHoy
		}
	}
	return false
}

// Tope de importantes listados en el parte. El cuerpo no
// se lee en el parte (corrección de Esequiel, 2026-12-20):
// se nombra remitente y asunto, y el cuerpo solo se resume
// cuando él pregunta qué dice un remitente concreto.
const topeImportantesParte = 12

// ParteDiarioCorreo compone el resumen del correo con
// importancia según la libreta de Esequiel: cuenta exacta
// de la mano, lo importante sin leer primero (aunque sea
// de ayer: en el parte de las 8:30 no se pierde), otros
// de hoy, ruido contado y phishing marcado. Los números
// salen de la mano, nunca del motor (fallo 2026-12-15).
// Sin cabecera de fecha/hora en lo dicho (fallo de
// Esequiel, 2026-12-20): esa estampa es para consumo
// interno — el motor se orienta por la historia estampada
// y su línea «Ahora», y la bitácora guarda cuándo se
// compuso —, no se recita en el chat ni por voz.
func (c *Coordinador) ParteDiarioCorreo(ctx context.Context, buzon, quien string) (string, error) {
	// 1000+1 de centinela: si viene el 1001, la lista está
	// truncada y los conteos de la muestra se declaran
	// parciales, no totales (medias repasada 2026-12-15).
	lista, err := c.ListarCorreoManos(ctx, buzon, 1001, quien)
	if err != nil {
		return "", err
	}
	truncado := len(lista) > 1000
	if truncado {
		lista = lista[:1000]
	}
	importantes, ruido, errLibreta := clasesRemitentes(c.cfg.DirMemoria())
	ahora := time.Now().In(zonaCasa())
	var impSinLeer, restoHoy, phishing []remote.CorreoResumen
	impHoy, ruidoHoy, sinLeerMuestra := 0, 0, 0
	for _, correo := range lista {
		if !correo.Leido {
			sinLeerMuestra++
		}
		// Phishing sin leer se marca aunque no sea de hoy:
		// no se esconde entre importantes ni ruido, y solo
		// se archiva con fallo por lote.
		if correo.Phishing && !correo.Leido {
			phishing = append(phishing, correo)
			continue
		}
		esHoy := correoEsDeHoy(correo.Fecha, ahora)
		switch {
		case correo.Phishing:
			if esHoy {
				phishing = append(phishing, correo)
			}
		case importantes[correo.Dominio]:
			if esHoy {
				impHoy++
			}
			if !correo.Leido {
				impSinLeer = append(impSinLeer, correo)
			}
		case ruido[correo.Dominio]:
			if esHoy {
				ruidoHoy++
			}
		default:
			if esHoy {
				restoHoy = append(restoHoy, correo)
			}
		}
	}
	// La cuenta exacta de la mano manda; la muestra solo
	// vale declarada como muestra.
	cuenta := ""
	motivoSinCuenta := "sin brazo"
	if c.brazo != nil {
		cuentas, err := c.brazo.ContarCorreo(ctx)
		if err != nil {
			motivoSinCuenta = err.Error()
		} else {
			motivoSinCuenta = "la sonda no trajo el buzón " + buzon
			for _, cuentaBuzon := range cuentas {
				if cuentaBuzon.Usuario == buzon {
					cuenta = fmt.Sprintf("total %d, hoy %d, sin leer %d",
						cuentaBuzon.Total, cuentaBuzon.Hoy, cuentaBuzon.SinLeer)
				}
			}
		}
	}
	if cuenta == "" {
		cuenta = fmt.Sprintf("%d sin leer en la muestra revisada; no pude contar todo el buzón: %s", sinLeerMuestra, motivoSinCuenta)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s.\nHoy: %d importantes, %d otros, %d de ruido conocido. Phishing sin concordancia nombre-dominio: %d.\n",
		cuenta, impHoy, len(restoHoy), ruidoHoy, len(phishing))
	if truncado {
		sb.WriteString("Lista truncada a los 1000 más recientes: los conteos por clase son de esa muestra y puede haber más fuera.\n")
	}
	if errLibreta != nil {
		sb.WriteString("Libreta REMITENTES.md ilegible: la clasificación por importancia no está disponible en este parte; nadie se da por ruido ni por importante.\n")
	}
	listar := func(titulo string, correos []remote.CorreoResumen, tope int, formato func(remote.CorreoResumen) string) {
		fmt.Fprintf(&sb, "%s (%d):\n", titulo, len(correos))
		if len(correos) == 0 {
			sb.WriteString("- nada\n")
			return
		}
		for i, correo := range correos {
			if i >= tope {
				fmt.Fprintf(&sb, "- y %d más, sin listar\n", len(correos)-tope)
				break
			}
			sb.WriteString(formato(correo))
		}
	}
	// Lo importante sin leer se nombra por remitente y
	// asunto, sin cuerpo literal (corrección de Esequiel,
	// 2026-12-20): el cuerpo solo se resume cuando él
	// pregunta qué dice un remitente concreto. Phishing va
	// marcado aparte y su cuerpo nunca se lee.
	fmt.Fprintf(&sb, "Lo importante sin leer (%d):\n", len(impSinLeer))
	if len(impSinLeer) == 0 {
		sb.WriteString("- nada\n")
	}
	for i, correo := range impSinLeer {
		if i >= topeImportantesParte {
			fmt.Fprintf(&sb, "- y %d más, sin listar\n", len(impSinLeer)-topeImportantesParte)
			break
		}
		// Sin uid en lo dicho (fallo de Esequiel,
		// 2026-12-20): es identificador interno de las
		// máquinas; se nombra remitente y asunto.
		fmt.Fprintf(&sb, "- %s · %s\n", correo.De, correo.Asunto)
	}
	listar("Otros de hoy", restoHoy, 8, func(correo remote.CorreoResumen) string {
		return fmt.Sprintf("- %s · %s\n", correo.De, correo.Asunto)
	})
	if len(phishing) > 0 {
		listar("PHISHING", phishing, 12, func(correo remote.CorreoResumen) string {
			return fmt.Sprintf("- PHISHING %s · %s (%s). No abrir enlaces; archivar solo con fallo por lote, nunca borrar.\n",
				correo.De, correo.Asunto, correo.Motivo)
		})
	}
	parte := strings.TrimSpace(sb.String())
	// La fecha/hora del parte queda dentro: bitácora e
	// historia estampada orientan al motor sin recitarla.
	c.log.Evento("correo", "parte diario compuesto para "+buzon+
		" — "+ahora.Format("2006-01-02 15:04")+" America/Chicago")
	return parte, nil
}
