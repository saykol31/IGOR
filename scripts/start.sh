#!/bin/sh
# Construye Igor a bin/ y lo arranca en primer plano (para desarrollo en la MSI).
set -eu
cd "$(dirname "$0")/.."
mkdir -p bin
go build -o bin/igor ./cmd/igor
exec ./bin/igor
