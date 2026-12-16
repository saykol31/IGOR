package remote

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// La mano del correo (fallo del 2026-12-10): Igor no
// supo decir cuántos correos hay porque ninguna mano
// contaba los buzones, y el motor rellenó el hueco
// inventando que el servidor de correo no existía. Esta
// mano cuenta: por buzón, total en la bandeja, los de
// hoy y los sin leer. Los números salen de la mano,
// nunca del modelo.

// SondaCorreo cuenta los buzones de poste en la Legion:
// una línea BUZON|usuario|total|hoy|sinleer por buzón.
// Sin leer es lo que vive en new más lo de cur sin la
// marca S de visto. Solo lectura: contar no toca.
const SondaCorreo = `for d in /appdata/poste/domains/penabarro.com/*/Maildir; do ` +
	`[ -d "$d" ] || continue; ` +
	`u=$(basename $(dirname "$d")); ` +
	`if [ ! -d "$d/cur" ] || [ ! -d "$d/new" ]; then echo "BUZON_ERROR|$u|sin cur/new"; continue; fi; ` +
	`t=$(find "$d/cur" "$d/new" -type f 2>/dev/null | wc -l); ` +
	`h=$(find "$d/cur" "$d/new" -type f -newermt "$(date +%F)" 2>/dev/null | wc -l); ` +
	`s=$(find "$d/new" -type f 2>/dev/null | wc -l); ` +
	`c=$(find "$d/cur" -type f ! -name "*:2,*S*" 2>/dev/null | wc -l); ` +
	`echo "BUZON|$u|$t|$h|$((s+c))"; done`

// BuzonCorreo es la cuenta de un buzón de la casa.
type BuzonCorreo struct {
	Usuario string `json:"usuario"`
	Total   int    `json:"total"`
	Hoy     int    `json:"hoy"`
	SinLeer int    `json:"sin_leer"`
}

// interpretarCorreo lee la salida de la sonda: líneas
// BUZON|usuario|total|hoy|sinleer. El ruido ajeno se salta,
// pero una línea BUZON ilegible o imposible (negativos, hoy
// o sin leer por encima del total, buzón fantasma «*» del
// glob que no casa, duplicado) tumba la cuenta con error:
// servirla sería inventar el número (bajas familia 6).
func interpretarCorreo(salida string) ([]BuzonCorreo, error) {
	var lista []BuzonCorreo
	vistos := map[string]bool{}
	for _, linea := range strings.Split(salida, "\n") {
		linea = strings.TrimSpace(linea)
		if strings.HasPrefix(linea, "BUZON_ERROR|") {
			return nil, fmt.Errorf("la sonda del correo no pudo contar un buzón: %s", linea)
		}
		partes := strings.Split(linea, "|")
		if len(partes) == 0 || partes[0] != "BUZON" {
			continue
		}
		if len(partes) != 5 {
			return nil, fmt.Errorf("línea de buzón ilegible: %q", linea)
		}
		usuario := partes[1]
		if usuario == "" || strings.ContainsAny(usuario, "*?/ \\t") || vistos[usuario] {
			return nil, fmt.Errorf("buzón fantasma o duplicado en la sonda: %q", linea)
		}
		vistos[usuario] = true
		total, err1 := strconv.Atoi(partes[2])
		hoy, err2 := strconv.Atoi(partes[3])
		sinLeer, err3 := strconv.Atoi(partes[4])
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, fmt.Errorf("cuenta de buzón ilegible: %q", linea)
		}
		if total < 0 || hoy < 0 || sinLeer < 0 || hoy > total || sinLeer > total {
			return nil, fmt.Errorf("cuenta de buzón imposible: %q", linea)
		}
		lista = append(lista, BuzonCorreo{
			Usuario: usuario, Total: total, Hoy: hoy, SinLeer: sinLeer,
		})
	}
	sort.Slice(lista, func(i, j int) bool { return lista[i].Usuario < lista[j].Usuario })
	return lista, nil
}

// ContarCorreo corre la sonda por el brazo y devuelve la
// cuenta de cada buzón. Sin brazo o sin respuesta, error
// con nombre: el hueco se dice, no se rellena.
func (b *Brazo) ContarCorreo(ctx context.Context) ([]BuzonCorreo, error) {
	salida, err := b.ejecutar(ctx, SondaCorreo)
	if err != nil {
		return nil, fmt.Errorf("la mano del correo no pudo contar en la Legion: %w", err)
	}
	lista, err := interpretarCorreo(salida)
	if err != nil {
		return nil, err
	}
	if len(lista) == 0 {
		return nil, fmt.Errorf("la sonda del correo no devolvió ningún buzón")
	}
	return lista, nil
}

// textoCorreo dice la cuenta en una frase por buzón, con
// el total de la casa al final.
func textoCorreo(lista []BuzonCorreo) string {
	var frases []string
	total, hoy, sinLeer := 0, 0, 0
	for _, buzon := range lista {
		frases = append(frases, fmt.Sprintf("%s: %d correos (hoy %d, sin leer %d)",
			buzon.Usuario, buzon.Total, buzon.Hoy, buzon.SinLeer))
		total += buzon.Total
		hoy += buzon.Hoy
		sinLeer += buzon.SinLeer
	}
	return "Correo de la casa — " + strings.Join(frases, "; ") +
		fmt.Sprintf(". Total: %d correos (hoy %d, sin leer %d).", total, hoy, sinLeer)
}
