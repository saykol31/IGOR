// El censo de red: el resultado de mirar la red local sin
// tocarla. Es el contrato entre la mano que mira (el
// recolector de la Legion, en modo red) y la mesa de
// decisiones (Igor en la MSI): Igor lee censos, nunca
// números sueltos, y nada se configura ni se expulsa con
// un censo — el censo es solo mirar, contar y nombrar lo
// que responda.
package contrato

// DispositivoRed es un vecino que respondió en la red
// local: su dirección, su MAC — la identidad estable del
// aparato, que no cambia aunque el DHCP le dé otra IP —
// y el nombre que el DNS de la casa le conozca, si le
// conoce alguno.
type DispositivoRed struct {
	IP     string `json:"ip"`
	MAC    string `json:"mac"`
	Nombre string `json:"nombre,omitempty"`
	Estado string `json:"estado"` // el de la tabla de vecinos: REACHABLE, STALE…
}

// CensoRed es la foto de la red local en un instante: qué
// aparatos respondieron al barrido, vistos desde la
// máquina que lo tomó. Un aparato dormido o que no
// responde al ping no sale: el censo cuenta los que
// responden, y lo dice en sus notas.
type CensoRed struct {
	Version int    `json:"version,omitempty"` // ver VersionContrato
	Fecha   string `json:"fecha"`             // RFC 3339, la hora real de la corrida
	Maquina string `json:"maquina"`           // quién la tomó

	Interfaz string `json:"interfaz"` // la interfaz de la LAN (enp8s0…)
	Red      string `json:"red"`      // el bloque barrido, p. ej. 192.168.1.0/24
	Propia   string `json:"propia"`   // la IP de la propia máquina en esa red

	Total        int              `json:"total"`
	Dispositivos []DispositivoRed `json:"dispositivos"`

	Notas []string `json:"notas,omitempty"`
}
