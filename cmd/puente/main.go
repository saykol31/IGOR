// El puente de Igor: su presencia en la red de la casa.
//
// Programa que lanza y supervisa a status-backend (el ejecutable de
// status-go que expone su API por HTTP) y habla con él: crea la cuenta
// de Igor en la red, hace login, arranca el mensajero e imprime su
// identidad pública. Es una mano más: no piensa, conecta.
//
// Igor no importa status-go: el backend es un proceso hijo fijado por
// commit (ver scripts/status_backend.sh), con la misma versión de
// protocolo que lleva la app de la casa.
//
// Uso:
//
//	puente [-datos /Igor/puente/datos] [-backend /Igor/puente/status-backend]
//	       [-direccion 127.0.0.1:8642] [-clave /Igor/puente/clave.txt]
//	       [-nombre Igor]
//
// La clave sale de un archivo local (600) que nunca pasa por el chat;
// status-go la recibe como hash SHA-256, que es su convención.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

func main() {
	datos := flag.String("datos", getenv("PUENTE_DATOS", "/Igor/puente/datos"), "directorio de datos de la cuenta de Igor")
	backend := flag.String("backend", getenv("PUENTE_BACKEND", "/Igor/puente/status-backend"), "ruta del ejecutable status-backend")
	direccion := flag.String("direccion", getenv("PUENTE_DIRECCION", "127.0.0.1:8642"), "dirección local donde escucha status-backend")
	clave := flag.String("clave", getenv("PUENTE_CLAVE", "/Igor/puente/clave.txt"), "archivo con la clave de la cuenta de Igor")
	nombre := flag.String("nombre", "Igor Penabarro", "nombre visible de la cuenta al crearla (status-go exige de 5 a 24 caracteres)")
	par := flag.String("par", "", "clave publica del otro puente, para hablar con el")
	peticion := flag.String("peticion", "", "texto de la peticion de contacto para el par")
	mensaje := flag.String("mensaje", "", "mensaje a enviar al par tras abrir el chat")
	aceptar := flag.Bool("aceptar", false, "aceptar las peticiones de contacto (del par si se señala; si no, de quien escriba)")
	flota := flag.String("flota", "", "ruta de un JSON con la flota propia: sustituye a las flotas de Status en el hijo")
	flotaNombre := flag.String("flota-nombre", "casa.penabarro", "nombre de la flota dentro del JSON de -flota")
	plantilla := flag.String("plantilla", "", "ruta de una configuración sana: en el rescate sustituye a la guardada")
	volcarConfig := flag.String("volcar-config", "", "tras entrar, vuelca la configuración de la cuenta en esta ruta y sale")
	igorURL := flag.String("igor", "", "base de la API de Igor (p. ej. http://127.0.0.1:8471): activa la costura")
	igorClave := flag.String("igor-clave", "", "archivo con la llave de la API de Igor (para la costura)")
	outboxMarca := flag.String("outbox-marca", getenv("PUENTE_OUTBOX_MARCA", "/Igor/puente/outbox.marca"), "archivo de la marca de agua de la outbox de Igor (la costura la guarda y la retoma al reconectar)")
	flag.Parse()

	if err := correr(*datos, *backend, *direccion, *clave, *nombre, *par, *peticion, *mensaje, *aceptar, *flota, *flotaNombre, *plantilla, *volcarConfig, *igorURL, *igorClave, *outboxMarca); err != nil {
		fmt.Fprintln(os.Stderr, "puente:", err)
		os.Exit(1)
	}
}

func getenv(clave, defecto string) string {
	if v := os.Getenv(clave); v != "" {
		return v
	}
	return defecto
}

// entornoHijo compone el entorno del hijo: el del puente, la ruta de
// las bibliotecas del backend y, si hay flota propia, su archivo y su
// nombre — status-backend los honra al inicializar la aplicación
// (STATUS_FLEET_CONFIG_FILE y STATUS_FLEET, en mobile/status.go de
// status-go: el archivo SUSTITUYE al registro de flotas).
func entornoHijo(carpetaBackend, flota, flotaNombre string) []string {
	env := append(os.Environ(), "LD_LIBRARY_PATH="+carpetaBackend+":"+os.Getenv("LD_LIBRARY_PATH"))
	if flota != "" {
		env = append(env,
			"STATUS_FLEET_CONFIG_FILE="+flota,
			"STATUS_FLEET="+flotaNombre,
		)
	}
	return env
}

// hashClave aplica la convención de status-go: la clave viaja como
// SHA-256 en hex con prefijo 0x, nunca en claro.
func hashClave(clave string) string {
	suma := sha256.Sum256([]byte(clave))
	return "0x" + hex.EncodeToString(suma[:])
}

func leerClave(ruta string) (string, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return "", fmt.Errorf("leyendo la clave: %w", err)
	}
	clave := strings.TrimSpace(string(b))
	if clave == "" {
		return "", fmt.Errorf("el archivo de clave %s está vacío", ruta)
	}
	return clave, nil
}

func correr(datos, backend, direccion, rutaClave, nombre, par, peticion, mensaje string, aceptar bool, flota, flotaNombre, plantilla, volcarConfig, igorURL, igorClave, outboxMarca string) error {
	clave, err := leerClave(rutaClave)
	if err != nil {
		return err
	}
	hash := hashClave(clave)

	if err := os.MkdirAll(datos, 0o700); err != nil {
		return fmt.Errorf("creando el directorio de datos: %w", err)
	}

	// El hijo: status-backend con dirección fijada por el puente.
	hijo := exec.Command(backend, "-address", direccion)
	// status-backend enlaza bibliotecas que viajan en su misma carpeta
	// (libsds.so): el hijo las busca ahi via LD_LIBRARY_PATH.
	carpetaBackend, _ := filepath.Abs(filepath.Dir(backend))
	hijo.Env = entornoHijo(carpetaBackend, flota, flotaNombre)
	hijo.Stdout = os.Stdout
	hijo.Stderr = os.Stderr
	if err := hijo.Start(); err != nil {
		return fmt.Errorf("lanzando status-backend: %w", err)
	}
	fmt.Println("puente: status-backend lanzado (pid", hijo.Process.Pid, ") en", direccion)

	// Si el hijo muere, el puente se entera y sale con él.
	muerte := make(chan error, 1)
	go func() { muerte <- hijo.Wait() }()

	cli := nuevoCliente("http://" + direccion)

	if err := cli.esperarSalud(60 * time.Second); err != nil {
		_ = hijo.Process.Kill()
		return err
	}
	fmt.Println("puente: status-backend responde")

	// Las señales se conectan ANTES de cualquier llamada: el resultado
	// del login llega por ahí, no por la respuesta HTTP.
	senales, err := conectarSenales("ws://" + direccion + "/signals")
	if err != nil {
		_ = hijo.Process.Kill()
		return err
	}
	defer senales.Close()

	cuentas, err := cli.inicializar(datos)
	if err != nil {
		_ = hijo.Process.Kill()
		return err
	}

	var keyUID string
	if len(cuentas) == 0 {
		fmt.Println("puente: sin cuentas en", datos, "— creando la de", nombre)
		if err := cli.crearCuenta(datos, nombre, hash); err != nil {
			_ = hijo.Process.Kill()
			return err
		}
	} else {
		keyUID = cuentas[0].KeyUID
		fmt.Println("puente: cuenta existente", keyUID, "— entrando")
		if err := cli.entrar(keyUID, hash); err != nil {
			_ = hijo.Process.Kill()
			return err
		}
	}

	login, err := esperarLogin(senales, 120*time.Second)
	if err != nil {
		_ = hijo.Process.Kill()
		return err
	}
	if login.Error != "" && login.Error != "node is already running" && flota != "" && len(cuentas) > 0 {
		// Rescate: el login murió (la configuración guardada quedó a
		// cero por un cambio de flota sin config la deja inválida),
		// pero la base de la cuenta quedó abierta al intentarlo —
		// se repara la configuración con la flota y se entra otra vez.
		fmt.Println("puente: el login falló — reparando la configuración con la flota")
		var errReparar error
		if plantilla != "" {
			errReparar = cli.repararConPlantilla(plantilla, datos, flotaNombre)
		} else {
			errReparar = cli.aplicarFlota(flotaNombre)
		}
		if errReparar != nil {
			_ = hijo.Process.Kill()
			return fmt.Errorf("reparando la flota %s: %w", flotaNombre, errReparar)
		}
		// La reparación quedó guardada, pero este backend ya probó un
		// arranque fallido y un segundo login en el mismo proceso cae
		// en un pánico de status-go (visto en campo en initProtocol).
		// Se sale limpio: la próxima corrida entra con la config sana.
		_ = hijo.Process.Kill()
		fmt.Println("puente: configuración reparada — corre el puente otra vez para entrar limpio")
		return nil
	}

	// Con la sesión abierta y la configuración sana, la flota se
	// aplica entera y queda guardada: las corridas siguientes ya
	// nacen en la flota de la casa.
	if flota != "" {
		if err := cli.aplicarFlota(flotaNombre); err != nil {
			_ = hijo.Process.Kill()
			return fmt.Errorf("aplicando la flota %s: %w", flotaNombre, err)
		}
		fmt.Println("puente: flota de la cuenta:", flotaNombre)
	}

	if err := cli.llamarRPC("wakuext_startMessenger", []any{}); err != nil {
		_ = hijo.Process.Kill()
		return fmt.Errorf("arrancando el mensajero: %w", err)
	}

	fmt.Println("puente: Igor está en la red")
	fmt.Println("puente: keyUID      ", keyUID)
	if login.Settings.PublicKey != "" {
		fmt.Println("puente: clave pública", login.Settings.PublicKey)
	}
	abs, _ := filepath.Abs(datos)
	fmt.Println("puente: datos en    ", abs)

	if volcarConfig != "" {
		cfg, err := cli.configNodo()
		if err != nil {
			_ = hijo.Process.Kill()
			return err
		}
		b, err := json.MarshalIndent(cfg, "", "  ")
		if err != nil {
			_ = hijo.Process.Kill()
			return err
		}
		if err := os.WriteFile(volcarConfig, b, 0o600); err != nil {
			_ = hijo.Process.Kill()
			return err
		}
		fmt.Println("puente: configuración volcada en", volcarConfig)
		_ = hijo.Process.Kill()
		return nil
	}

	// La conversación: escuchar siempre; hablar si hay par y algo que decir.
	// La costura con Igor (4b-1): con -igor puesto, lo que el par
	// autorizado escriba se le pasa a Igor como petición, y su
	// acuse y su respuesta vuelven al chat por su WebSocket.
	var costura *costuraIgor
	if igorURL != "" {
		if par == "" {
			_ = hijo.Process.Kill()
			return fmt.Errorf("la costura exige -par: solo el par autorizado habla con Igor")
		}
		claveIgor, err := leerClave(igorClave)
		if err != nil {
			_ = hijo.Process.Kill()
			return err
		}
		if err := cli.llamarRPC("wakuext_createOneToOneChat", []any{map[string]any{"id": par}}); err != nil {
			_ = hijo.Process.Kill()
			return fmt.Errorf("abriendo el chat con el par: %w", err)
		}
		costura, err = conectarIgor(igorURL, claveIgor, outboxMarca, func(texto string) {
			if err := cli.llamarRPC("wakuext_sendChatMessage", []any{map[string]any{"chatId": par, "text": texto, "contentType": 1}}); err != nil {
				fmt.Println("puente: no pude contestar en el chat:", err)
			}
		})
		if err != nil {
			// Sin Igor en pie, el puente sigue escuchando, sin costura.
			fmt.Println("puente: no pude coser con Igor:", err)
			costura = nil
		} else {
			fmt.Println("puente: costura con Igor en", igorURL)
		}
	}

	go consumirSenales(senales, cli, par, aceptar, costura)
	if par != "" && (peticion != "" || mensaje != "") {
		if err := presentarseYEnviar(cli, par, peticion, mensaje); err != nil {
			_ = hijo.Process.Kill()
			return err
		}
	}

	// Las peticiones que ya esperaban en el centro de actividad se
	// aceptan al arrancar: por las señales no vuelven a pasar.
	if aceptar {
		barrerPeticiones(cli, par)
	}

	// Supervisión: vivir mientras viva el hijo; si llega una señal de
	// apagado, bajar al hijo con la casa en orden.
	avisos := make(chan os.Signal, 2)
	signal.Notify(avisos, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-muerte:
		if err != nil {
			return fmt.Errorf("status-backend terminó: %w", err)
		}
		return nil
	case <-avisos:
		fmt.Println("puente: apagando")
		_ = hijo.Process.Signal(syscall.SIGTERM)
		select {
		case <-muerte:
		case <-time.After(10 * time.Second):
			_ = hijo.Process.Kill()
			<-muerte
		}
		return nil
	}
}

// --- Las piezas del intercambio con status-backend ---

type cuenta struct {
	KeyUID string `json:"key-uid"`
	Name   string `json:"name"`
}

type eventoLogin struct {
	Error   string `json:"error"`
	Account struct {
		KeyUID string `json:"key-uid"`
	} `json:"account"`
	Settings struct {
		PublicKey string `json:"public-key"`
	} `json:"settings"`
}

// esperarLogin consume señales hasta que llega node.login o vence el plazo.
func esperarLogin(senales *conexionSenales, plazo time.Duration) (eventoLogin, error) {
	var login eventoLogin
	tope := time.After(plazo)
	for {
		select {
		case crudo, ok := <-senales.mensajes:
			if !ok {
				return login, fmt.Errorf("el canal de señales se cerró esperando el login")
			}
			var s struct {
				Type  string          `json:"type"`
				Event json.RawMessage `json:"event"`
			}
			if err := json.Unmarshal(crudo, &s); err != nil {
				continue
			}
			if s.Type != "node.login" {
				continue
			}
			if err := json.Unmarshal(s.Event, &login); err != nil {
				return login, fmt.Errorf("leyendo el evento de login: %w", err)
			}
			return login, nil
		case <-tope:
			return login, fmt.Errorf("sin señal node.login en %s", plazo)
		}
	}
}
