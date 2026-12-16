// El ingreso de fotos: el resultado de pasar las únicas a
// Immich por la puerta (la API oficial, como hace la app).
// Es el contrato entre la mano que ingresa (el recolector de
// la Legion, en modo ingresar) y la mesa de decisiones (Igor
// en la MSI). El ingreso COPIA: las pegadas se quedan en el
// disco y el inventario siguiente las ve como duplicadas —
// su salida es otra orden, separada, de Esequiel.
package contrato

// FalloIngreso es una foto que no entró, con su motivo.
type FalloIngreso struct {
	Ruta   string `json:"ruta"`
	Motivo string `json:"motivo"`
}

// IngresoFotos es la cuenta cerrada de una corrida de
// ingreso: qué se intentó, qué entró, qué ya estaba y qué
// falló, contra el inventario del que salió la lista.
type IngresoFotos struct {
	Version int    `json:"version,omitempty"` // ver VersionContrato
	Fecha   string `json:"fecha"`             // RFC 3339, la hora real de la corrida
	Maquina string `json:"maquina"`           // quién la corrió

	// Inventario es el nombre del inventario cuya lista de
	// únicas se ingresó: la mano trabaja desde el informe,
	// nunca desde una adivinanza.
	Inventario string `json:"inventario"`

	Intentadas int            `json:"intentadas"` // únicas tomadas de la lista
	Subidas    int            `json:"subidas"`    // creadas en Immich (status created)
	YaEstaban  int            `json:"ya_estaban"` // el chequeo o la subida dijeron duplicate
	Fallidas   int            `json:"fallidas"`
	Fallos     []FalloIngreso `json:"fallos,omitempty"`

	// Detalle es el nombre del archivo con las listas por
	// archivo (subidas y fallidas) en la Legion.
	Detalle string   `json:"detalle,omitempty"`
	Notas   []string `json:"notas,omitempty"`
}
