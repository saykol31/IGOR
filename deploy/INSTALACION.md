# Instalación de Igor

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
      memory/              el libro de la casa (IDENTITY, PERSONALITY, HOUSE, acuses_igor…)
      models/              la configuración del cerebro y el adaptador
      data/                la base SQLite y el known_hosts propio
      app/                 el repo, con el binario en app/bin/igor

Las plantillas de `memory/` del repo se copian a `/Igor/memory`:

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
SSH: Igor la verifica antes de conectar contra su known_hosts
propio (`/Igor/data/known_hosts`).

La llave pública de la Legion se siembra una vez en ese archivo,
a mano:

    ssh-keyscan -t ed25519 omv 2>/dev/null > /Igor/data/known_hosts

Sembrar no es confiar: la línea es solo el transporte de una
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
libro de la casa en Markdown, el adaptador, la configuración
(`config.json` y `config.local.json` con las llaves), la
declaración del modelo y la identidad SSH de la Legion
(`data/known_hosts`): todo lo que Igor necesita para renacer
operativo. El destino del respaldo guarda las llaves: es un
secreto más de la casa.
