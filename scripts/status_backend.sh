#!/usr/bin/env bash
# Construye status-backend, el ejecutable de status-go que el puente
# supervisa (cmd/puente), desde el commit FIJADO de status-go: el mismo
# que la app de la casa lleva como submódulo vendor/status-go, para que
# los dos extremos hablen la misma versión del protocolo.
#
# La receta es la del propio upstream, no un `go build` a pelo:
#   1. nimble resuelve el Nim fijado de status-go (2.2.6) y sus paquetes;
#   2. `make generate` crea el código que no vive en git (migraciones
#      go-bindata y protobuf) — pide protoc >= 36 en el PATH;
#   3. `make status-backend` compila las bibliotecas nativas de Nim
#      (libtkl, libsds) y enlaza el ejecutable con cgo.
#
# Requisitos en el PATH: git, go, nimble y protoc >= 36 (en la MSI ya
# están los cuatro, del build de la app).
#
# Uso:
#   scripts/status_backend.sh [ruta-de-salida]
# La salida por defecto es /Igor/puente/status-backend.
set -euo pipefail

COMMIT="4378828ad8917a96e93f9899b4e12b24c4eaa6e7"
DESTINO="${1:-/Igor/puente/status-backend}"

for herramienta in git go nimble protoc; do
  command -v "$herramienta" >/dev/null || { echo "falta $herramienta en el PATH" >&2; exit 1; }
done

OBRA="$(mktemp -d)"
trap 'rm -rf "$OBRA"' EXIT

cd "$OBRA"
git init -q
git remote add origin https://github.com/status-im/status-go.git
git fetch -q --depth 1 origin "$COMMIT"
git checkout -q FETCH_HEAD

make status-backend

mkdir -p "$(dirname "$DESTINO")"
cp build/bin/status-backend "$DESTINO"
# El ejecutable enlaza bibliotecas dinamicas nacidas en el arbol de
# build (libsds.so y las que ldd resuelva dentro de el): viajan con
# el a su carpeta, o fuera del arbol no arranca.
ldd build/bin/status-backend | awk '{print $1, $3}' | while read -r lib ruta; do
  if [ "$ruta" = "found" ] || [ ! -f "$ruta" ]; then
    ruta="$(find . -name "$lib" -print -quit)"
  fi
  case "$ruta" in
    "$PWD"/*) cp "$ruta" "$(dirname "$DESTINO")/" && echo "biblioteca acompanante: $lib" ;;
  esac
done
echo "status-backend ($COMMIT) construido en $DESTINO"
