// Recoger los censos de red de la Legion: el brazo los
// lista y los lee con la misma disciplina que los
// inventarios — el nombre entra en un comando remoto,
// así que la lista blanca de nombres es la única puerta
// (R-3).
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

// prefijoCenso nombra los archivos del modo red del
// recolector: censo-AAAA-MM-DD-HHMMSS.json.
const prefijoCenso = "censo-"

// NombreCenso construye el nombre de archivo de una
// corrida de censo, con la misma forma compacta que
// NombreInventario.
func NombreCenso(fecha string) string {
	limpia := strings.NewReplacer("-", "", ":", "", "T", "-", "Z", "").Replace(fecha)
	if len(limpia) > 15 {
		limpia = limpia[:15]
	}
	return prefijoCenso + limpia + ".json"
}

// NombreCensoValido dice si el nombre es EXACTAMENTE el
// que genera la casa: censo-AAAAMMDD-HHMMSS.json.
func NombreCensoValido(nombre string) bool {
	const sufijo = ".json"
	if !strings.HasPrefix(nombre, prefijoCenso) || !strings.HasSuffix(nombre, sufijo) {
		return false
	}
	cuerpo := strings.TrimSuffix(strings.TrimPrefix(nombre, prefijoCenso), sufijo)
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

// ListarCensos devuelve los nombres disponibles, de la
// corrida más vieja a la más nueva.
func (b *Brazo) ListarCensos(ctx context.Context) ([]string, error) {
	var nombres []string
	if b.Local {
		entradas, err := os.ReadDir(b.DirInstantaneas)
		if err != nil {
			return nil, err
		}
		for _, e := range entradas {
			if NombreCensoValido(e.Name()) {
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
			if NombreCensoValido(linea) {
				nombres = append(nombres, linea)
			}
		}
	}
	sort.Strings(nombres)
	return nombres, nil
}

// LeerCenso lee y decodifica un censo por su nombre.
func (b *Brazo) LeerCenso(ctx context.Context, nombre string) (contrato.CensoRed, error) {
	if !NombreCensoValido(nombre) {
		return contrato.CensoRed{}, fmt.Errorf("nombre de censo no válido: %s", nombre)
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
		return contrato.CensoRed{}, err
	}
	var censo contrato.CensoRed
	if err := json.Unmarshal(crudo, &censo); err != nil {
		return contrato.CensoRed{}, fmt.Errorf("censo ilegible: %w", err)
	}
	return censo, nil
}

// ResumenCenso cuenta un censo en pocas líneas: los
// dispositivos que respondieron, con su IP, su MAC y el
// nombre que la casa les conoce — el informe del que
// Igor responde cuando le preguntan por la red.
func ResumenCenso(censo contrato.CensoRed) string {
	var sb strings.Builder
	sb.WriteString("Censo de red del " + censo.Fecha + " tomado en " + censo.Maquina +
		" (" + censo.Propia + ", interfaz " + censo.Interfaz + ").")
	sb.WriteString("\n- Red barrida: " + censo.Red + ".")
	sb.WriteString("\n- Dispositivos que respondieron: " + itoa(censo.Total) + ".")
	for _, d := range censo.Dispositivos {
		linea := "\n- " + d.IP + " — MAC " + d.MAC
		if d.Nombre != "" {
			linea += " — " + d.Nombre
		}
		linea += " (" + d.Estado + ")"
		sb.WriteString(linea)
	}
	for _, n := range censo.Notas {
		sb.WriteString("\n- Nota: " + n)
	}
	return sb.String()
}
