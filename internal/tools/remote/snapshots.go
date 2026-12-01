// Recoger las instantáneas de la Legion, incluidas las atrasadas:
// si la MSI durmió el día de la corrida, la instantánea espera
// en la Legion con su fecha real. Sin huecos.
package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"igor/internal/contrato"
)

// prefijoInstantanea nombra los archivos del recolector:
// instantanea-AAAA-MM-DD-HHMMSS.json (la fecha va en el nombre,
// para ordenar sin abrir).
const prefijoInstantanea = "instantanea-"

// NombreInstantanea construye el nombre de archivo de una corrida.
func NombreInstantanea(fecha string) string {
	// fecha viene en RFC 3339; el nombre usa su forma compacta.
	limpia := strings.NewReplacer("-", "", ":", "", "T", "-", "Z", "").Replace(fecha)
	if len(limpia) > 15 {
		limpia = limpia[:15]
	}
	return prefijoInstantanea + limpia + ".json"
}

// NombreInstantaneaValido dice si el nombre es EXACTAMENTE el
// que genera la casa: instantanea-AAAAMMDD-HHMMSS.json, con
// dígitos y un solo guion en su sitio (R-3). El nombre entra en
// un comando remoto: la lista blanca es la única puerta, y
// ningún texto libre llega al intérprete de la Legion.
func NombreInstantaneaValido(nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijoInstantanea) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoInstantanea), sufijo)
	if len(cuerpo) != 15 || cuerpo[8] != '-' {
		return false
	}
	for i := 0; i < len(cuerpo); i++ {
		if i == 8 {
			continue
		}
		if cuerpo[i] < '0' || cuerpo[i] > '9' {
			return false
		}
	}
	return true
}

// ListarInstantaneas devuelve los nombres disponibles, de la más
// vieja a la más nueva.
func (b *Brazo) ListarInstantaneas(ctx context.Context) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if NombreInstantaneaValido(e.Name()) {
				nombres = append(nombres, e.Name())
			}
		}
	} else {
		salida, err := b.EjecutarSSH(ctx, "ls -1 "+b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, linea := range strings.Split(salida, "\n") {
			linea = strings.TrimSpace(linea)
			if NombreInstantaneaValido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerInstantanea lee y decodifica una instantánea por su nombre.
func (b *Brazo) LeerInstantanea(ctx context.Context, nombre string) (contrato.Instantanea, error) {
	if !NombreInstantaneaValido(nombre) {
		return contrato.Instantanea{}, fmt.Errorf("nombre de instantánea no válido: %s", nombre)
	}
	var crudo []byte
	var err error
	if b.Local {
		crudo, err = os.ReadFile(filepath.Join(b.DirInstantaneas, nombre))
	} else {
		var salida string
		salida, err = b.EjecutarSSH(ctx, "cat "+b.DirInstantaneas+"/"+nombre)
		crudo = []byte(salida)
	}
	if err != nil {
		return contrato.Instantanea{}, err
	}
	var inst contrato.Instantanea
	if err := json.Unmarshal(crudo, &inst); err != nil {
		return contrato.Instantanea{}, fmt.Errorf("instantánea ilegible: %w", err)
	}
	return inst, nil
}
