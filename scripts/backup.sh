#!/bin/sh
# Respaldo de la identidad de Igor: base de datos, adaptador y libro de la casa.
# Uso: scripts/backup.sh <directorio-destino>
set -eu
cd "$(dirname "$0")/.."
DEST="${1:?falta el directorio destino}"
mkdir -p "$DEST"
cp -a data/igor.db "$DEST/" 2>/dev/null || echo "sin base de datos todavía"
cp -a models/adapters "$DEST/" 2>/dev/null || true
cp -a knowledge "$DEST/" 2>/dev/null || true
cp -a training "$DEST/" 2>/dev/null || true
echo "Respaldo de identidad en $DEST"
