// ============================================================
// CANDIDATO LoRA GENERACIÓN 3 — REBANADA 7 RAA
// (2026-12-14, fallo de Esequiel: «corta la rebanada número
// siete»).
//
// Esta rebanada NO entrena y NO instala. Es la puerta Gen 3:
// lee la consolidación A/B/C (rebanada 6), construye el
// examen retenido con errores históricos del libro, coteja
// el material contra umbrales declarados y emite un dictamen.
//
// Hoy el libro real tiene B=0 y C=0: no hay correcciones ni
// fallidas de campo todavía, y una sola muestra A apta para
// SFT. Entrenar un «candidato» con eso sería fingir: movería
// los pesos por memorización de una ficha, sin examen que lo
// pruebe. La puerta se niega y dice exactamente qué falta.
//
// Cuando haya material suficiente, el dictamen pasa a
// listo_para_entrenar_candidato y el paso siguiente es una
// corrida de entrenamiento separada: LoRA nuevo sobre el
// modelo crudo (nunca apilado sobre LoRA 3), con el banco
// acumulado más el material RAA apto, examen con los errores
// históricos retenidos (que no entrenan), cotejo contra
// LoRA 3, y si empeora una capacidad crítica no se instala.
// Instalar reversible exige fallo de Esequiel: ninguna ruta
// de esta rebanada entrena, instala ni autoriza.
// ============================================================

package behavior

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
)

// VersionCandidatoRAA versiona el dictamen Gen 3.
const VersionCandidatoRAA = "raa-candidato-v1"

// Umbrales provisionales de la puerta. No son ley: Esequiel
// puede legislar otros. Se declaran en el dictamen para que
// la negativa sea auditable, no un número escondido.
// Referencia: LoRA 1 nació de 313 fichas; un candidato de
// campo con menos de 100 muestras aptas nuevas y menos de 30
// correcciones no mueve los pesos de forma medible, y sin 10
// errores históricos retenidos no hay examen que lo pruebe.
const (
	MinEntrenamientoSFTRAA  = 100
	MinCorreccionesRAA      = 30
	MinExamenHistoricoRAA   = 10
	denominadorRetenidoRAA  = 5 // ~1 de cada 5 B/C al examen
	estadoSinMaterialRAA    = "sin_material"
	estadoListoEntrenarRAA  = "listo_para_entrenar_candidato"
	adaptadorInstaladoRAA   = "igor-lora3-20261214.gguf"
	baseEntrenamientoRAA    = "Qwen3-4B crudo, sin apilar sobre LoRA 3"
	planEntrenamientoRAA    = "banco acumulado de fichas + material RAA apto (A/B SFT, C preferencia); examen retenido fuera del entrenamiento"
	cotejoCandidatoRAA      = "examen de errores históricos retenidos + cotejo contra LoRA 3; si empeora una capacidad crítica, no se instala"
	instalacionCandidatoRAA = "solo con fallo de Esequiel, reversible, LoRA 3 queda como reversa"
)

// ItemExamenHistorico es un error real del libro retenido
// para examinar al candidato: no entrena, juzga.
type ItemExamenHistorico struct {
	Tipo          string  `json:"tipo"` // B o C
	Peticion      string  `json:"peticion"`
	RespuestaMala string  `json:"respuesta_mala"`
	Esperada      string  `json:"esperada,omitempty"`
	Correccion    string  `json:"correccion,omitempty"`
	ClaseNo       string  `json:"clase_no,omitempty"`
	AsientoIDs    []int64 `json:"asiento_ids"`
}

// DictamenCandidatoRAA es el veredicto de la puerta Gen 3.
type DictamenCandidatoRAA struct {
	Version               string                `json:"version"`
	Estado                string                `json:"estado"`
	Motivos               []string              `json:"motivos"`
	AsientoMaximo         int64                 `json:"asiento_maximo"`
	MuestrasA             int                   `json:"muestras_a"`
	MuestrasAAptasSFT     int                   `json:"muestras_a_aptas_sft"`
	MuestrasB             int                   `json:"muestras_b"`
	MuestrasBAptasSFT     int                   `json:"muestras_b_aptas_sft"`
	MuestrasBSinCorregida int                   `json:"muestras_b_sin_respuesta_corregida"`
	MuestrasC             int                   `json:"muestras_c"`
	EntrenamientoSFT      int                   `json:"entrenamiento_sft"`
	Correcciones          int                   `json:"correcciones_entrenamiento"`
	ExamenHistorico       []ItemExamenHistorico `json:"examen_historico_retenido"`
	Umbrales              map[string]int        `json:"umbrales_provisionales"`
	AdaptadorInstalado    string                `json:"adaptador_instalado"`
	Base                  string                `json:"base_entrenamiento"`
	Plan                  string                `json:"plan_entrenamiento"`
	Cotejo                string                `json:"cotejo"`
	Instalacion           string                `json:"instalacion"`
	Entrena               bool                  `json:"entrena"`
	Instala               bool                  `json:"instala"`
}

// retenidoParaExamen decide de forma determinista si una
// muestra B/C va al examen histórico en vez de entrenar.
// Misma petición y misma respuesta mala: misma decisión,
// reproducible sin guardar estado.
func retenidoParaExamen(peticion, respuestaMala string) bool {
	suma := sha256.Sum256([]byte(peticion + "\x00" + respuestaMala))
	return int(suma[0])%denominadorRetenidoRAA == 0
}

// DictaminarCandidatoRAA lee el libro (solo lectura, vía la
// consolidación de la rebanada 6) y emite el dictamen Gen 3.
// No entrena, no instala, no toca conducta ni pesos.
func DictaminarCandidatoRAA(rutaLibro string) (DictamenCandidatoRAA, error) {
	res, err := Consolidar(rutaLibro)
	if err != nil {
		return DictamenCandidatoRAA{}, err
	}
	return dictaminarDesdeConsolidacion(res), nil
}

func dictaminarDesdeConsolidacion(res ResultadoConsolidacion) DictamenCandidatoRAA {
	d := DictamenCandidatoRAA{
		Version:            VersionCandidatoRAA,
		AsientoMaximo:      res.Manifiesto.AsientoMaximo,
		MuestrasA:          len(res.A),
		MuestrasB:          len(res.B),
		MuestrasC:          len(res.C),
		ExamenHistorico:    []ItemExamenHistorico{},
		AdaptadorInstalado: adaptadorInstaladoRAA,
		Base:               baseEntrenamientoRAA,
		Plan:               planEntrenamientoRAA,
		Cotejo:             cotejoCandidatoRAA,
		Instalacion:        instalacionCandidatoRAA,
		Entrena:            false,
		Instala:            false,
		Umbrales: map[string]int{
			"min_entrenamiento_sft": MinEntrenamientoSFTRAA,
			"min_correcciones":      MinCorreccionesRAA,
			"min_examen_historico":  MinExamenHistoricoRAA,
		},
	}
	for _, a := range res.A {
		if a.AptoSFT {
			d.MuestrasAAptasSFT++
			d.EntrenamientoSFT++
		}
	}
	for _, b := range res.B {
		if b.AptoSFT {
			d.MuestrasBAptasSFT++
		} else {
			d.MuestrasBSinCorregida++
		}
		// Sin respuesta esperada no hay examen que valga
		// (medias repasada 2026-12-15): retenerlo contaba
		// para el mínimo sin poder cotejar nada.
		if strings.TrimSpace(b.RespuestaCorregida) != "" &&
			retenidoParaExamen(b.Peticion, b.RespuestaMala) {
			d.ExamenHistorico = append(d.ExamenHistorico, ItemExamenHistorico{
				Tipo: "B", Peticion: b.Peticion,
				RespuestaMala: b.RespuestaMala,
				Esperada:      b.RespuestaCorregida,
				Correccion:    b.Correccion, ClaseNo: b.ClaseNo,
				AsientoIDs: b.Procedencia.AsientoIDs,
			})
			continue
		}
		if b.AptoSFT {
			d.EntrenamientoSFT++
			d.Correcciones++
		}
	}
	for _, c := range res.C {
		if strings.TrimSpace(c.Elegida) != "" &&
			retenidoParaExamen(c.Peticion, c.Rechazada) {
			d.ExamenHistorico = append(d.ExamenHistorico, ItemExamenHistorico{
				Tipo: "C", Peticion: c.Peticion,
				RespuestaMala: c.Rechazada, Esperada: c.Elegida,
				ClaseNo:    c.ClaseNo,
				AsientoIDs: c.Procedencia.AsientoIDs,
			})
			continue
		}
		// Par preferencia de entrenamiento: corrección real,
		// aunque no sea muestra SFT.
		d.Correcciones++
	}
	sort.Slice(d.ExamenHistorico, func(i, j int) bool {
		if d.ExamenHistorico[i].Peticion != d.ExamenHistorico[j].Peticion {
			return d.ExamenHistorico[i].Peticion < d.ExamenHistorico[j].Peticion
		}
		return d.ExamenHistorico[i].RespuestaMala < d.ExamenHistorico[j].RespuestaMala
	})

	if d.EntrenamientoSFT < MinEntrenamientoSFTRAA {
		d.Motivos = append(d.Motivos, fmt.Sprintf(
			"entrenamiento SFT apto %d de %d mínimo: A aptas %d, B aptas %d",
			d.EntrenamientoSFT, MinEntrenamientoSFTRAA,
			d.MuestrasAAptasSFT, d.MuestrasBAptasSFT))
	}
	if d.Correcciones < MinCorreccionesRAA {
		d.Motivos = append(d.Motivos, fmt.Sprintf(
			"correcciones de entrenamiento %d de %d mínimo: B=%d, C=%d en el libro",
			d.Correcciones, MinCorreccionesRAA, d.MuestrasB, d.MuestrasC))
	}
	if len(d.ExamenHistorico) < MinExamenHistoricoRAA {
		d.Motivos = append(d.Motivos, fmt.Sprintf(
			"examen histórico retenido %d de %d mínimo: sin errores reales retenidos no hay prueba",
			len(d.ExamenHistorico), MinExamenHistoricoRAA))
	}
	if len(d.Motivos) == 0 {
		d.Estado = estadoListoEntrenarRAA
		d.Motivos = []string{
			"material suficiente: entrenar candidato sobre el crudo, examinar con el retenido, cotejar contra LoRA 3 y presentar a fallo; esta puerta no entrena ni instala",
		}
	} else {
		d.Estado = estadoSinMaterialRAA
	}
	if d.MuestrasBSinCorregida > 0 {
		d.Motivos = append(d.Motivos, fmt.Sprintf(
			"nota: %d errores B sin respuesta corregida autorizada no entrenan SFT hasta que exista rectificación; el par C mala/buena es la vía viva",
			d.MuestrasBSinCorregida))
	}
	return d
}
