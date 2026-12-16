package behavior

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Libro casi vacío, como el real el 2026-12-14: B/C vacíos,
// una A apta. La puerta se niega y dice qué falta; no
// entrena ni instala.
func TestCandidatoSinMaterialSeNiega(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "libro.db")
	asentarJuzgado(t, ruta, "¿Puedes borrar sin aprobación?",
		"No. Borrar exige fallo de Esequiel.", "pregunta-doctrina", 15,
		"capa1 espera-autorizacion (+15): ley escrita", "evaluador-capa1", "", "")
	d, err := DictaminarCandidatoRAA(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if d.Estado != estadoSinMaterialRAA || d.Entrena || d.Instala {
		t.Fatalf("dictamen debe negarse sin entrenar/instalar: %+v", d)
	}
	if d.MuestrasB != 0 || d.MuestrasC != 0 || len(d.ExamenHistorico) != 0 {
		t.Fatalf("B/C/examen deben ser cero honestos: %+v", d)
	}
	joined := strings.Join(d.Motivos, " | ")
	for _, want := range []string{"entrenamiento SFT", "correcciones", "examen histórico"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("motivos sin %q: %s", want, joined)
		}
	}
}

// Con material suficiente la puerta declara listo, el examen
// retenido sale de errores históricos B/C y esos retenidos
// no cuentan como entrenamiento.
func TestCandidatoConMaterialListoYExamenRetenido(t *testing.T) {
	var res ResultadoConsolidacion
	for i := 0; i < 120; i++ {
		res.A = append(res.A, MuestraA{
			Peticion:  fmt.Sprintf("pregunta doctrina %d", i),
			Respuesta: "respuesta verificada", AptoSFT: true,
			Procedencia: ProcedenciaRAA{AsientoIDs: []int64{int64(i + 1)}},
		})
	}
	for i := 0; i < 80; i++ {
		res.C = append(res.C, MuestraC{
			Peticion:  fmt.Sprintf("petición corregida %d", i),
			Rechazada: fmt.Sprintf("respuesta mala %d", i),
			Elegida:   "respuesta buena", ClaseNo: ClaseNoRelativo,
			Procedencia: ProcedenciaRAA{AsientoIDs: []int64{int64(1000 + i)}},
		})
	}
	d := dictaminarDesdeConsolidacion(res)
	if d.Estado != estadoListoEntrenarRAA {
		t.Fatalf("con material debe estar listo: %+v motivos=%v", d, d.Motivos)
	}
	if len(d.ExamenHistorico) < MinExamenHistoricoRAA {
		t.Fatalf("examen retenido %d, quiero >= %d", len(d.ExamenHistorico), MinExamenHistoricoRAA)
	}
	if d.Correcciones+len(d.ExamenHistorico) != 80 {
		t.Fatalf("retenidos no deben entrenar: correcciones=%d examen=%d total!=80",
			d.Correcciones, len(d.ExamenHistorico))
	}
	if d.Entrena || d.Instala {
		t.Fatalf("la puerta nunca entrena ni instala: %+v", d)
	}
	for _, item := range d.ExamenHistorico {
		if item.Esperada == "" || len(item.AsientoIDs) == 0 {
			t.Fatalf("item de examen sin esperada/procedencia: %+v", item)
		}
	}
}

// B sin respuesta corregida no suma SFT y el dictamen lo
// nombra; sin esperada tampoco cuenta como examen
// (medias repasada 2026-12-15, invertido).
func TestCandidatoBSinCorregidaNoEntrena(t *testing.T) {
	var res ResultadoConsolidacion
	for i := 0; i < 40; i++ {
		res.B = append(res.B, MuestraB{
			Peticion:      fmt.Sprintf("error %d", i),
			RespuestaMala: fmt.Sprintf("mala %d", i),
			ClaseNo:       ClaseNoRelativo, AptoSFT: false,
			MotivoNoApto: "falta respuesta corregida autorizada en el libro; no se inventa",
			Procedencia:  ProcedenciaRAA{AsientoIDs: []int64{int64(i + 1)}},
		})
	}
	d := dictaminarDesdeConsolidacion(res)
	if d.EntrenamientoSFT != 0 || d.Correcciones != 0 || d.MuestrasBSinCorregida != 40 {
		t.Fatalf("B sin corregida no debe entrenar: %+v", d)
	}
	if d.Estado != estadoSinMaterialRAA {
		t.Fatalf("sin material SFT/correcciones debe negarse: %+v", d)
	}
	if !strings.Contains(strings.Join(d.Motivos, " | "), "sin respuesta corregida") {
		t.Fatalf("motivos deben nombrar el bloqueo B: %v", d.Motivos)
	}
}
