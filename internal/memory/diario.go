// El diario de operaciones encadenado (X): cada asiento
// lleva la huella del anterior, y cualquier edición
// posterior rompe la cadena donde se hizo.
package memory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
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
	return migrarSelloDiario(db)
}

// migrarSelloDiario crea el sello de cola del diario (bajas
// familia 9): cuántos asientos encadenados hay, la última
// huella y su id, guardados aparte de la cadena. Sin sello,
// borrar las últimas líneas dejaba una cadena más corta que
// verificaba intacta. Un disparador actualiza el sello en
// la misma transacción de cada asiento nuevo, así que el
// sello no depende de que quien inserta se acuerde; borrar
// filas no lo actualiza y el truncamiento se detecta. El
// sello nace de la cadena tal como está al migrar: un
// truncamiento anterior a esta migración no se puede
// detectar a toro pasado, como las filas anteriores a X.
// Si la tabla del sello ya existía y su fila falta, no se
// resiembra: la verificación lo declara roto.
func migrarSelloDiario(db *sql.DB) error {
	var existia int
	err := db.QueryRow(`SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'diario_sello'`).Scan(&existia)
	if err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS diario_sello (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		encadenadas INTEGER NOT NULL,
		ultima TEXT NOT NULL,
		ultimo_id INTEGER NOT NULL
	)`); err != nil {
		return err
	}
	if existia == 0 {
		if _, err := db.Exec(`INSERT INTO diario_sello (id, encadenadas, ultima, ultimo_id)
			SELECT 1, COUNT(*),
				COALESCE((SELECT huella FROM operations WHERE huella != '' ORDER BY id DESC LIMIT 1), ?),
				COALESCE(MAX(id), 0)
			FROM operations WHERE huella != ''`, genesisDiario); err != nil {
			return err
		}
	}
	_, err = db.Exec(`CREATE TRIGGER IF NOT EXISTS diario_sello_al_insertar
		AFTER INSERT ON operations WHEN NEW.huella != ''
		BEGIN
			UPDATE diario_sello
			SET encadenadas = encadenadas + 1, ultima = NEW.huella, ultimo_id = NEW.id
			WHERE id = 1;
		END`)
	return err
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
// fila donde la cadena se rompe. Al final coteja la cola
// contra el sello guardado aparte: una cadena truncada
// por el final no pasa por intacta (bajas familia 9).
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
	var ultimoID int64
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
		ultimoID = id
	}
	if err := filas.Err(); err != nil {
		return v, err
	}
	if err := filas.Close(); err != nil {
		return v, err
	}
	var selladas, selloUltimoID int64
	var selloUltima string
	err = a.db.QueryRowContext(ctx,
		`SELECT encadenadas, ultima, ultimo_id FROM diario_sello WHERE id = 1`).
		Scan(&selladas, &selloUltima, &selloUltimoID)
	if errors.Is(err, sql.ErrNoRows) {
		// Sin sello no hay cola que valga: roto, declarado.
		v.Intacto = false
		v.RotaEn = ultimoID
		return v, nil
	}
	if err != nil {
		return VerificacionDiario{}, err
	}
	if selladas != int64(v.Encadenadas) || selloUltima != esperada || selloUltimoID != ultimoID {
		v.Intacto = false
		v.RotaEn = ultimoID
		if selloUltimoID > ultimoID {
			// La cola que falta: el último asiento sellado.
			v.RotaEn = selloUltimoID
		}
	}
	return v, nil
}
