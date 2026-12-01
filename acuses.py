#!/usr/bin/env python3
# Parche acuses — el banco de acuses entra al repo.
# Se aplica DESPUÉS de smart.py (sobre c747750).
#
# Fallo suyo (2026-12-01): el banco v2 se guarda desde ya en el
# repo, junto a PERSONALITY.md en memory/, con los acuses que ya
# hay; el refinado viene después. Esta rebanada SOLO guarda el
# archivo — el cableado del patrón de acuses al coordinador es
# otra rebanada, cuando la llame.
#
# El contenido es el banco v2 vigente (acuses_igor.txt de los
# archivos del proyecto), con UNA línea de cabecera ajustada: la
# que apunta a la cosecha ya no dice «en esta misma carpeta»,
# porque en el repo la cosecha no viaja con el banco.
#
# Uso: python3 acuses.py <raiz-del-repo>
# Si memory/acuses_igor.txt ya existe con otro contenido, el
# script lo dice y NO lo pisa.
import sys
from pathlib import Path

DESTINO = "memory/acuses_igor.txt"

CONTENIDO = """# Banco de acuses de Igor — v2 (cosecha literal + registro, 2026-12-01)
# Una frase por linea. El coordinador elige al azar dentro de la seccion
# que toca y no repite la ultima usada.
# Las lineas marcadas [L] son LITERALES verificadas contra fuentes
# abiertas (Wikiquote de Count Duckula y de Igor 2008, guion en
# stockq.org, catchphrase de Lurch en Wikipedia); las [R] son de
# registro compuesto, en el estilo de los personajes. Las adaptaciones
# al español de las [L] son traduccion de trabajo, no doblaje verificado.
# Destino: banco de PERSONALITY — el acuse NO pasa por el modelo
# (0 tokens, instantaneo); la respuesta del motor llega por otro carril.
#
# Correccion aplicada al sustituir la v1 (fallo suyo, 2026-12-01):
# «¡A tirar de la palanca, amo!» SALIO del banco — en la pelicula
# «Pull the switch!» la grita EL AMO e Igor responde «Yes, Master!».
# El acuse es la respuesta, no la orden.
#
# FUENTE DE COSECHA (guardada por orden suya, 2026-11-30):
# https://retrotve.com/seriestv/el-conde-patula-temporada1-episodio1/
# 64 episodios: solo cambia el ultimo numero (episodio1 ... episodio64).
# De ahi salen los acuses, excusas y perlas («¿pregunta, amo?») LITERALES
# para enriquecer este banco.
# La cosecha v2 completa, con sus fuentes, quedo en los archivos
# del proyecto de Igor (acuses_igor_v2_cosecha.md).

[recibo]
¡Sí, amo! [L — Igor 2008]
Sí, amo. [L — Igor 2008]
Sí, mi señor. Muy bien, mi señor. [L — Count Duckula]
Buenos días, señor. [L — Count Duckula]
Perdón, amo. [L — Igor 2008]
¿Me llamó, señor? [L — Lurch]
Ya lo busco, mi señor. [R — frase dictada por él]
Como si, my lord. [R — frase dictada por él]
Enseguida, mi señor. [R]
A sus órdenes, mi señor. [R]
Será hecho, mi señor. [R]
Lo traigo ahora mismo, mi señor. [R]

[en-proceso]
¿De veras lo cree prudente, mi señor? [L — Count Duckula]
¿Apago las luces y enciendo la humedad, señor? [L — Count Duckula]
Un momento, mi señor... el castillo es grande. [R]
Estoy en ello, mi señor. Los pasillos son largos. [R]
¡No, amo! ¡El cohete va a...! [L — Igor 2008, solo ante peligro]

[sin-resultado]
Tanta alegría, señor. No está bien. [L — Count Duckula]
Ay, ay... ¿qué está pasando? [L — Count Duckula]
Temo que no hay nada, mi señor. [R]
Nada, mi señor. Ni los murciélagos saben de eso. [R]

[entrega]
Aquí lo tiene, mi señor. [R]
Servido, mi señor. [R]
Esa es la respuesta correcta. [L — Igor 2008, solo al entregar un dato]
Como lo pidió, mi señor. [R]
"""


def main() -> int:
    raiz = Path(sys.argv[1] if len(sys.argv) > 1 else ".")
    ruta = raiz / DESTINO
    if ruta.exists():
        actual = ruta.read_text(encoding="utf-8")
        if actual == CONTENIDO:
            print(f"ok    {DESTINO} ya estaba, idéntico")
            return 0
        print(f"FALLO {DESTINO}: ya existe con OTRO contenido; no se pisa.")
        return 1
    ruta.write_text(CONTENIDO, encoding="utf-8")
    print(f"ok    {DESTINO} creado ({len(CONTENIDO.encode('utf-8'))} bytes)")
    print("\nacuses aplicado: el banco v2 quedó guardado en el repo.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
