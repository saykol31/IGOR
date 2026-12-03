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
    UNIQUE(topic, fact)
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

-- El buscador de la casa: texto completo sobre mensajes, hechos y documentos.
CREATE VIRTUAL TABLE IF NOT EXISTS search_index USING fts5(
    kind,        -- 'mensaje' | 'hecho' | 'documento'
    ref_id,      -- id en su tabla o nombre del documento
    content
);
