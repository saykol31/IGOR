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

Ese archivo es la excepción a la regla de la base: no basta
con que Igor lo lea — nadie más debe leerlo. Las llaves de la
API quedan dentro, y un archivo legible por cualquier usuario
local las regala. Nace con dueño y modo expresos:

    sudo chown igor:igor /Igor/config.local.json
    sudo chmod 600 /Igor/config.local.json

(600: solo el dueño lee y escribe. El servicio corre como
`igor`, así que el dueño es él.)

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

La otra mitad de la ceremonia es la llave DEL PROPIO Igor:
la huella verifica al servidor, pero el servidor también
tiene que saber quién llama. Sin una llave suya aceptada en
el destino no hay autenticación, y el brazo no se mueve.

Lo recomendado es una llave DEDICADA, solo de Igor, sin
frase de paso (un servicio no puede teclearla), nacida ya
como el usuario del servicio para que dueño y permisos
salgan bien de fábrica:

    sudo -u igor ssh-keygen -t ed25519 -f /Igor/data/clave_igor -N "" -C "igor"

La privada queda en 600 y la pública en 644, propiedad de
`igor`. Su mitad pública se instala una vez en el destino,
en el `authorized_keys` del usuario de `IGOR_SSH_DESTINO`:

    ssh-copy-id -i /Igor/data/clave_igor.pub USUARIO@omv

(a mano vale igual: el contenido de `clave_igor.pub` como
una línea en `~/.ssh/authorized_keys` del destino, con la
carpeta `~/.ssh` en 700 y el archivo en 600).

La unidad la declara junto a las otras dos variables:

    Environment=IGOR_SSH_LLAVE=/Igor/data/clave_igor

Con `IGOR_SSH_LLAVE` fijada, ssh sale SOLO con esa llave
(IdentitiesOnly): la identidad general del usuario del
sistema no entra en el brazo. Sin fijarla, Igor usa las
llaves por defecto de quien lo ejecuta — funciona, pero
mezcla la identidad de la persona con la del servicio.

## La cuenta del brazo en la Legion (T)

El destino del brazo no es root ni la cuenta de la
persona: es un usuario de servicio propio, `igor`, con
los permisos medidos para lo que el brazo hace — leer el
estado de los servicios y lanzar el recolector — y nada
más. Se crea una vez, a mano, en la Legion:

    sudo useradd -m -s /bin/bash igor
    sudo usermod -aG _ssh igor

En esta casa el sshd solo admite los grupos de su
`AllowGroups` (`root _ssh`): sin el grupo `_ssh` el
usuario existe pero no entra — el diario lo dice tal
cual, «none of user's groups are listed in AllowGroups»,
y la llave ni se examina.

La cuenta **no** está en el grupo `docker`. Hasta el
2026-12-05 lo estuvo — el brazo corría la sonda de
servicios por SSH y el socket no se lee sin ese grupo
—, pero el precio era el que la revisión de esa noche
nombró sin rebaja: el grupo docker equivale a root en
todo el anfitrión, no solo dentro de los contenedores.
El sellado (fallo de Esequiel, vía del recolector, no
sondas con sudoers): la sonda la corre ahora el
**recolector en la propia Legion, como root**, cada
minuto, y deja su salida en
`/Igor/instantaneas/servicios-vigente.json`; el brazo
solo lee ese archivo. La cuenta queda reducida a leer
archivos y lanzar el recolector.

    sudo cp deploy/igor-recolector-servicios.service deploy/igor-recolector-servicios.timer /etc/systemd/system/
    sudo systemctl enable --now igor-recolector-servicios.timer

En una instalación que ya tenía el grupo, el retiro es
un paso de campo, tras desplegar el recolector nuevo y
ver la primera instantánea:

    sudo gpasswd -d igor docker
    id igor   # igor y _ssh, nada más

## Los datos de la corriente (el contador)

La cadena de SMT alimenta el CSV en
`/Igor/contador/DailyData.csv`, como root y con
permisos 600: la cuenta del brazo no entra ahí. El
puente es el recolector, con su temporizador diario
(14:05, tras la recogida de las ~13:48):

    sudo cp deploy/igor-recolector-contador.service deploy/igor-recolector-contador.timer /etc/systemd/system/
    sudo systemctl enable --now igor-recolector-contador.timer

La corrida deja la copia en
`/Igor/instantaneas/datos-corriente.csv`, legible por
la cuenta `igor`. En la MSI, el entorno de Igor
apunta el contador a la copia local que el brazo
mantiene fresca en cada lectura de la vigía:

    IGOR_CONTADOR_CSV=/Igor/data/datos-corriente.csv

La llave pública de Igor (`clave_igor.pub`, la de la
sección anterior) se instala en su `authorized_keys`:

    sudo -u igor mkdir -p /home/igor/.ssh
    sudo -u igor tee /home/igor/.ssh/authorized_keys < /Igor/data/clave_igor.pub
    sudo chmod 700 /home/igor/.ssh
    sudo chmod 600 /home/igor/.ssh/authorized_keys

El recolector corre como este usuario cuando el brazo lo
lanza, así que lo suyo tiene que ser suyo: su carpeta de
instantáneas y su llave de Immich.

    sudo mkdir -p /Igor/instantaneas
    sudo chown igor:igor /Igor/instantaneas /Igor/immich.key

Y el entorno del servicio cambia de identidad:

    Environment=IGOR_SSH_DESTINO=igor@omv
    Environment=IGOR_SSH_LLAVE=/Igor/data/clave_igor

La huella no cambia: es la de la máquina, no la del
usuario.

La batería de comprobación, antes de darlo por hecho —
como `igor` tiene que poder lo suyo y no poder lo demás:

    ssh igor@omv 'whoami; docker ps -q | head -1; ls /Igor/instantaneas'
    ssh igor@omv 'sudo -n true'        # debe NEGAR: no hay sudo
    ssh igor@omv 'cat /root/.ssh/authorized_keys'   # debe NEGAR

Con la batería en verde, el brazo entra en la Legion con
nombre propio y la fuerza medida. Root queda para la
persona.

La prueba se hace COMO el usuario del servicio, con las
mismas opciones estrictas que Igor usa al conectar (su
propio known_hosts, sin preguntas):

    sudo -u igor ssh -i /Igor/data/clave_igor -o IdentitiesOnly=yes -o UserKnownHostsFile=/Igor/data/known_hosts -o StrictHostKeyChecking=yes USUARIO@omv hostname

Si devuelve el nombre del destino sin pedir contraseña ni
preguntar por la llave del anfitrión, la ceremonia está
completa: destino, huella, known_hosts y llave casan.

El acceso por la tailnet se abre con Tailscale Serve, que publica
el 8471 local solo dentro de la tailnet, con HTTPS:

    sudo tailscale serve --bg http://127.0.0.1:8471

La API queda en `https://<nodo>.<tailnet>.ts.net` (el nombre del
nodo y el de la tailnet los da `tailscale status` en la MSI). La
escucha sigue en `127.0.0.1`: sin Serve no hay acceso desde
ninguna máquina, y fuera de la tailnet la API no existe.

### Las variables de la casa (MSI–Legion)

Igor vive en la MSI, pero su casa está repartida: dos valores
que el código trae de fábrica apuntan a la máquina donde Igor
corre, y en esta distribución eso es la máquina equivocada. Se
fijan en el mismo override de la unidad que el brazo:

    [Service]
    Environment=IGOR_JELLYFIN_URL=http://<ip-lan-servidor>:8096
    Environment=IGOR_BIBLIOTECA_IMMICH=<la biblioteca de Immich en la Legion>

- `IGOR_JELLYFIN_URL` — dónde Igor pregunta por Jellyfin. Sin
  fijarla vale `http://127.0.0.1:8096`: la MSI, donde no hay
  ningún Jellyfin. El de la casa está en la Legion
  (<ip-lan-servidor>, puerto 8096).
- `IGOR_BIBLIOTECA_IMMICH` — la carpeta raíz de la biblioteca
  de Immich **en el disco de la Legion**: es allí donde el
  recolector trabaja cuando Igor le ordena un ingreso o el
  inventario posterior. Sin fijarla, el brazo se niega a
  lanzar la mano y el ingreso no existe.

## 4. El cerebro en la Legion

llama.cpp corre en Docker (contenedor `llama`, compose en
`/compose/llama`), con el modelo en `/appdata/llama/models/` y el
puerto 8081 publicado. Se levanta con:

    cd /compose/llama && docker compose up -d

Igor lo busca por su nombre de la tailnet,
`http://<nodo>.<tailnet>.ts.net:8081`, como va en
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

El modo ingresar necesita además la llave de la API de Immich
— la que se crea en el panel de Immich, en la cuenta
administradora — guardada en la propia Legion:

    sudo sh -c 'umask 077; printf %s "<la llave de Immich>" > /Igor/immich.key'
    sudo chmod 600 /Igor/immich.key

El archivo por defecto es `/Igor/immich.key` (la variable
`INVENTARIO_LLAVE` lo muda). 600 porque es una llave: la lee
solo quien corre los temporizadores. Sin ella, el recolector
inventaría igual, pero no podría chequear ni subir una sola
foto.

## 6. Respaldo

    IGOR_HOME=/Igor scripts/backup.sh /ruta/del/respaldo

La base sale con `sqlite3 .backup` — una copia consistente aunque
Igor esté escribiendo; nunca un `cp` del archivo vivo — junto al
libro de la casa en Markdown, el conocimiento curado de
`knowledge/`, el adaptador, la configuración
(`config.json` y `config.local.json` con las llaves), la
declaración del modelo, la identidad SSH de la Legion
(`data/known_hosts`), el calendario de vigilias
(`data/vigilias.json`) y el dataset de ejemplos
(`data/dataset.jsonl`): todo lo que Igor necesita para
renacer operativo, incluida la leña de su adaptador futuro. El destino del respaldo guarda las llaves: es un
secreto más de la casa.
