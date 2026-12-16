// La configuración de Igor: nada hardcodeado. Las rutas, los discos,
// las direcciones y los papeles viven aquí y se descubren; el código
// solo los lee. Si mañana la Legion se cambia por otra máquina, Igor
// lo reconoce por la configuración, no por un parche.
package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Presupuesto de la ventana: la arena de 4.096 tokens con dueño y
// techo por región. La reserva de respuesta se aparta primero.
type Presupuesto struct {
	VentanaTotal int            `json:"ventana_total_tokens"`
	Regiones     map[string]int `json:"regiones"`
}

// Techo de una región; si la región no está nombrada, cero.
func (p Presupuesto) Techo(region string) int {
	if p.Regiones == nil {
		return 0
	}
	return p.Regiones[region]
}

// Configuración completa de Igor, leída de config.json.
type Config struct {
	BaseDir string `json:"-"`

	Servidor struct {
		Escucha string `json:"escucha"`
	} `json:"servidor"`

	Datos struct {
		Directorio  string `json:"directorio"`
		BaseDeDatos string `json:"base_de_datos"`
	} `json:"datos"`

	DiscoDeIgor string      `json:"disco_de_igor"`
	Presupuesto Presupuesto `json:"presupuesto_de_contexto"`

	// Las llaves de la API no viven en config.json: llegan por el
	// entorno o por config.local.json, que está fuera del
	// repositorio. Hay una por identidad (R-1): la llave presentada
	// dice quién llama; ninguna cabecera puede declararlo.
	APIKeyEsequiel string `json:"-"`
	APIKeyClaude   string `json:"-"`
}

// configLocal es el archivo de secretos local, nunca versionado.
type configLocal struct {
	APIKeyEsequiel string `json:"api_key_esequiel"`
	APIKeyClaude   string `json:"api_key_claude"`
}

// Cargar lee config.json desde el directorio base de Igor y resuelve
// las rutas relativas contra ese directorio.
func Cargar(baseDir string) (*Config, error) {
	ruta := filepath.Join(baseDir, "config.json")
	crudo, err := os.ReadFile(ruta)
	if err != nil {
		return nil, fmt.Errorf("leer la configuración: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(crudo, &cfg); err != nil {
		return nil, fmt.Errorf("interpretar config.json: %w", err)
	}
	cfg.BaseDir = baseDir
	if cfg.Servidor.Escucha == "" {
		cfg.Servidor.Escucha = "127.0.0.1:8471"
	}
	if cfg.Datos.Directorio == "" {
		cfg.Datos.Directorio = "data"
	}
	if cfg.Datos.BaseDeDatos == "" {
		cfg.Datos.BaseDeDatos = filepath.Join(cfg.Datos.Directorio, "igor.db")
	}
	// Las llaves: primero el entorno, después el archivo local;
	// cada identidad se resuelve por separado.
	cfg.APIKeyEsequiel = strings.TrimSpace(os.Getenv("IGOR_API_KEY_ESEQUIEL"))
	cfg.APIKeyClaude = strings.TrimSpace(os.Getenv("IGOR_API_KEY_CLAUDE"))
	if cfg.APIKeyEsequiel == "" || cfg.APIKeyClaude == "" {
		rutaLocal := filepath.Join(baseDir, "config.local.json")
		// El archivo de llaves no vive legible por todos: si
		// nació flojo (644) se aprieta a 600 antes de leerlo,
		// no se acepta en silencio (bajas familia 1).
		if info, err := os.Stat(rutaLocal); err == nil &&
			info.Mode().Perm()&0o077 != 0 {
			if err := os.Chmod(rutaLocal, 0o600); err != nil {
				return nil, fmt.Errorf("apretar config.local.json a 600: %w", err)
			}
		}
		crudoLocal, err := os.ReadFile(rutaLocal)
		switch {
		case errors.Is(err, os.ErrNotExist):
			// Sin archivo local, las llaves quedan como estén:
			// la API se negará a servir sin ellas, en voz alta.
		case err != nil:
			return nil, fmt.Errorf("leer config.local.json: %w", err)
		default:
			var local configLocal
			if err := json.Unmarshal(crudoLocal, &local); err != nil {
				return nil, fmt.Errorf("interpretar config.local.json: %w", err)
			}
			if cfg.APIKeyEsequiel == "" {
				cfg.APIKeyEsequiel = strings.TrimSpace(local.APIKeyEsequiel)
			}
			if cfg.APIKeyClaude == "" {
				cfg.APIKeyClaude = strings.TrimSpace(local.APIKeyClaude)
			}
		}
	}
	// Llaves iguales colapsan Muse en Esequiel: identidad
	// ambigua no arranca (repasada 2026-12-15).
	if cfg.APIKeyEsequiel != "" && cfg.APIKeyEsequiel == cfg.APIKeyClaude {
		return nil, fmt.Errorf("las llaves de Esequiel y Muse son iguales: cada identidad necesita la suya")
	}
	return &cfg, nil
}

// RutaDatos resuelve una ruta de datos contra el directorio base.
func (c *Config) RutaDatos(rel string) string {
	if filepath.IsAbs(rel) {
		return rel
	}
	return filepath.Join(c.BaseDir, rel)
}

// RutaBaseDeDatos es la ruta absoluta de la base SQLite.
func (c *Config) RutaBaseDeDatos() string { return c.RutaDatos(c.Datos.BaseDeDatos) }

// DirDatos es el directorio de datos absoluto.
func (c *Config) DirDatos() string { return c.RutaDatos(c.Datos.Directorio) }

// DirMemoria es donde viven los .md de la memoria (IDENTITY, HOUSE,
// MEMORY, EXPERIENCES, TASKS, DECISIONS y DAILY).
func (c *Config) DirMemoria() string { return filepath.Join(c.BaseDir, "memory") }

// DirModelos es donde vive la configuración del cerebro y el adaptador.
func (c *Config) DirModelos() string { return filepath.Join(c.BaseDir, "models") }
