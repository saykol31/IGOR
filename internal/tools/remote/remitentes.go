package remote

import (
	"context"
	"fmt"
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
// casa. Solo lectura: leer la cabecera no toca el
// correo.
const SondaRemitentes = `find /appdata/poste/domains/penabarro.com/*/Maildir/cur ` +
	`/appdata/poste/domains/penabarro.com/*/Maildir/new -type f ` +
	`-newermt "7 days ago" -exec grep -i -h -m1 "^From:" {} + 2>/dev/null`

// dominioDeFrom extrae el dominio del remitente de una
// cabecera From: la dirección entre ángulos si la hay,
// o la palabra con arroba si viene desnuda. Sin dominio
// legible, cadena vacía.
func dominioDeFrom(linea string) string {
	texto := strings.TrimSpace(linea)
	if i := strings.Index(texto, "<"); i >= 0 {
		if j := strings.Index(texto[i:], ">"); j > 0 {
			texto = texto[i+1 : i+j]
		}
	}
	for _, palabra := range strings.Fields(texto) {
		palabra = strings.Trim(palabra, "<>\"',;")
		if arroba := strings.LastIndex(palabra, "@"); arroba > 0 && arroba < len(palabra)-1 {
			return strings.ToLower(palabra[arroba+1:])
		}
	}
	return ""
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
