package brain

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"testing"
)

func TestMediasUmbralNoFinitoCaeADefecto(t *testing.T) {
	for _, u := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)), 1.5} {
		if got := NuevoPrimitivo(u).Umbral(); got != 0.5 {
			t.Errorf("Primitivo umbral %v -> %v", u, got)
		}
		if got := NuevoClasificadorMLP(u).Umbral(); got != 0.5 {
			t.Errorf("MLP umbral %v -> %v", u, got)
		}
		if got := NuevoClasificadorAtencion(u).Umbral(); got != 0.5 {
			t.Errorf("atención umbral %v -> %v", u, got)
		}
		if got := NuevoClasificadorTransformer(u).Umbral(); got != 0.5 {
			t.Errorf("transformer umbral %v -> %v", u, got)
		}
	}
}

func TestMediasConfianzaNaNEsAnomalia(t *testing.T) {
	ev := Evento{Tipo: "sistema", Origen: "recolector-servicios", Texto: "El NAS funciona normalmente"}
	vocab := NuevoVocabulario([]string{Serializar(ev)})
	v := clasificarCascara(true, vocab, ev, 0.5, []string{"normal"}, func() ([]float64, bool) {
		return []float64{math.NaN()}, true
	})
	if v.Clase != ClaseAnomalia {
		t.Fatalf("confianza NaN dio %q, esperaba anomalía", v.Clase)
	}
	if math.IsNaN(float64(v.Confianza)) || math.IsInf(float64(v.Confianza), 0) {
		t.Fatalf("confianza no finita en veredicto: %v", v.Confianza)
	}
}

func TestMediasPerdidaNaNNoSePropaga(t *testing.T) {
	ejemplos := []Ejemplo{{Clase: "normal"}}
	total, usados := perdidaSuma(ejemplos, map[string]int{"normal": 0}, func(Ejemplo) ([]float64, bool) {
		return []float64{math.NaN()}, true
	})
	if usados != 1 || math.IsNaN(total) || math.IsInf(total, 0) {
		t.Fatalf("perdidaSuma NaN = %v usados %d", total, usados)
	}
}

func TestMediasEpocasCeroNoEntrena(t *testing.T) {
	ejemplos := corpusSemilla()[:4]
	mlp := NuevoClasificadorMLP(0.5)
	mlp.epocas = 0
	mlp.Aprender(ejemplos)
	if mlp.entrenado {
		t.Error("MLP Epocas=0 marcado entrenado")
	}
	aten := NuevoClasificadorAtencion(0.5)
	aten.epocas = -3
	aten.Aprender(ejemplos)
	if aten.entrenado {
		t.Error("atención Epocas<0 marcada entrenada")
	}
	trans := NuevoClasificadorTransformer(0.5)
	trans.epocas = 0
	trans.Aprender(ejemplos)
	if trans.entrenado {
		t.Error("transformer Epocas=0 marcado entrenado")
	}
}

func primDePrueba(t *testing.T, umbral float32, peso float32) string {
	t.Helper()
	cfg := ConfigTransformer{Capas: 1, Oculto: 2, Cabezas: 1, CabezasKV: 1, Intermedio: 2, SecuenciaMax: 2}
	var buf bytes.Buffer
	var b2 [2]byte
	var b4 [4]byte
	var b8 [8]byte
	buf.WriteString(magiaPRIM)
	binary.LittleEndian.PutUint16(b2[:], versionPRIM)
	buf.Write(b2[:])
	binary.LittleEndian.PutUint32(b4[:], math.Float32bits(umbral))
	buf.Write(b4[:])
	for _, v := range []int{cfg.Capas, cfg.Oculto, cfg.Cabezas, cfg.CabezasKV, cfg.Intermedio, cfg.SecuenciaMax} {
		binary.LittleEndian.PutUint32(b4[:], uint32(int32(v)))
		buf.Write(b4[:])
	}
	toks := []string{TokenPad, TokenUnk, TokenIni, TokenFin}
	binary.LittleEndian.PutUint32(b4[:], uint32(len(toks)))
	buf.Write(b4[:])
	for _, tok := range toks {
		binary.LittleEndian.PutUint16(b2[:], uint16(len(tok)))
		buf.Write(b2[:])
		buf.WriteString(tok)
	}
	binary.LittleEndian.PutUint32(b4[:], 1)
	buf.Write(b4[:])
	binary.LittleEndian.PutUint16(b2[:], 6)
	buf.Write(b2[:])
	buf.WriteString("normal")
	var total uint64
	for _, n := range tamanosTensoresPRIM(cfg, len(toks), 1) {
		total += uint64(n)
	}
	binary.LittleEndian.PutUint64(b8[:], total)
	buf.Write(b8[:])
	for i := uint64(0); i < total; i++ {
		v := float32(0.1)
		if i == 0 {
			v = peso
		}
		binary.LittleEndian.PutUint32(b4[:], math.Float32bits(v))
		buf.Write(b4[:])
	}
	suma := sha256.Sum256(buf.Bytes())
	buf.Write(suma[:])
	ruta := filepath.Join(t.TempDir(), "prueba.prim")
	if err := os.WriteFile(ruta, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return ruta
}

func TestMediasPRIMRechazaNoFinitos(t *testing.T) {
	if _, err := CargarPRIM(primDePrueba(t, float32(math.NaN()), 0.1)); err == nil {
		t.Error("PRIM con umbral NaN cargó")
	}
	if _, err := CargarPRIM(primDePrueba(t, 0.5, float32(math.NaN()))); err == nil {
		t.Error("PRIM con peso NaN cargó")
	}
	if _, err := CargarPRIM(primDePrueba(t, 0.5, float32(math.Inf(1)))); err == nil {
		t.Error("PRIM con peso Inf cargó")
	}
	if _, err := CargarPRIM(primDePrueba(t, 0.5, 0.1)); err != nil {
		t.Errorf("PRIM sano rechazado: %v", err)
	}
}

func TestMediasMiniNoFinitoNoOk(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "intencion.json")
	contenido := `{"clases":["a","b"],"log_prior":{"a":1e308,"b":1e308},"log_prob":{},"default":{"a":0,"b":0}}`
	if err := os.WriteFile(ruta, []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("IGOR_INTENCION_MODELO", ruta)
	olvidarMini()
	defer olvidarMini()
	clase, conf, ok := ClasificarIntencionMini("hola")
	if ok && (math.IsNaN(float64(conf)) || math.IsInf(float64(conf), 0)) {
		t.Fatalf("mini ok con confianza %v clase %q", conf, clase)
	}
	if ok {
		t.Fatalf("mini con priors que desbordan dio ok clase %q conf %v", clase, conf)
	}
}
