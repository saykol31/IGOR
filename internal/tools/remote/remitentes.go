package remote

import (
	"context"
	"fmt"
	"net/mail"
	"sort"
	"strings"
)

// La mano de los remitentes (fallo del 2026-12-10, piso
// 2 del circuito del correo): quién escribió a la casa
// en los últimos siete días y cuántas veces, por
// dominio. Con esa cuenta el vigía del correo propone
// clasificar al desconocido frecuente, como Esequiel
// clasificó a mano el censo de hoy.

// SondaRemitentes lee la cabecera From de cada correo
// de los últimos siete días en todos los buzones de la
// casa. Solo la cabecera: el awk para en la línea en
// blanco, porque el grep por todo el archivo tomaba un
// «From:» del cuerpo si faltaba la cabecera (bajas
// familia 6). Sin ningún buzón marca REMITENTES_ERROR
// en vez de devolver cero remitentes inventados. Solo
// lectura: leer la cabecera no toca el correo.
const SondaRemitentes = `encontrado=0; ` +
	`for d in /appdata/poste/domains/penabarro.com/*/Maildir/cur ` +
	`/appdata/poste/domains/penabarro.com/*/Maildir/new; do ` +
	`[ -d "$d" ] || continue; encontrado=1; ` +
	`find "$d" -type f -newermt "7 days ago" -exec awk '` +
	`FNR==1 { if (de != "") print de; de=""; enCab=1 } ` +
	`enCab && /^\r?$/ { if (de != "") print de; de=""; enCab=0; nextfile } ` +
	`enCab && /^[ \t]/ { if (de != "") de=de " " $0; next } ` +
	`enCab && tolower(substr($0,1,5))=="from:" { if (de == "") de=$0; next } ` +
	`END { if (de != "") print de }' {} + 2>/dev/null; done; ` +
	`[ "$encontrado" = 1 ] || echo "REMITENTES_ERROR|sin buzones"`

// dominioDeFrom extrae y valida el dominio real. El nombre
// visible entrecomillado no puede plantar otra dirección:
// manda la dirección que parsea net/mail, y el dominio sale
// normalizado (minúsculas, sin punto final) o vacío.
func dominioDeFrom(linea string) string {
	texto := strings.TrimSpace(linea)
	if i := strings.Index(texto, ":"); i >= 0 && strings.EqualFold(strings.TrimSpace(texto[:i]), "from") {
		texto = strings.TrimSpace(texto[i+1:])
	}
	direccion := ""
	if a, err := mail.ParseAddress(texto); err == nil {
		direccion = a.Address
	} else {
		for _, palabra := range strings.Fields(texto) {
			palabra = strings.Trim(palabra, "<>\"',;")
			if strings.Count(palabra, "@") == 1 {
				direccion = palabra
				break
			}
		}
	}
	arroba := strings.LastIndex(direccion, "@")
	if arroba <= 0 || arroba == len(direccion)-1 || strings.Count(direccion, "@") != 1 {
		return ""
	}
	dominio := strings.TrimSuffix(strings.ToLower(direccion[arroba+1:]), ".")
	if len(dominio) > 253 || !strings.Contains(dominio, ".") {
		return ""
	}
	for _, etiqueta := range strings.Split(dominio, ".") {
		if etiqueta == "" || len(etiqueta) > 63 || etiqueta[0] == '-' || etiqueta[len(etiqueta)-1] == '-' {
			return ""
		}
		for _, r := range etiqueta {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				return ""
			}
		}
	}
	return dominio
}

// interpretarRemitentes cuenta los correos por dominio
// desde las cabeceras From de la sonda.
func interpretarRemitentes(salida string) map[string]int {
	cuentas := map[string]int{}
	for _, linea := range strings.Split(salida, "\n") {
		if dominio := dominioDeFrom(linea); dominio != "" {
			cuentas[dominio]++
		}
	}
	return cuentas
}

// ContarRemitentes corre la sonda por el brazo y
// devuelve la cuenta de correos por dominio remitente
// en los últimos siete días.
func (b *Brazo) ContarRemitentes(ctx context.Context) (map[string]int, error) {
	salida, err := b.ejecutar(ctx, SondaRemitentes)
	if err != nil {
		return nil, fmt.Errorf("la mano de los remitentes no pudo contar en la Legion: %w", err)
	}
	for _, linea := range strings.Split(salida, "\n") {
		if strings.HasPrefix(strings.TrimSpace(linea), "REMITENTES_ERROR|") {
			return nil, fmt.Errorf("la mano de los remitentes no encontró buzones en la Legion: cuenta desconocida, no cero")
		}
	}
	return interpretarRemitentes(salida), nil
}

// dominiosOrdenados lista los dominios de una cuenta en
// orden estable, para que las rondas y los exámenes
// digan siempre lo mismo.
func dominiosOrdenados(cuentas map[string]int) []string {
	dominios := make([]string, 0, len(cuentas))
	for dominio := range cuentas {
		dominios = append(dominios, dominio)
	}
	sort.Strings(dominios)
	return dominios
}
