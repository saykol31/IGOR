// Las llaves con nombre de la API (W): crear, listar y
// revocar. Solo Esequiel administra llaves — como solo él
// concede aprobaciones.
package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"

	"igor/internal/core"
	"igor/internal/memory"
)

// manejarCrearLlave acuña una llave para un nombre (un
// dispositivo, un cliente): la llave en claro se devuelve
// UNA vez en esta respuesta y nunca más — la base guarda
// solo su huella.
func (s *Servidor) manejarCrearLlave(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel administra las llaves")
		return
	}
	if s.igor.Memoria == nil {
		escribirError(w, http.StatusInternalServerError, "la memoria no está conectada")
		return
	}
	var entrada struct {
		Nombre string `json:"nombre"`
		Quien  string `json:"quien"`
	}
	if err := decodificar(r, &entrada); err != nil {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible")
		return
	}
	// Un nombre de solo espacios no es un nombre (familia
	// 5); el que vale se guarda sin los bordes.
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	if entrada.Nombre == "" {
		escribirError(w, http.StatusBadRequest, "la llave necesita un nombre")
		return
	}
	if entrada.Quien != core.QuienEsequiel && entrada.Quien != core.QuienMuse {
		escribirError(w, http.StatusBadRequest, "quién no válido para una llave: "+entrada.Quien)
		return
	}
	var cruda [32]byte
	if _, err := rand.Read(cruda[:]); err != nil {
		escribirError(w, http.StatusInternalServerError, "sin azar para acuñar la llave")
		return
	}
	llave := hex.EncodeToString(cruda[:])
	if err := s.igor.Memoria.CrearLlave(r.Context(), entrada.Nombre, entrada.Quien, memory.HuellaLlave(llave)); err != nil {
		// El nombre repetido es conflicto; un fallo de la
		// base no se disfraza de conflicto (familia 5).
		if strings.Contains(err.Error(), "UNIQUE constraint") {
			escribirError(w, http.StatusConflict, err.Error())
		} else {
			escribirError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}
	s.igor.Log.Evento("llave", "creada la llave «"+entrada.Nombre+"» para "+entrada.Quien)
	escribirJSON(w, http.StatusCreated, map[string]string{
		"nombre": entrada.Nombre, "quien": entrada.Quien, "llave": llave,
	})
}

// manejarListarLlaves cuenta las llaves con nombre y su
// estado; las huellas no salen.
func (s *Servidor) manejarListarLlaves(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel administra las llaves")
		return
	}
	if s.igor.Memoria == nil {
		escribirError(w, http.StatusInternalServerError, "la memoria no está conectada")
		return
	}
	lista, err := s.igor.Memoria.ListarLlaves(r.Context())
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if lista == nil {
		lista = []memory.LlaveAPI{}
	}
	escribirJSON(w, http.StatusOK, lista)
}

// manejarRevocarLlave apaga una llave por su nombre: la
// puerta la rechaza desde ese momento y ninguna otra
// llave se entera.
func (s *Servidor) manejarRevocarLlave(w http.ResponseWriter, r *http.Request) {
	if identidadDe(r) != core.QuienEsequiel {
		escribirError(w, http.StatusForbidden, "solo Esequiel administra las llaves")
		return
	}
	if s.igor.Memoria == nil {
		escribirError(w, http.StatusInternalServerError, "la memoria no está conectada")
		return
	}
	var entrada struct {
		Nombre string `json:"nombre"`
	}
	if err := decodificar(r, &entrada); err != nil || strings.TrimSpace(entrada.Nombre) == "" {
		escribirError(w, http.StatusBadRequest, "cuerpo ilegible o sin nombre")
		return
	}
	entrada.Nombre = strings.TrimSpace(entrada.Nombre)
	existe, err := s.igor.Memoria.RevocarLlave(r.Context(), entrada.Nombre)
	if err != nil {
		escribirError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if !existe {
		escribirError(w, http.StatusNotFound, "no hay llave viva con ese nombre: "+entrada.Nombre)
		return
	}
	s.igor.Log.Evento("llave", "revocada la llave «"+entrada.Nombre+"»")
	escribirJSON(w, http.StatusOK, map[string]any{"nombre": entrada.Nombre, "revocada": true})
}
