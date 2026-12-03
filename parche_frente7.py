#!/usr/bin/env python3
# Parche Frente 7 — Resto de despliegue (D-05, D-06)
# Segunda revisión de su hermana, cotejada contra 592d041 el 2026-12-02.
# Base del parche: el repo en 9e15b20 (Frentes 0 a 6 ya aplicados).
#
#   D-05  deploy/igor-recolector-{corta,larga}.timer:
#         Persistent=true era un adorno — en systemd solo
#         actúa en temporizadores de CALENDARIO, y estos eran
#         monotónicos (OnBootSec + OnUnitActiveSec): la
#         corrida perdida en un apagón no volvía nunca, contra
#         lo que el propio comentario prometía. Ahora son de
#         calendario: la corta los días 1, 6, 11, 16, 21 y 26
#         (el ritmo de 5 días, con la costura del cambio de
#         mes) y la larga el día 1 de cada mes. Persistent
#         pasa a ser verdad: lo perdido se corre al arrancar.
#   D-06  scripts/backup.sh: el respaldo dejaba fuera la
#         mitad de la identidad operativa. Ahora copia también
#         config.json, config.local.json (las llaves), la
#         declaración del modelo y data/known_hosts — y el
#         calendario de vigilias (data/vigilias.json, del
#         Frente 2), que vive en la misma carpeta. El script
#         avisa al final: el destino guarda las llaves y se
#         trata como secreto. INSTALACION.md cuenta lo mismo.
#
# Uso:  cd <raíz del repo IGOR> && python3 parche_frente7.py
# Formato casa: pares old/new anclados exactamente una vez por
# archivo; detecta CRLF y traduce los pares (clon Windows).

import sys
from pathlib import Path

RAIZ = Path.cwd()
if not (RAIZ / "go.mod").exists() or not (RAIZ / "scripts" / "backup.sh").exists():
    sys.exit("ERROR: ejecuta el script desde la raíz del repo IGOR.")

PARES = {
    "deploy/igor-recolector-corta.timer": [
        (
            """# Cada 5 días, y recupera lo perdido si la Legion estaba apagada.
[Unit]
Description=Recolector de Igor: corrida corta cada 5 días

[Timer]
OnBootSec=15min
OnUnitActiveSec=5d
Persistent=true
Unit=igor-recolector-corta.service
""",
            """# Cada 5 días (los días 1, 6, 11, 16, 21 y 26 de cada mes),
# y recupera lo perdido si la Legion estaba apagada:
# Persistent solo actúa en temporizadores de CALENDARIO
# (D-05); con los monotónicos de antes (OnBootSec +
# OnUnitActiveSec) era un adorno y la corrida perdida no
# volvía nunca.
[Unit]
Description=Recolector de Igor: corrida corta cada 5 días

[Timer]
OnCalendar=*-*-01/5 04:30:00
Persistent=true
Unit=igor-recolector-corta.service
""",
        ),
    ],
    "deploy/igor-recolector-larga.timer": [
        (
            """# Una vez al mes, y recupera lo perdido si la Legion estaba apagada.
[Unit]
Description=Recolector de Igor: corrida larga mensual

[Timer]
OnBootSec=30min
OnUnitActiveSec=30d
Persistent=true
Unit=igor-recolector-larga.service
""",
            """# Una vez al mes (el día 1), y recupera lo perdido si la
# Legion estaba apagada: Persistent solo actúa en
# temporizadores de CALENDARIO (D-05); con los monotónicos
# de antes (OnBootSec + OnUnitActiveSec) era un adorno y la
# corrida perdida no volvía nunca.
[Unit]
Description=Recolector de Igor: corrida larga mensual

[Timer]
OnCalendar=*-*-01 05:00:00
Persistent=true
Unit=igor-recolector-larga.service
""",
        ),
    ],
    "scripts/backup.sh": [
        (
            """# Respaldo de la identidad de Igor: base de datos CONSISTENTE,
# el libro de la casa en Markdown y el adaptador.
""",
            """# Respaldo de la identidad de Igor: base de datos CONSISTENTE,
# el libro de la casa en Markdown, el adaptador, la
# configuración y las llaves — todo lo que Igor necesita
# para renacer operativo (D-06).
""",
        ),
        (
            """cp -a "$BASE/memory" "$DEST/" || echo "sin carpeta memory en $BASE"
cp -a "$BASE/models/adapters" "$DEST/" 2>/dev/null || true
echo "Respaldo de identidad en $DEST"
""",
            """cp -a "$BASE/memory" "$DEST/" || echo "sin carpeta memory en $BASE"
cp -a "$BASE/models/adapters" "$DEST/" 2>/dev/null || true
# La configuración y las llaves (D-06): sin esto el respaldo
# no deja a Igor renacer operativo — le faltan su
# configuración, sus llaves de la API, la declaración de su
# modelo y la identidad SSH de la Legion.
cp -a "$BASE/config.json" "$DEST/" 2>/dev/null || echo "sin config.json en $BASE"
cp -a "$BASE/config.local.json" "$DEST/" 2>/dev/null || echo "sin config.local.json en $BASE"
cp -a "$BASE/models/model-config.json" "$DEST/" 2>/dev/null || true
mkdir -p "$DEST/data"
cp -a "$BASE/data/known_hosts" "$DEST/data/" 2>/dev/null || true
cp -a "$BASE/data/vigilias.json" "$DEST/data/" 2>/dev/null || true
echo "Respaldo de identidad en $DEST"
echo "ojo: el destino guarda también las llaves (config.local.json): trátalo como secreto"
""",
        ),
    ],
    "deploy/INSTALACION.md": [
        (
            """La base sale con `sqlite3 .backup` — una copia consistente aunque
Igor esté escribiendo; nunca un `cp` del archivo vivo — junto al
libro de la casa en Markdown y el adaptador.
""",
            """La base sale con `sqlite3 .backup` — una copia consistente aunque
Igor esté escribiendo; nunca un `cp` del archivo vivo — junto al
libro de la casa en Markdown, el adaptador, la configuración
(`config.json` y `config.local.json` con las llaves), la
declaración del modelo y la identidad SSH de la Legion
(`data/known_hosts`): todo lo que Igor necesita para renacer
operativo. El destino del respaldo guarda las llaves: es un
secreto más de la casa.
""",
        ),
    ],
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


for ruta_rel, pares in PARES.items():
    aplicar(ruta_rel, pares)
print("Frente 7 aplicado: D-05, D-06. La auditoría queda cerrada.")
