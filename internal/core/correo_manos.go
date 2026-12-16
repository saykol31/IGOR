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

// ParteDiarioCorreo compone el parte del día con
// importancia según la libreta de Esequiel: primero los
// importantes sin leer, luego el resto sin leer, el
// ruido contado aparte. Lo que no sabe clasificar lo
// dice nuevo, no lo inventa.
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
	ahora := time.Now()
	hoy := ahora.Format("2006-01-02")
	var imp, resto, phishing []remote.CorreoResumen
	ruidoHoy, sinLeer := 0, 0
	for _, correo := range lista {
		if !correo.Leido {
			sinLeer++
		}
		// Phishing sin leer se marca en el parte aunque no
		// sea de hoy: no se esconde entre importantes ni
		// ruido, y solo se archiva con fallo por lote.
		if correo.Phishing && !correo.Leido {
			phishing = append(phishing, correo)
			continue
		}
		if !correoEsDeHoy(correo.Fecha, ahora) {
			continue
		}
		switch {
		case correo.Phishing:
			phishing = append(phishing, correo)
		case importantes[correo.Dominio]:
			imp = append(imp, correo)
		case ruido[correo.Dominio]:
			ruidoHoy++
		default:
			resto = append(resto, correo)
		}
	}
	// El sin-leer de la bandeja sale de la cuenta exacta de
	// la mano; el de la muestra solo vale si no truncó.
	sinLeerTexto := fmt.Sprintf("%d sin leer en la muestra revisada", sinLeer)
	if c.brazo != nil {
		if cuentas, err := c.brazo.ContarCorreo(ctx); err == nil {
			for _, cuenta := range cuentas {
				if cuenta.Usuario == buzon {
					sinLeerTexto = fmt.Sprintf("%d sin leer en la bandeja (cuenta exacta de la mano)", cuenta.SinLeer)
				}
			}
		}
	}
	alcance := "Hoy"
	if truncado {
		alcance = "Hoy, en la muestra de los 1000 más recientes (lista truncada: conteos parciales, puede haber más fuera de la muestra)"
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Parte de correo de %s, %s: %s. %s: %d importantes, %d otros, %d de ruido conocido. Phishing sin concordancia nombre-dominio: %d.\n",
		buzon, hoy, sinLeerTexto, alcance, len(imp), len(resto), ruidoHoy, len(phishing))
	if errLibreta != nil {
		sb.WriteString("Libreta REMITENTES.md ilegible: la clasificación por importancia no está disponible en este parte; nadie se da por ruido ni por importante.\n")
	}
	for _, correo := range phishing {
		fmt.Fprintf(&sb, "PHISHING uid %d · %s · %s (%s). No abrir enlaces; archivar solo con fallo por lote, nunca borrar.\n", correo.UID, correo.De, correo.Asunto, correo.Motivo)
	}
	for _, correo := range imp {
		fmt.Fprintf(&sb, "IMPORTANTE uid %d · %s · %s\n", correo.UID, correo.De, correo.Asunto)
	}
	for _, correo := range resto {
		fmt.Fprintf(&sb, "uid %d · %s · %s\n", correo.UID, correo.De, correo.Asunto)
	}
	parte := strings.TrimSpace(sb.String())
	c.log.Evento("correo", "parte diario compuesto para "+buzon)
	return parte, nil
}
