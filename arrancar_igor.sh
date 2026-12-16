#!/bin/bash
# Arranque de Igor con su entorno completo.
# Sin estas variables el brazo nace sin destino SSH (todo paso
# remoto falla con «sin destino SSH configurado») y la sonda de
# Jellyfin apunta a la máquina local en vez de a la Legion.
export IGOR_SSH_DESTINO=root@omv
export IGOR_SSH_HUELLA=SHA256:<huella-local>
export IGOR_JELLYFIN_URL=http://<ip-lan-servidor>:8096
exec /Igor/app/igor -base /Igor
