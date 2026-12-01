#!/bin/sh
# Respaldo de la identidad de Igor: base de datos CONSISTENTE,
# el libro de la casa en Markdown y el adaptador.
# Uso: scripts/backup.sh <directorio-destino>
# La base sale de donde vive Igor: IGOR_HOME si está fijado; si
# no, la raíz de este repo (el modo de desarrollo).
set -eu
BASE="${IGOR_HOME:-$(cd "$(dirname "$0")/.." && pwd)}"
DEST="${1:?falta el directorio destino}"
mkdir -p "$DEST"
DB="$BASE/data/igor.db"
if [ -f "$DB" ]; then
    command -v sqlite3 >/dev/null 2>&1 || {
        echo "falta sqlite3: sin copia consistente no hay respaldo (sudo apt install sqlite3)" >&2
        exit 1
    }
    # Copia consistente de SQLite: .backup habla con el motor y
    # entrega una base entera y válida aunque Igor esté
    # escribiendo. Un cp del archivo vivo puede copiar una base
    # rasgada a mitad de escritura.
    sqlite3 "$DB" ".backup '$DEST/igor.db'"
    echo "base de datos consistente en $DEST/igor.db"
else
    echo "sin base de datos todavía en $DB"
fi
cp -a "$BASE/memory" "$DEST/" || echo "sin carpeta memory en $BASE"
cp -a "$BASE/models/adapters" "$DEST/" 2>/dev/null || true
echo "Respaldo de identidad en $DEST"
