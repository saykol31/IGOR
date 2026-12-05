// El diario de operaciones encadenado (X): cada asiento
// lleva la huella del anterior, y cualquier edición
// posterior rompe la cadena donde se hizo.
package memory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"io"
)

// genesisDiario es la «huella anterior» de la primera
// fila encadenada: la cadena empieza con X, y las filas
// anteriores a X quedan fuera — su contenido no se puede
// encadenar con verdad a toro pasado.
const genesisDiario = "GENESIS"

// huellaOperacion calcula la huella de un asiento: la de
// su antecesor y su contenido entero, en un solo resumen.
func huellaOperacion(previa, herramienta, accion string, autorizada bool, resultado, creada string) string {
	aut := "0"
	if autorizada {
		aut = "1"
	}
	h := sha256.New()
	for _, campo := range []string{previa, herramienta, accion, aut, resultado, creada} {
		io.WriteString(h, campo)
		h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// migrarDiario añade las columnas de la cadena a la tabla
// de operaciones si aún no están (idempotente, como la de
// los pasos de P).
func migrarDiario(db *sql.DB) error {
	filas, err := db.Query(`PRAGMA table_info(operations)`)
	if err != nil {
		return err
	}
	defer filas.Close()
	tienePrevia, tieneHuella := false, false
	for filas.Next() {
		var cid, notnull, pk int
		var nombre, tipo string
		var defecto sql.NullString
		if err := filas.Scan(&cid, &nombre, &tipo, &notnull, &defecto, &pk); err != nil {
			return err
		}
		switch nombre {
		case "previa":
			tienePrevia = true
		case "huella":
			tieneHuella = true
		}
	}
	if err := filas.Err(); err != nil {
		return err
	}
	if err := filas.Close(); err != nil {
		return err
	}
	if !tienePrevia {
		if _, err := db.Exec(`ALTER TABLE operations ADD COLUMN previa TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	if !tieneHuella {
		if _, err := db.Exec(`ALTER TABLE operations ADD COLUMN huella TEXT NOT NULL DEFAULT ''`); err != nil {
			return err
		}
	}
	return nil
}

// VerificacionDiario es el resultado de recorrer la
// cadena: cuántos asientos la forman y si está intacta.
type VerificacionDiario struct {
	Encadenadas int   `json:"encadenadas"`
	Intacto     bool  `json:"intacto"`
	RotaEn      int64 `json:"rota_en,omitempty"`
}

// VerificarDiario recorre los asientos encadenados en
// orden y recomputa cada huella: la primera que no case
// — contenido editado o eslabón cambiado — nombra la
// fila donde la cadena se rompe.
func (a *Almacen) VerificarDiario(ctx context.Context) (VerificacionDiario, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT id, tool, action, authorized, result, created_at, previa, huella
		 FROM operations WHERE huella != '' ORDER BY id`)
	if err != nil {
		return VerificacionDiario{}, err
	}
	defer filas.Close()
	v := VerificacionDiario{Intacto: true}
	esperada := genesisDiario
	for filas.Next() {
		var id int64
		var herramienta, accion, resultado, creada, previa, huella string
		var aut int
		if err := filas.Scan(&id, &herramienta, &accion, &aut, &resultado, &creada, &previa, &huella); err != nil {
			return VerificacionDiario{}, err
		}
		v.Encadenadas++
		recalculada := huellaOperacion(previa, herramienta, accion, aut == 1, resultado, creada)
		if previa != esperada || recalculada != huella {
			v.Intacto = false
			v.RotaEn = id
			return v, nil
		}
		esperada = huella
	}
	return v, filas.Err()
}
