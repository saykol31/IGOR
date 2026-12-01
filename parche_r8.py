#!/usr/bin/env python3
# Parche R-8 — Instalación y respaldo (plan_rebanadas_revision.md).
# Se aplica DESPUÉS de parche_r7.py.
#
# 1) El triángulo de rutas se cierra: el código ya busca contra
#    la base (DirMemoria = <base>/memory, datos contra <base>);
#    lo que faltaba era la unidad y el documento. La unidad
#    arranca el binario con -base /Igor, y la nota de config.json
#    deja de decir que la API escucha «en la Legion».
# 2) INSTALACION.md corregido y completo: residencia en la MSI,
#    la base /Igor con su forma, el usuario igor y sus permisos,
#    el override del brazo con la huella, llama.cpp en la Legion
#    (8081, por su nombre tailnet), el recolector con los
#    temporizadores de la R-6 y el acceso por Tailscale.
# 3) scripts/backup.sh: la base sale con sqlite3 .backup (copia
#    consistente aunque Igor escriba; nunca cp del archivo vivo)
#    y el respaldo incluye el libro de la casa (memory/) y el
#    adaptador. Fuera las carpetas knowledge/ y training/, que
#    ya no existen. Sin sqlite3, el script se niega en voz alta.
#
# Uso: python3 parche_r8.py <raiz-del-repo>
# Cada par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe ese archivo.
import sys
from pathlib import Path

PARES = {
    "deploy/igor.service": [
        (
            """ExecStart=/Igor/app/bin/igor""",
            """ExecStart=/Igor/app/bin/igor -base /Igor""",
        ),
    ],
    "config.json": [
        (
            """La API solo escucha dentro de la Legion; al teléfono se llega por la tailnet de Tailscale (el túnel WireGuard que Tailscale organiza).""",
            """La API solo escucha dentro de la MSI; se llega por la tailnet de Tailscale, nunca expuesta a la red abierta.""",
        ),
    ],
    "scripts/backup.sh": [
        (
            """#!/bin/sh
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
""",
            """#!/bin/sh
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
""",
        ),
    ],
    "deploy/INSTALACION.md": [
        (
            """# Instalación de Igor en la Legion

Igor se construye en la MSI y se sirve en la Legion.

1. En la MSI: `go build -o bin/igor ./cmd/igor`
2. En la Legion se instala además el recolector (`go build -o bin/recolector ./cmd/recolector`),
   con su temporizador: corrida corta cada 5 días, corrida larga mensual.
3. Las plantillas de `memory/` se copian a `/Igor/memory/` en el disco de Igor.
4. Copiar a la Legion: el binario (`bin/igor`), `config.json`, `models/model-config.json`,
   el adaptador (`models/adapters/`) y el libro de la casa (`knowledge/`).
5. El disco de Igor se monta como `/Igor` en la Legion; ahí viven la base de datos,
   el modelo base y los respaldos.
6. Instalar la unidad: `sudo cp deploy/igor.service /etc/systemd/system/`
   y `sudo systemctl enable --now igor`.
7. La API escucha solo en local: al teléfono se llega por el túnel WireGuard,
   nunca expuesta a la red abierta.
""",
            """# Instalación de Igor

Igor vive en la MSI; su cerebro y su recolector viven en la Legion.
Cada pieza se instala en su máquina, y la base es una sola: `/Igor`.

## Dónde vive cada pieza

- **La MSI** — Igor (el mayordomo): el servicio `igor`, su base de
  datos, su libro de la casa y su disco `/Igor`.
- **La Legion** — el cerebro (llama.cpp con Qwen, puerto 8081) y el
  recolector de instantáneas con sus temporizadores.
- **El acceso** — la API escucha en `127.0.0.1:8471` de la MSI; se
  llega por la tailnet de Tailscale, nunca expuesta a la red abierta.

## 1. La base: /Igor en la MSI

El disco de Igor se monta fijo en `/Igor` (ext4, por UUID en
`/etc/fstab`). La base lo guarda todo con esta forma:

    /Igor/
      config.json          la configuración (del repo)
      config.local.json    las llaves de la API (fuera del repo)
      memory/              el libro de la casa (IDENTITY, PERSONALITY, HOUSE…)
      models/              la configuración del cerebro y el adaptador
      data/                la base SQLite y el known_hosts propio
      app/                 el repo, con el binario en app/bin/igor

Las plantillas de `memory/` del repo se copian a `/Igor/memory`:

    cp -a app/memory/. /Igor/memory/

## 2. El usuario igor

    sudo useradd --system --home-dir /Igor --shell /usr/sbin/nologin igor
    sudo chown -R igor:igor /Igor/data /Igor/memory

El servicio corre como `igor`; el resto de la base basta con que
lo pueda leer.

## 3. Construir y servir

    cd /Igor/app && go build -o bin/igor ./cmd/igor
    sudo cp deploy/igor.service /etc/systemd/system/
    sudo systemctl enable --now igor

La unidad arranca el binario con `-base /Igor`: el código busca
`config.json`, `memory/` y `models/` contra esa base, y los datos
contra `data/`. Una sola verdad en servicio, código y documento.

El brazo (el SSH a la Legion) se configura por entorno, con un
override de la unidad (`sudo systemctl edit igor`):

    [Service]
    Environment=IGOR_SSH_DESTINO=USUARIO@omv
    Environment=IGOR_SSH_HUELLA=<la huella SHA256 de la Legion>

USUARIO es su usuario en la Legion; la huella es la de la llave
SSH de la Legion, la misma que guarda HOUSE.md. Sin huella no hay
SSH: Igor la verifica antes de conectar y guarda la llave en su
known_hosts propio (`/Igor/data/known_hosts`).

## 4. El cerebro en la Legion

llama.cpp corre en Docker (contenedor `llama`, compose en
`/compose/llama`), con el modelo en `/appdata/llama/models/` y el
puerto 8081 publicado. Se levanta con:

    cd /compose/llama && docker compose up -d

Igor lo busca por su nombre de la tailnet,
`http://omv.tail7e6858.ts.net:8081`, como va en
`models/model-config.json`.

## 5. El recolector en la Legion

    go build -o bin/recolector ./cmd/recolector
    sudo cp bin/recolector /usr/local/bin/
    sudo mkdir -p /Igor/instantaneas
    sudo cp deploy/igor-recolector-corta.service deploy/igor-recolector-corta.timer /etc/systemd/system/
    sudo cp deploy/igor-recolector-larga.service deploy/igor-recolector-larga.timer /etc/systemd/system/
    sudo systemctl enable --now igor-recolector-corta.timer igor-recolector-larga.timer

Corrida corta cada 5 días y larga mensual; las instantáneas caen
en `/Igor/instantaneas`, que es donde el brazo de Igor las lee.

## 6. Respaldo

    IGOR_HOME=/Igor scripts/backup.sh /ruta/del/respaldo

La base sale con `sqlite3 .backup` — una copia consistente aunque
Igor esté escribiendo; nunca un `cp` del archivo vivo — junto al
libro de la casa en Markdown y el adaptador.
""",
        ),
    ],
}


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    fallos = 0
    for ruta_rel, pares in PARES.items():
        ruta = raiz / ruta_rel
        texto = ruta.read_text(encoding="utf-8")
        tocado = False
        for i, (viejo, nuevo) in enumerate(pares, 1):
            n = texto.count(viejo)
            if n != 1:
                print(f"FALLO {ruta_rel} par {i}: {n} ocurrencias (se exige 1)")
                fallos += 1
                continue
            texto = texto.replace(viejo, nuevo)
            tocado = True
            print(f"ok    {ruta_rel} par {i}")
        if tocado and fallos == 0:
            ruta.write_text(texto, encoding="utf-8")
    if fallos:
        print(f"\n{fallos} pares sin aplicar: revisar antes de seguir.")
        return 1
    print("\nR-8 aplicada: todos los pares, una sola ocurrencia cada uno.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
