// Las rutas de la API.
package api

import "net/http"

// rutas monta el tablero de rutas. /salud es pública (dice si
// Igor vive, nada más); todo lo demás exige la llave.
func (s *Servidor) rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /salud", s.manejarSalud)
	mux.HandleFunc("GET /estado", s.autenticar(s.manejarEstado))
	mux.HandleFunc("GET /animo", s.autenticar(s.manejarAnimo))
	mux.HandleFunc("GET /dataset/raa", s.autenticar(s.manejarConsolidacionRAA))
	mux.HandleFunc("POST /dataset/raa/exportar", s.autenticar(s.manejarExportarRAA))
	mux.HandleFunc("GET /dataset/raa/candidato", s.autenticar(s.manejarCandidatoRAA))
	mux.HandleFunc("POST /peticion", s.autenticar(s.manejarPeticion))
	mux.HandleFunc("GET /trabajos", s.autenticar(s.manejarTrabajos))
	mux.HandleFunc("POST /trabajos", s.autenticar(s.manejarCrearTrabajo))
	mux.HandleFunc("POST /trabajos/{id}/reanudar", s.autenticar(s.manejarReanudarTrabajo))
	mux.HandleFunc("POST /trabajos/{id}/resolver", s.autenticar(s.manejarResolverTrabajo))
	mux.HandleFunc("GET /aprobaciones", s.autenticar(s.manejarAprobaciones))
	mux.HandleFunc("POST /aprobaciones", s.autenticar(s.manejarConceder))
	mux.HandleFunc("GET /dataset", s.autenticar(s.manejarDataset))
	mux.HandleFunc("POST /dataset/marcar", s.autenticar(s.manejarMarcarDataset))
	mux.HandleFunc("POST /dataset/agregar", s.autenticar(s.manejarAgregarDataset))
	mux.HandleFunc("GET /memoria/buscar", s.autenticar(s.manejarBuscar))
	mux.HandleFunc("POST /instantaneas/procesar", s.autenticar(s.manejarProcesarInstantaneas))
	mux.HandleFunc("POST /inventarios/procesar", s.autenticar(s.manejarProcesarInventarios))
	mux.HandleFunc("POST /multimedia/procesar", s.autenticar(s.manejarProcesarMultimedia))
	mux.HandleFunc("POST /censo/procesar", s.autenticar(s.manejarProcesarCenso))
	mux.HandleFunc("POST /consumo/procesar", s.autenticar(s.manejarProcesarConsumo))
	mux.HandleFunc("POST /ingresos/procesar", s.autenticar(s.manejarProcesarIngresos))
	mux.HandleFunc("POST /red/procesar", s.autenticar(s.manejarProcesarCensos))
	mux.HandleFunc("POST /correo/procesar", s.autenticar(s.manejarProcesarCorreo))
	mux.HandleFunc("GET /correo/listar", s.autenticar(s.manejarListarCorreo))
	mux.HandleFunc("GET /correo/leer", s.autenticar(s.manejarLeerCorreo))
	mux.HandleFunc("GET /correo/parte-diario", s.autenticar(s.manejarParteDiarioCorreo))
	mux.HandleFunc("POST /correo/marcar", s.autenticar(s.manejarMarcarCorreo))
	mux.HandleFunc("POST /correo/archivar", s.autenticar(s.manejarArchivarCorreo))
	mux.HandleFunc("POST /actualizaciones/procesar", s.autenticar(s.manejarProcesarActualizaciones))
	mux.HandleFunc("POST /ingresos/ejecutar", s.autenticar(s.manejarEjecutarIngreso))
	mux.HandleFunc("POST /ingresos/cancelar", s.autenticar(s.manejarCancelarIngreso))
	mux.HandleFunc("GET /eventos", s.autenticar(s.manejarEventos))
	mux.HandleFunc("GET /llaves", s.autenticar(s.manejarListarLlaves))
	mux.HandleFunc("POST /llaves", s.autenticar(s.manejarCrearLlave))
	mux.HandleFunc("POST /llaves/revocar", s.autenticar(s.manejarRevocarLlave))
	mux.HandleFunc("GET /auditoria", s.autenticar(s.manejarAuditoria))
	return mux
}
