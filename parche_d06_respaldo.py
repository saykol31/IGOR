#!/usr/bin/env python3
# Parche D-06 completo: el respaldo aprende knowledge/ y el
# dataset.
#
# backup.sh ya guardaba la base, memory/, el adaptador, la
# configuración, el model-config, el known_hosts y las
# vigilias — pero knowledge/ (el conocimiento curado que
# Igor indexa al arrancar) seguía fuera, y el dataset de
# ejemplos (data/dataset.jsonl, nacido con la pieza del
# dataset) tampoco entraba. Las dos son conocimiento de la
# casa: si Igor renace del respaldo, renace también con lo
# que sabe y con la leña de su adaptador futuro.
#
# - scripts/backup.sh: dos copias más, en el estilo de las
#   que ya están (knowledge avisa si falta, como memory/; el
#   dataset va en silencio, como los demás archivos de data/).
# - INSTALACION.md §6: la enumeración del respaldo dice lo
#   que el script hace.
#
# Uso: python3 parche_d06_respaldo.py [raiz]
# Base: 0ce8e0a (T-04).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

PARES = {
    "scripts/backup.sh": [
        (
            """cp -a "$BASE/memory" "$DEST/" || echo "sin carpeta memory en $BASE\"""",
            """cp -a "$BASE/memory" "$DEST/" || echo "sin carpeta memory en $BASE"
cp -a "$BASE/knowledge" "$DEST/" || echo "sin carpeta knowledge en $BASE\"""",
        ),
        (
            """cp -a "$BASE/data/vigilias.json" "$DEST/data/" 2>/dev/null || true""",
            """cp -a "$BASE/data/vigilias.json" "$DEST/data/" 2>/dev/null || true
cp -a "$BASE/data/dataset.jsonl" "$DEST/data/" 2>/dev/null || true""",
        ),
    ],
    "deploy/INSTALACION.md": [
        (
            """libro de la casa en Markdown, el adaptador, la configuración
(`config.json` y `config.local.json` con las llaves), la
declaración del modelo y la identidad SSH de la Legion
(`data/known_hosts`): todo lo que Igor necesita para renacer
operativo.""",
            """libro de la casa en Markdown, el conocimiento curado de
`knowledge/`, el adaptador, la configuración
(`config.json` y `config.local.json` con las llaves), la
declaración del modelo, la identidad SSH de la Legion
(`data/known_hosts`), el calendario de vigilias
(`data/vigilias.json`) y el dataset de ejemplos
(`data/dataset.jsonl`): todo lo que Igor necesita para
renacer operativo, incluida la leña de su adaptador futuro.""",
        ),
    ],
}

fallos = 0
for rel, pares in PARES.items():
    p = RAIZ / rel
    datos = p.read_bytes()
    crlf = b"\r\n" in datos
    texto = datos.decode("utf-8").replace("\r\n", "\n")
    for viejo, nuevo in pares:
        n = texto.count(viejo)
        if n != 1:
            print(f"FALLO {rel}: ancla encontrada {n} veces:\n---\n{viejo[:160]}...\n---")
            fallos += 1
            continue
        texto = texto.replace(viejo, nuevo, 1)
    if crlf:
        texto = texto.replace("\n", "\r\n")
    p.write_bytes(texto.encode("utf-8"))
    print(f"OK {rel}: {len(pares)} pares")

if fallos:
    print(f"\n{fallos} anclas fallaron: revisa antes de darlo por bueno.")
    sys.exit(1)
print("\nParche aplicado. Pruébalo contra una casa falsa antes de commitear.")
