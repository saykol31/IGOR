// El formato de la instantánea: SMART, espacio, estado de servicios
// y registros nuevos, cerrados y con su fecha real. Es el contrato
// entre las manos (el recolector de la Legion) y la mesa de
// decisiones (Igor en la MSI): Igor lee instantáneas, nunca
// números sueltos.
package contrato

// DatosSMART es la salud de un disco según su propio firmware.
type DatosSMART struct {
	Dispositivo         string `json:"dispositivo"`
	Modelo              string `json:"modelo,omitempty"`
	Salud               string `json:"salud"` // PASSED | FAILED | desconocida
	TemperaturaC        int    `json:"temperatura_c"`
	HorasEncendido      int    `json:"horas_encendido"`
	SectoresReasignados int    `json:"sectores_reasignados"`
	SectoresPendientes  int    `json:"sectores_pendientes"`
	ErrorDisponible     string `json:"error,omitempty"` // por qué no se pudo leer, si no se pudo
}

// Volumen es el espacio de un sistema de archivos montado.
type Volumen struct {
	Ruta        string `json:"ruta"`
	Dispositivo string `json:"dispositivo,omitempty"`
	TotalBytes  uint64 `json:"total_bytes"`
	LibreBytes  uint64 `json:"libre_bytes"`
	UsadoPct    int    `json:"usado_pct"`
}

// Servicio es el estado de una pieza de la casa.
type Servicio struct {
	Nombre  string `json:"nombre"`
	Estado  string `json:"estado"` // activo | caido | desconocido
	Detalle string `json:"detalle,omitempty"`
}

// InstantaneaServicios es el pulso de los servicios de
// la Legion en un instante: la salida cruda de la sonda
// (remote.SondaServicios), tal cual, con su fecha. La
// escribe el recolector en la propia Legion, como root,
// cada minuto; la lee el brazo por SSH — la cuenta del
// brazo no toca el socket de Docker desde el sellado
// del 2026-12-05.
type InstantaneaServicios struct {
	Fecha   string `json:"fecha"`   // RFC 3339, la hora real de la corrida
	Maquina string `json:"maquina"` // quién la tomó
	Salida  string `json:"salida"`  // la salida de la sonda, con sus etiquetas
}

// Instantanea es la foto completa de la casa en un instante.
// La escribe el recolector; la lee Igor. Lleva su fecha real:
// una instantánea atrasada se procesa con la fecha que trae,
// no con la de hoy.
type Instantanea struct {
	Fecha     string       `json:"fecha"`   // RFC 3339, la hora real de la corrida
	Maquina   string       `json:"maquina"` // quién la tomó
	Corrida   string       `json:"corrida"` // corta | larga
	SMART     []DatosSMART `json:"smart"`
	Volumenes []Volumen    `json:"volumenes"`
	Servicios []Servicio   `json:"servicios"`
	// ErroresDelRegistro resume los errores nuevos del diario del
	// sistema desde la corrida anterior (conteo y primeras líneas).
	ErroresDelRegistro []string `json:"errores_del_registro,omitempty"`
	Notas              []string `json:"notas,omitempty"`
}
