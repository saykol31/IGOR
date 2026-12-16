// Las llaves de la API con nombre (W): la revocación
// individual vive aquí.
package memory

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"
)

// LlaveAPI es una llave con nombre de la API: a quién
// representa y si sigue viva. La llave en claro no vive
// en la base — solo su huella.
type LlaveAPI struct {
	Nombre   string `json:"nombre"`
	Quien    string `json:"quien"`
	Alta     string `json:"alta"`
	Revocada bool   `json:"revocada"`
}

// HuellaLlave es la huella SHA-256 de una llave: lo único
// que la base guarda y contra lo que se comprueba.
func HuellaLlave(llave string) string {
	suma := sha256.Sum256([]byte(llave))
	return hex.EncodeToString(suma[:])
}

// CrearLlave registra una llave por su huella. El nombre
// es único: dos dispositivos no comparten nombre, como no
// comparten llave.
func (a *Almacen) CrearLlave(ctx context.Context, nombre, quien, huella string) error {
	return a.escribir(ctx, func(db ejecutorSQL) error {
		_, err := db.ExecContext(ctx,
			`INSERT INTO llaves_api (nombre, quien, huella, alta) VALUES (?, ?, ?, ?)`,
			nombre, quien, huella, time.Now().UTC().Format(time.RFC3339))
		if err != nil {
			return fmt.Errorf("crear la llave %s: %w", nombre, err)
		}
		return nil
	})
}

// LlavePorHuella busca una llave por su huella: la
// presenta quien llama a la API y la base dice de quién
// es y si sigue viva.
func (a *Almacen) LlavePorHuella(ctx context.Context, huella string) (LlaveAPI, bool, error) {
	var l LlaveAPI
	var revocada string
	err := a.db.QueryRowContext(ctx,
		`SELECT nombre, quien, alta, revocada FROM llaves_api WHERE huella = ?`, huella).
		Scan(&l.Nombre, &l.Quien, &l.Alta, &revocada)
	if err == sql.ErrNoRows {
		return LlaveAPI{}, false, nil
	}
	if err != nil {
		return LlaveAPI{}, false, err
	}
	l.Revocada = revocada != ""
	return l, true, nil
}

// RevocarLlave apaga una llave por su nombre, sin tocar a
// las demás: desde ese momento la puerta la rechaza como
// a cualquier desconocida. Devuelve si existía.
func (a *Almacen) RevocarLlave(ctx context.Context, nombre string) (bool, error) {
	existe := false
	err := a.escribir(ctx, func(db ejecutorSQL) error {
		res, err := db.ExecContext(ctx,
			`UPDATE llaves_api SET revocada = ? WHERE nombre = ? AND revocada = ''`,
			time.Now().UTC().Format(time.RFC3339), nombre)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		existe = err == nil && n > 0
		return err
	})
	return existe, err
}

// ListarLlaves cuenta las llaves con nombre: quiénes son
// y cuáles siguen vivas. Las huellas no salen.
func (a *Almacen) ListarLlaves(ctx context.Context) ([]LlaveAPI, error) {
	filas, err := a.db.QueryContext(ctx,
		`SELECT nombre, quien, alta, revocada FROM llaves_api ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer filas.Close()
	var lista []LlaveAPI
	for filas.Next() {
		var l LlaveAPI
		var revocada string
		if err := filas.Scan(&l.Nombre, &l.Quien, &l.Alta, &revocada); err != nil {
			return nil, err
		}
		l.Revocada = revocada != ""
		lista = append(lista, l)
	}
	return lista, filas.Err()
}
