#!/usr/bin/env python3
# Parche known_hosts — la siembra del known_hosts propio de Igor.
# Se aplica DESPUÉS de parche_r8.py (y de parche_house.py).
#
# La primera corrida (2026-12-01) encontró el hueco: INSTALACION.md
# decía que la llave de la Legion vive en el known_hosts propio
# (/Igor/data/known_hosts), pero ningún paso la sembraba, y el
# brazo se detenía con «leer el known_hosts propio: no such file
# or directory». Este parche añade el paso que faltaba a la
# sección del brazo: la siembra con ssh-keyscan y la doctrina —
# sembrar no es confiar; la huella fijada es el ancla, y el
# nombre escaneado debe ser el que va tras la @ del destino.
#
# Uso: python3 known_hosts.py <raiz-del-repo>
# El par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe el archivo.
import sys
from pathlib import Path

PARES = {
    "deploy/INSTALACION.md": [
        (
            """USUARIO es su usuario en la Legion; la huella es la de la llave
SSH de la Legion, la misma que guarda HOUSE.md. Sin huella no hay
SSH: Igor la verifica antes de conectar y guarda la llave en su
known_hosts propio (`/Igor/data/known_hosts`).""",
            """USUARIO es su usuario en la Legion; la huella es la de la llave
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
va tras la `@` en `IGOR_SSH_DESTINO`.""",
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
    print("\nknown_hosts aplicado: la siembra quedó escrita.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
