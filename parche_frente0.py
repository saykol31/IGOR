#!/usr/bin/env python3
# Parche Frente 0 — Despliegue sano (D-01, D-02, D-03, D-04)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
#
#   D-01  INSTALACION.md: faltaban las copias de config.json y models/
#         a /Igor (y la creación de config.local.json). Sin ellas,
#         siguiendo la guía al pie de la letra, Igor no arranca.
#   D-02  start.sh: mkdir -p bin antes de compilar; bin/.gitkeep nuevo
#         (el .gitignore lo promete y el repo no lo trae).
#   D-03  ENTREGA-2026-11-28.md: las llaves documentadas no existen
#         (IGOR_API_KEY / {"api_key": ...}); las reales son
#         IGOR_API_KEY_ESEQUIEL / IGOR_API_KEY_CLAUDE y los campos
#         api_key_esequiel / api_key_claude (internal/core/config.go).
#         Se corrige el documento; el código es el que manda.
#   D-04  INSTALACION.md: el acceso por la tailnet que el documento
#         promete no se configuraba en ningún paso. Se añade el paso
#         de Tailscale Serve sobre el 127.0.0.1:8471.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente0.py
# Formato casa: pares old/new anclados exactamente una vez por archivo;
# archivos nuevos solo si no existen o son idénticos. Detecta CRLF y
# traduce los pares antes de buscar (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "deploy" / "INSTALACION.md").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "deploy/INSTALACION.md": [
        (
            """Las plantillas de `memory/` del repo se copian a `/Igor/memory`:

    cp -a app/memory/. /Igor/memory/
""",
            """Las plantillas de `memory/` del repo se copian a `/Igor/memory`:

    cp -a app/memory/. /Igor/memory/

La configuración y los modelos del repo se copian a la base:

    cp -a app/config.json /Igor/config.json
    cp -a app/models/. /Igor/models/

Sin `config.json` en la base, el servicio no arranca: el código lo
lee de `/Igor` y falla si falta. Y las llaves viven en un archivo
local que nace en la propia MSI, nunca en el repo:

    /Igor/config.local.json
    {"api_key_esequiel": "...", "api_key_claude": "..."}

con las dos llaves generadas en la máquina (o por entorno, con
`IGOR_API_KEY_ESEQUIEL` e `IGOR_API_KEY_CLAUDE`).
""",
        ),
        (
            """Sembrar no es confiar: la línea es solo el transporte de una
llave pública. Antes de cada conexión, Igor calcula la huella
de esa llave y la compara con `IGOR_SSH_HUELLA`; si no casa, no
hay SSH. El nombre con el que se escanea debe ser el mismo que
va tras la `@` en `IGOR_SSH_DESTINO`.
""",
            """Sembrar no es confiar: la línea es solo el transporte de una
llave pública. Antes de cada conexión, Igor calcula la huella
de esa llave y la compara con `IGOR_SSH_HUELLA`; si no casa, no
hay SSH. El nombre con el que se escanea debe ser el mismo que
va tras la `@` en `IGOR_SSH_DESTINO`.

El acceso por la tailnet se abre con Tailscale Serve, que publica
el 8471 local solo dentro de la tailnet, con HTTPS:

    sudo tailscale serve --bg http://127.0.0.1:8471

La API queda en `https://<nodo>.<tailnet>.ts.net` (el nombre del
nodo y el de la tailnet los da `tailscale status` en la MSI). La
escucha sigue en `127.0.0.1`: sin Serve no hay acceso desde
ninguna máquina, y fuera de la tailnet la API no existe.
""",
        ),
    ],
    "scripts/start.sh": [
        (
            """cd "$(dirname "$0")/.."
go build -o bin/igor ./cmd/igor
""",
            """cd "$(dirname "$0")/.."
mkdir -p bin
go build -o bin/igor ./cmd/igor
""",
        ),
    ],
    "ENTREGA-2026-11-28.md": [
        (
            """  llave (IGOR_API_KEY o config.local.json); peticiones, trabajos,
""",
            """  llaves (IGOR_API_KEY_ESEQUIEL / IGOR_API_KEY_CLAUDE o
  config.local.json); peticiones, trabajos,
""",
        ),
        (
            """- Antes de servir: define la llave (`IGOR_API_KEY` o
  `config.local.json` con `{"api_key": "..."}`). Sin llave, la API
  se niega a servir las rutas con llave.
""",
            """- Antes de servir: define las llaves (`IGOR_API_KEY_ESEQUIEL` e
  `IGOR_API_KEY_CLAUDE`, o `config.local.json` con
  `{"api_key_esequiel": "...", "api_key_claude": "..."}`). Sin
  llaves, la API se niega a servir las rutas con llave.
""",
        ),
    ],
}

NUEVOS = {
    "bin/.gitkeep": "",
}


def traducir(texto: str, crlf: bool) -> str:
    return texto.replace("\n", "\r\n") if crlf else texto


def aplicar(ruta_rel: str, pares) -> None:
    ruta = RAIZ / ruta_rel
    crudo = ruta.read_bytes()
    crlf = b"\r\n" in crudo
    texto = crudo.decode("utf-8")
    for old, new in pares:
        o, n = traducir(old, crlf), traducir(new, crlf)
        veces = texto.count(o)
        if veces != 1:
            sys.exit(f"ERROR en {ruta_rel}: un par ancla {veces} veces (esperado: 1). Nada aplicado en este archivo.")
        texto = texto.replace(o, n)
    ruta.write_bytes(texto.encode("utf-8"))
    print(f"OK  {ruta_rel} ({len(pares)} pares)")


def crear_nuevos() -> None:
    for ruta_rel, contenido in NUEVOS.items():
        ruta = RAIZ / ruta_rel
        if ruta.exists():
            if ruta.read_bytes() == contenido.encode("utf-8"):
                print(f"OK  {ruta_rel} (ya existía, idéntico)")
                continue
            sys.exit(f"ERROR: {ruta_rel} ya existe con otro contenido. Nada creado.")
        ruta.parent.mkdir(parents=True, exist_ok=True)
        ruta.write_bytes(contenido.encode("utf-8"))
        print(f"OK  {ruta_rel} (nuevo)")


for ruta_rel, pares in PARES.items():
    aplicar(ruta_rel, pares)
crear_nuevos()
print("Frente 0 aplicado: D-01, D-02, D-03, D-04.")
