package brain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Despliegue 2026-12-15: la carpeta de adaptadores guarda el
// de producción y las reversas. Declarar el archivo exacto
// en model-config.json resuelve ese, sin mover las reversas
// ni adivinar por orden de carpeta.
func configAdaptadorDeclarado(t *testing.T, archivo string) string {
	t.Helper()
	base := t.TempDir()
	if err := os.MkdirAll(filepath.Join(base, "models", "adapters"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"igor-lora1.gguf", "igor-lora-combinado.gguf", "igor-lora3.gguf"} {
		if err := os.WriteFile(filepath.Join(base, "models", "adapters", n), []byte("gguf"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cfg := `{"modelo":{"nombre":"Qwen3-4B"},"cerebros":{"principal":{"maquina":"MSI","extremo":"http://127.0.0.1:8080"}},"adaptador_lora":{"ruta":"models/adapters/","archivo":"` + archivo + `"},"contexto_tokens":4096}`
	if err := os.WriteFile(filepath.Join(base, "models", "model-config.json"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	return base
}

func TestAdaptadorDeclaradoExactoConReversas(t *testing.T) {
	base := configAdaptadorDeclarado(t, "igor-lora3.gguf")
	cfg, err := CargarConfigModelos(base)
	if err != nil {
		t.Fatalf("declarado exacto con reversas debía cargar: %v", err)
	}
	if cfg.AdaptadorArchivo != "igor-lora3.gguf" {
		t.Fatalf("debía resolver el declarado: %q", cfg.AdaptadorArchivo)
	}
}

func TestAdaptadorDeclaradoInexistenteEsError(t *testing.T) {
	base := configAdaptadorDeclarado(t, "igor-lora9.gguf")
	if _, err := CargarConfigModelos(base); err == nil || !strings.Contains(err.Error(), "igor-lora9.gguf") {
		t.Fatalf("declarado inexistente debía ser error nombrado: %v", err)
	}
}

func TestAdaptadorDeclaradoConRutaEsError(t *testing.T) {
	for _, malo := range []string{"../igor-lora3.gguf", "sub/igor-lora3.gguf", "/etc/x.gguf", "igor-lora3.bin", ".."} {
		base := configAdaptadorDeclarado(t, malo)
		if _, err := CargarConfigModelos(base); err == nil {
			t.Fatalf("archivo declarado %q debía rechazarse", malo)
		}
	}
}

func TestAdaptadorDeclaradoEnlaceFueraEsError(t *testing.T) {
	base := configAdaptadorDeclarado(t, "enlace.gguf")
	fuera := filepath.Join(t.TempDir(), "fuera.gguf")
	if err := os.WriteFile(fuera, []byte("gguf"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(fuera, filepath.Join(base, "models", "adapters", "enlace.gguf")); err != nil {
		t.Fatal(err)
	}
	if _, err := CargarConfigModelos(base); err == nil {
		t.Fatal("enlace a fuera de la carpeta debía rechazarse")
	}
}
