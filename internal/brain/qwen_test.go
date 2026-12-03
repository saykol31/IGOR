package brain

import (
	"os"
	"path/filepath"
	"testing"
)

const configPrueba = `{
  "modelo": {"nombre": "Qwen3-4B", "formato": "GGUF Q4_K_M"},
  "cerebros": {
    "principal": {"maquina": "Legion", "extremo": "http://127.0.0.1:8081"},
    "suplente": {"maquina": "MSI", "extremo": "http://127.0.0.1:8080"}
  },
  "adaptador_lora": {"ruta": "models/adapters/", "nota": "el modo de la casa"},
  "contexto_tokens": 4096,
  "kv_cache": "q8_0"
}`

func escribirConfigPrueba(t *testing.T) string {
	t.Helper()
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "models", "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "models", "model-config.json"), []byte(configPrueba), 0o644); err != nil {
		t.Fatal(err)
	}
	return base
}

// M-03: la declaración del adaptador se parsea y se resuelve:
// sin archivo en la carpeta declarada, no hay adaptador; con
// un .gguf, el arranque lo encuentra por su nombre.
func TestAdaptadorSeResuelveDeLaCarpetaDeclarada(t *testing.T) {
	base := escribirConfigPrueba(t)
	cfg, err := CargarConfigModelos(base)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AdaptadorLoRA.Ruta != "models/adapters/" {
		t.Fatalf("la declaración debía parsearse: %q", cfg.AdaptadorLoRA.Ruta)
	}
	if cfg.AdaptadorArchivo != "" {
		t.Fatalf("sin .gguf no hay adaptador: %q", cfg.AdaptadorArchivo)
	}
	if err := os.WriteFile(filepath.Join(base, "models", "adapters", "modo.gguf"), []byte("gguf"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err = CargarConfigModelos(base)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AdaptadorArchivo != "modo.gguf" {
		t.Fatalf("el adaptador debía resolverse: %q", cfg.AdaptadorArchivo)
	}
	if got := NuevoClienteQwen(cfg).Adaptador(); got != "modo.gguf" {
		t.Fatalf("el cliente debía rendir el adaptador: %q", got)
	}
}
