// Recoger los ingresos de fotos de la Legion: el brazo los
// lista y los lee con la misma disciplina que los
// inventarios — el nombre entra en un comando remoto, así
// que la lista blanca de nombres es la única puerta (R-3).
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

// prefijoIngreso nombra los archivos del modo ingresar del
// recolector: ingreso-AAAA-MM-DD-HHMMSS.json.
const prefijoIngreso = "ingreso-"

// NombreIngreso construye el nombre de archivo de una
// corrida de ingreso, con la misma forma compacta que
// NombreInventario.
func NombreIngreso(fecha string) string {
	limpia := strings.NewReplacer("-", "", ":", "", "T", "-", "Z", "").Replace(fecha)
	if len(limpia) > 15 {
		limpia = limpia[:15]
	}
	return prefijoIngreso + limpia + ".json"
}

// NombreIngresoValido dice si el nombre es EXACTAMENTE el
// que genera la casa: ingreso-AAAAMMDD-HHMMSS.json.
func NombreIngresoValido(nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijoIngreso) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoIngreso), sufijo)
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

// ListarIngresos devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva.
func (b *Brazo) ListarIngresos(ctx context.Context) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if NombreIngresoValido(e.Name()) {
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
			if NombreIngresoValido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerIngreso lee y decodifica un ingreso por su nombre.
func (b *Brazo) LeerIngreso(ctx context.Context, nombre string) (contrato.IngresoFotos, error) {
	if !NombreIngresoValido(nombre) {
		return contrato.IngresoFotos{}, fmt.Errorf("nombre de ingreso no válido: %s", nombre)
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
		return contrato.IngresoFotos{}, err
	}
	var ing contrato.IngresoFotos
	if err := json.Unmarshal(crudo, &ing); err != nil {
		return contrato.IngresoFotos{}, fmt.Errorf("ingreso ilegible: %w", err)
	}
	return ing, nil
}

// ResumenIngreso cuenta un ingreso en pocas líneas: la
// cuenta de lo que entró, con los números de la mano.
func ResumenIngreso(ing contrato.IngresoFotos) string {
	var sb strings.Builder
	sb.WriteString("Ingreso de fotos del " + ing.Fecha + " desde el " + ing.Inventario + ".")
	sb.WriteString("\n- Intentadas: " + itoa(ing.Intentadas) +
		"; subidas: " + itoa(ing.Subidas) +
		"; ya estaban: " + itoa(ing.YaEstaban) +
		"; fallidas: " + itoa(ing.Fallidas) + ".")
	for _, f := range ing.Fallos {
		sb.WriteString("\n- Fallo: " + f.Ruta + " — " + f.Motivo)
	}
	if ing.Detalle != "" {
		sb.WriteString("\n- El detalle por archivo quedó en la Legion: " + ing.Detalle + ".")
	}
	for _, n := range ing.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
