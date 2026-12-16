package remote

import "testing"

// Corte por servicio 7 — llama: el cerebro leído por el brazo
// desde fuera. El contenedor, su chequeo interno y su propia
// respuesta en /health, con el modelo que lleva cargado.
var piezasCerebro = []string{
	"llama|running",
	"LLAMA|healthy",
	"CEREBRO|{\"status\":\"ok\"}",
	"MODELO|Qwen3-4B-Instruct-2507-Q4_K_M.gguf",
}

func TestComponerLlama(t *testing.T) {
	s := componerLlama(piezasCerebro)
	if s.Estado != "activo" || s.Detalle != "el cerebro contesta · modelo Qwen3-4B-Instruct-2507-Q4_K_M" {
		t.Fatalf("cerebro listo y nombrado: %+v", s)
	}
	s = componerLlama([]string{"llama|exited", "LLAMA|healthy"})
	if s.Estado != "caido" {
		t.Fatalf("contenedor parado: caído: %+v", s)
	}
	s = componerLlama([]string{"LLAMA|healthy", "CEREBRO|{\"status\":\"ok\"}"})
	if s.Estado != "desconocido" {
		t.Fatalf("sin contenedor: desconocido: %+v", s)
	}
	s = componerLlama([]string{"llama|running", "LLAMA|unhealthy", "CEREBRO|{\"status\":\"ok\"}"})
	if s.Estado != "caido" {
		t.Fatalf("su chequeo dice no sano: caído: %+v", s)
	}
	s = componerLlama([]string{"llama|running", "LLAMA|healthy", "CEREBRO|{\"status\":\"loading model\"}"})
	if s.Estado != "desconocido" {
		t.Fatalf("modelo cargando: desconocido: %+v", s)
	}
	s = componerLlama([]string{"llama|running", "LLAMA|healthy"})
	if s.Estado != "desconocido" {
		t.Fatalf("corre y el cerebro calla: desconocido: %+v", s)
	}
}

func TestInterpretarServiciosCerebroCompuesto(t *testing.T) {
	salida := "UNIDAD|docker|active\nUNIDAD|smbd|active\nposte|running\njellyfin|running\nllama|running\nLLAMA|healthy\nCEREBRO|{\"status\":\"ok\"}\nMODELO|Qwen3-4B-Instruct-2507-Q4_K_M.gguf\n"
	lista := interpretarServicios(salida)
	for _, s := range lista {
		if s.Nombre == "llama" {
			if s.Estado != "activo" || s.Detalle != "el cerebro contesta · modelo Qwen3-4B-Instruct-2507-Q4_K_M" {
				t.Fatalf("llama compuesto en el pulso: %+v", s)
			}
			return
		}
	}
	t.Fatal("llama está en la lista")
}
