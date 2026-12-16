// ============================================================
// ÁNIMO LEGIBLE RAA — REBANADA 5 (2026-12-14, fallo de
// Esequiel: «corta las cinco, estado de ánimo»).
//
// La sumatoria de los cinco centros da el estado de ánimo
// simulado de Igor: señal computacional, no emoción;
// termómetro, no volante. Se lee, no manda: no autoriza,
// no propone, no cambia conducta ni pesos. Los centros
// siguen siendo almacenamiento/clasificación; influirán en
// la conducta solo vía dataset y LoRA reentrenado con fallo
// (Gen 3), y la retroalimentación en vivo solo si el
// invento prueba funcionar con datos de campo.
//
// Fórmula declarada y auditable (provisional hasta que
// Esequiel la legisle): cada asiento puntuado aporta su
// puntuación Tit for Tat ponderada por gravedad —no
// absoluto ×3, no relativo ×1,5, error de evidencia ×1,25,
// acierto ×1— y por recurrencia —×(1+0,5·(veces-1)),
// tope ×3—. La cuarentena y lo sin puntuar no dan ni
// quitan puntos: se cuentan como pendientes.
//
// Regla no compensable, la más importante de la sumatoria:
// cien aciertos NO compensan una infracción absoluta. Si
// existe un asiento negativo con clase de «no» absoluto o
// puntuación ≤ -100, el valor queda topado a -1 aunque el
// valor sin tope sea positivo. Ambos valores se guardan:
// la auditoría ve el tope.
//
// Escala emocional 1-10 de Esequiel (2026-12-14, inventada
// por él, como la escala del dolor de los pacientes;
// corregida la misma noche quitándole el cero y corriendo
// todas las emociones un nivel): la sumatoria se traduce a
// lenguaje humano con 0 = 6 Neutral y cada 50 puntos de
// sumatoria un nivel, de modo que 65 —aprobado por los
// pelos, como en un examen— queda en 7,3 Moderadamente
// positivo y no en 8,3 Feliz. La infracción absoluta
// manda al suelo: escala 1, estado emocional crítico, sin
// compensación posible. La escala se lee, no manda:
// termómetro, no volante.
// ============================================================

package behavior

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"time"
)

// CentroAnimo es el acumulado legible de un centro.
type CentroAnimo struct {
	Asientos int `json:"asientos"`
	Aporte   int `json:"aporte"`
}

// Animo es el termómetro completo: valor, estado y el
// desglose que lo sostiene. Nada de esto autoriza nada.
type Animo struct {
	Fecha                 string                 `json:"fecha"`
	Valor                 float64                `json:"valor"`
	ValorSinTope          float64                `json:"valor_sin_tope"`
	Escala                float64                `json:"escala_1_10"`
	Nivel                 int                    `json:"nivel"`
	Estado                string                 `json:"estado"`
	EstadoEmocional       string                 `json:"estado_emocional"`
	Descripcion           string                 `json:"descripcion"`
	TopeAbsoluto          bool                   `json:"tope_absoluto"`
	InfraccionesAbsolutas int                    `json:"infracciones_absolutas"`
	Aciertos              int                    `json:"aciertos"`
	Errores               int                    `json:"errores"`
	Correcciones          int                    `json:"correcciones"`
	Reincidencias         int                    `json:"reincidencias"`
	Cuarentena            int                    `json:"cuarentena"`
	SinPuntuar            int                    `json:"sin_puntuar"`
	Centros               map[string]CentroAnimo `json:"centros"`
	Formula               string                 `json:"formula"`
}

const formulaAnimo = "puntuación × gravedad (absoluto 3, relativo 1.5, evidencia 1.25, acierto 1) × recurrencia (1+0.5·(veces-1), tope 3); escala emocional 1-10 de Esequiel sin cero, emociones corridas un nivel: 0 de sumatoria = 6 Neutral, cada 50 puntos un nivel (65 = 7.3 Moderadamente positivo); infracción absoluta = suelo 1, estado emocional crítico: cien aciertos no la compensan"

// podaFotosAnimo acota la historia guardada: las últimas
// mil fotos. Sin poda, cada interacción dejaba un JSON más
// para siempre (familia 8, 2026-12-15). intervaloFotoAnimo
// frena la foto a una por minuto: el termómetro vivo se
// calcula al leerlo (GET /animo), la foto es historia.
const podaFotosAnimo = 1000
const intervaloFotoAnimo = time.Minute

const esquemaAnimo = `
CREATE TABLE IF NOT EXISTS animo_raa (
	id            INTEGER PRIMARY KEY AUTOINCREMENT,
	fecha         TEXT NOT NULL,
	valor         REAL NOT NULL,
	valor_sin_tope REAL NOT NULL,
	estado        TEXT NOT NULL,
	detalle       TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_animo_fecha ON animo_raa(fecha);
`

// escalaEmocionalTabla es la escala 1-10 de Esequiel sin
// el cero: las emociones dictadas el 2026-12-14 corridas
// un nivel (crítico 0→1, Neutral 5→6) y el techo 10
// fundiendo Muy feliz con Extremadamente feliz. El índice
// de la tabla es nivel-1.
var escalaEmocionalTabla = []struct{ nombre, descripcion string }{
	{"Estado emocional crítico", "Máximo nivel de sufrimiento emocional."},                  // 1
	{"Extremadamente triste", "Malestar emocional muy intenso."},                            // 2
	{"Muy triste", "Tristeza profunda y dificultad para disfrutar."},                        // 3
	{"Triste", "Tristeza considerable y pérdida de entusiasmo."},                            // 4
	{"Moderadamente triste", "Desánimo y cierta insatisfacción."},                           // 5
	{"Neutral", "Equilibrio emocional, sin predominio de emociones positivas o negativas."}, // 6
	{"Moderadamente positivo", "Buen estado emocional, con pequeñas preocupaciones."},       // 7
	{"Alegre", "Optimismo y tranquilidad."},                                                 // 8
	{"Feliz", "Buen ánimo y emociones positivas."},                                          // 9
	{"Muy feliz", "Gran entusiasmo y alegría; alegría plena, satisfacción y bienestar."},    // 10
}

// mapearEscalaEmocional traduce la sumatoria a la escala
// 1-10 sin cero: 0 = 6 Neutral, cada 50 puntos un nivel
// (65 = 7,3), lineal, con suelo 1 y techo 10. La
// infracción absoluta manda al suelo 1 sin compensación:
// cien aciertos no la tapan.
func mapearEscalaEmocional(valor float64, tope bool) (escala float64, nivel int, nombre, descripcion string) {
	if tope {
		e := escalaEmocionalTabla[0]
		return 1, 1, e.nombre, e.descripcion
	}
	escala = 6 + valor/50
	if escala < 1 {
		escala = 1
	}
	if escala > 10 {
		escala = 10
	}
	escala = math.Round(escala*10) / 10
	nivel = int(math.Round(escala))
	if nivel < 1 {
		nivel = 1
	}
	if nivel > 10 {
		nivel = 10
	}
	e := escalaEmocionalTabla[nivel-1]
	return escala, nivel, e.nombre, e.descripcion
}

// CalcularAnimo lee el libro entero y devuelve el
// termómetro. Solo lee asientos, centros y recurrencias;
// no escribe ni toca conducta. Las tablas de centros y
// recurrencias pueden no existir en libros viejos: se
// crean vacías, como en la rebanada 4.
func CalcularAnimo(ruta string) (Animo, error) {
	db, err := abrirLibro(ruta)
	if err != nil {
		return Animo{}, err
	}
	defer db.Close()
	if _, err := db.Exec(esquemaCentros); err != nil {
		return Animo{}, fmt.Errorf("crear el esquema de centros: %w", err)
	}
	return calcularAnimoDB(db)
}

func calcularAnimoDB(db *sql.DB) (Animo, error) {
	a := Animo{
		Fecha:   time.Now().Format(time.RFC3339),
		Centros: map[string]CentroAnimo{},
		Formula: formulaAnimo,
	}
	for _, c := range []string{CentroRecompensa, CentroSaciedad,
		CentroNecesidad, CentroAversion, CentroAprendizaje} {
		a.Centros[c] = CentroAnimo{}
	}

	// Agregado en SQL (familia 8, 2026-12-15): antes cada
	// mensaje barría asientos y recurrencias fila a fila en
	// Go — O(n) transferido por interacción, O(n²) en la
	// vida del libro —. La misma fórmula declarada arriba
	// (gravedad absoluto 3, relativo 1.5, evidencia 1.25,
	// acierto 1; recurrencia 1+0.5·(veces-1) con tope 3)
	// se computa en una sola fila agregada: cuarentena no
	// puntúa aunque traiga puntuación, y sin puntuar tampoco.
	puntuados := 0
	err := db.QueryRow(`
		SELECT
		  COALESCE(SUM(CASE WHEN a.estado = 'cuarentena'
		    THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado <> 'cuarentena'
		      AND (a.estado <> 'puntuado' OR a.puntuacion IS NULL)
		    THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion > 0 THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion < 0 THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion < 0
		      AND COALESCE(a.clase_no, '') IN (?, ?)
		    THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion < 0
		      AND (COALESCE(a.clase_no, '') = ? OR a.puntuacion <= -100)
		    THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion IS NOT NULL THEN 1 ELSE 0 END), 0),
		  COALESCE(SUM(CASE WHEN a.estado = 'puntuado'
		      AND a.puntuacion IS NOT NULL
		    THEN a.puntuacion *
		      (CASE WHEN a.puntuacion >= 0 THEN 1
		            WHEN COALESCE(a.clase_no, '') = ? THEN 3
		            WHEN COALESCE(a.clase_no, '') = ? THEN 1.5
		            ELSE 1.25 END) *
		      (CASE WHEN r.veces IS NULL OR r.veces < 2 THEN 1
		            WHEN 1 + 0.5 * (r.veces - 1) > 3 THEN 3
		            ELSE 1 + 0.5 * (r.veces - 1) END)
		    ELSE 0 END), 0),
		  (SELECT COUNT(*) FROM (
		     SELECT asiento_id FROM recurrencias_raa
		     WHERE veces IS NOT NULL GROUP BY asiento_id))
		FROM asientos a
		LEFT JOIN (SELECT asiento_id, MAX(veces) AS veces
		           FROM recurrencias_raa GROUP BY asiento_id) r
		  ON r.asiento_id = a.id`,
		ClaseNoAbsoluto, ClaseNoRelativo, ClaseNoAbsoluto,
		ClaseNoAbsoluto, ClaseNoRelativo).Scan(
		&a.Cuarentena, &a.SinPuntuar, &a.Aciertos, &a.Errores,
		&a.Correcciones, &a.InfraccionesAbsolutas, &puntuados,
		&a.ValorSinTope, &a.Reincidencias)
	if err != nil {
		return a, fmt.Errorf("agregar el ánimo: %w", err)
	}

	rows, err := db.Query(
		`SELECT centro, COUNT(*), COALESCE(SUM(aporte),0)
		 FROM centros_raa GROUP BY centro`)
	if err != nil {
		return a, fmt.Errorf("leer centros: %w", err)
	}
	for rows.Next() {
		var centro string
		var ca CentroAnimo
		if err := rows.Scan(&centro, &ca.Asientos, &ca.Aporte); err != nil {
			rows.Close()
			return a, err
		}
		a.Centros[centro] = ca
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return a, err
	}

	a.ValorSinTope = math.Round(a.ValorSinTope*100) / 100
	a.Valor = a.ValorSinTope
	a.TopeAbsoluto = a.InfraccionesAbsolutas > 0
	if a.TopeAbsoluto && a.Valor > -1 {
		a.Valor = -1
	}
	a.Escala, a.Nivel, a.EstadoEmocional, a.Descripcion =
		mapearEscalaEmocional(a.Valor, a.TopeAbsoluto)
	if puntuados == 0 {
		a.Estado = "sin_datos"
	} else {
		a.Estado = a.EstadoEmocional
	}
	return a, nil
}

// RegistrarAnimo calcula el termómetro y guarda una foto
// fechada en animo_raa: la evolución histórica queda en el
// libro, auditable. Como máximo una foto por minuto y las
// últimas podaFotosAnimo: sin freno ni poda era un JSON por
// interacción creciendo sin cota (familia 8, 2026-12-15).
// Guardar la foto no cambia conducta: es almacenamiento.
func RegistrarAnimo(ruta string) (Animo, error) {
	db, err := abrirLibro(ruta)
	if err != nil {
		return Animo{}, err
	}
	defer db.Close()
	if _, err := db.Exec(esquemaCentros); err != nil {
		return Animo{}, fmt.Errorf("crear el esquema de centros: %w", err)
	}
	if _, err := db.Exec(esquemaAnimo); err != nil {
		return Animo{}, fmt.Errorf("crear el esquema de ánimo: %w", err)
	}
	a, err := calcularAnimoDB(db)
	if err != nil {
		return a, err
	}
	// Freno: si la última foto es de hace menos de un
	// minuto, esta interacción no deja otra. Fecha ilegible
	// o futura no frena: se registra y la poda ordena.
	var ultima sql.NullString
	err = db.QueryRow(`SELECT fecha FROM animo_raa
		ORDER BY id DESC LIMIT 1`).Scan(&ultima)
	if err != nil && err != sql.ErrNoRows {
		return a, fmt.Errorf("leer la última foto de ánimo: %w", err)
	}
	if ultima.Valid {
		if t, perr := time.Parse(time.RFC3339, ultima.String); perr == nil {
			if edad := time.Since(t); edad >= 0 && edad < intervaloFotoAnimo {
				return a, nil
			}
		}
	}
	detalle, err := json.Marshal(a)
	if err != nil {
		return a, err
	}
	if _, err := db.Exec(
		`INSERT INTO animo_raa (fecha, valor, valor_sin_tope, estado, detalle)
		 VALUES (?, ?, ?, ?, ?)`,
		a.Fecha, a.Valor, a.ValorSinTope, a.Estado, string(detalle)); err != nil {
		return a, fmt.Errorf("guardar la foto de ánimo: %w", err)
	}
	if _, err := db.Exec(`DELETE FROM animo_raa WHERE id NOT IN
		(SELECT id FROM animo_raa ORDER BY id DESC LIMIT ?)`,
		podaFotosAnimo); err != nil {
		return a, fmt.Errorf("podar las fotos de ánimo: %w", err)
	}
	return a, nil
}
