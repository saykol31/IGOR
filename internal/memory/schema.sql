-- Esquema inicial de la memoria de Igor.
-- Una sola base SQLite; la escribe una sola goroutine.
-- FTS5 indexa el contenido: conversaciones, hechos y el libro de la casa.

CREATE TABLE IF NOT EXISTS conversations (
    id         INTEGER PRIMARY KEY,
    started_at TEXT NOT NULL,
    channel    TEXT NOT NULL,
    summary    TEXT
);

CREATE TABLE IF NOT EXISTS messages (
    id              INTEGER PRIMARY KEY,
    conversation_id INTEGER NOT NULL REFERENCES conversations(id),
    role            TEXT NOT NULL,
    content         TEXT NOT NULL,
    created_at      TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS facts (
    id         INTEGER PRIMARY KEY,
    topic      TEXT NOT NULL,
    fact       TEXT NOT NULL,
    source     TEXT,
    learned_at TEXT NOT NULL,
    version    INTEGER NOT NULL DEFAULT 1,
    UNIQUE(topic, fact)
);

-- Las versiones salientes de los hechos (Y): corregir un
-- hecho archiva su texto anterior aquí, con su número.
CREATE TABLE IF NOT EXISTS fact_versions (
    fact_id    INTEGER NOT NULL,
    version    INTEGER NOT NULL,
    fact       TEXT NOT NULL,
    source     TEXT,
    learned_at TEXT NOT NULL,
    PRIMARY KEY (fact_id, version)
);

CREATE TABLE IF NOT EXISTS tasks (
    id           INTEGER PRIMARY KEY,
    title        TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'pendiente',
    created_at   TEXT NOT NULL,
    updated_at   TEXT NOT NULL,
    detail       TEXT,
    plan         TEXT,
    pasos_hechos INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS operations (
    id         INTEGER PRIMARY KEY,
    tool       TEXT NOT NULL,
    action     TEXT NOT NULL,
    authorized INTEGER NOT NULL DEFAULT 0,
    result     TEXT,
    created_at TEXT NOT NULL
);

-- Lo que el brazo dejó y ya tuvo su ciclo (C-01): sin esta
-- marca, cada llamada a procesar repetía la historia entera.
CREATE TABLE IF NOT EXISTS processed (
    kind         TEXT NOT NULL,
    name         TEXT NOT NULL,
    processed_at TEXT NOT NULL,
    PRIMARY KEY (kind, name)
);

-- El diario por paso de cada tarea (S-05 completo): cada
-- operación deja su huella idempotente, su inicio ANTES de
-- tocar el mundo y su cierre solo tras quedar verificada. Un
-- paso que un corte deja en «iniciado» se reconcilia por su
-- verificación antes de repetirse — o no se repite.
CREATE TABLE IF NOT EXISTS task_steps (
    task_id    INTEGER NOT NULL,
    idx        INTEGER NOT NULL,
    huella     TEXT NOT NULL,
    previo     TEXT NOT NULL DEFAULT '',
    estado     TEXT NOT NULL,
    verificado INTEGER NOT NULL DEFAULT 0,
    iniciado   TEXT NOT NULL,
    terminado  TEXT,
    PRIMARY KEY (task_id, idx)
);

-- El parte vigente de cada cosa: un solo texto por clave
-- que pisa al anterior. Los hechos son la historia; el
-- estado es lo que vale ahora.
CREATE TABLE IF NOT EXISTS estados (
    clave       TEXT PRIMARY KEY,
    texto       TEXT NOT NULL,
    actualizado TEXT NOT NULL
);

-- El buscador de la casa: texto completo sobre mensajes, hechos y documentos.
CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5(
    kind,        -- 'mensaje' | 'hecho' | 'documento' | 'nota'
    ref_id,      -- id en su tabla o nombre del documento
    content
);

-- Las llaves de la API con nombre propio (W): cada
-- dispositivo o cliente guarda la suya, y revocar una no
-- toca a las demás. En la base vive solo su huella
-- SHA-256; la llave en claro existe una vez, al crearla.
CREATE TABLE IF NOT EXISTS llaves_api (
    nombre   TEXT PRIMARY KEY,
    quien    TEXT NOT NULL,
    huella   TEXT NOT NULL UNIQUE,
    alta     TEXT NOT NULL,
    revocada TEXT NOT NULL DEFAULT ''
);
