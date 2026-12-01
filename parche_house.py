#!/usr/bin/env python3
# Parche HOUSE — memory/HOUSE.md deja de ser una plantilla vacía.
# Se aplica sobre el repo en a457e04 (tras parche_r8.py).
#
# El contenido es el borrador fallado por Esequiel el 2026-12-01:
# la ley de los nombres, la Legion con su huella verificada, la
# MSI como residencia de Igor, el nodo muse y la casa conectada.
# Solo hechos verificados en campo; el suplente va declarado
# como aún no instalado.
#
# Uso: python3 parche_house.py <raiz-del-repo>
# El par old/new debe ocurrir EXACTAMENTE una vez; si no, el
# script lo dice y no escribe el archivo.
import sys
from pathlib import Path

PARES = {
    "memory/HOUSE.md": [
        (
            '# HOUSE.md — PLANTILLA\n\nLa infraestructura que conoce: máquinas y servicios de la casa.\n\n(Se instala en /Igor/memory/HOUSE.md; la copia viva solo la escribe el sistema de memoria.)\n',
            '# HOUSE.md — PLANTILLA\n\nLa infraestructura que conoce: máquinas y servicios de la casa.\n\n(Se instala en /Igor/memory/HOUSE.md; la copia viva solo la escribe el sistema de memoria.)\n\n## La ley de los nombres\n\nLas máquinas se reconocen por su identidad — su nombre en la\ntailnet y la huella de su llave SSH —, nunca por una IP escrita\nen el código. La IP es solo el último-visto: si cambia, el\nnombre manda. Nada de la casa se expone a la red abierta: a\ntodo se llega por la tailnet (dominio `tail7e6858.ts.net`).\n\nLa red local es 192.168.1.0/24, con el gateway de AT&T en\n192.168.1.254.\n\n## omv — la Legion, el servidor\n\nLa caja de los servicios y de las manos de Igor: ahí corren el\ncerebro principal y el recolector.\n\n- **Identidad:** hostname `omv`; nombre tailnet\n  `omv.tail7e6858.ts.net`; OpenMediaVault 8.7.1 sobre Debian.\n- **SSH:** huella ED25519 de su llave —\n  `SHA256:A3Eo95Vl22PdpnFidobWbl9U+kwIP7Sd9P+w/wiM9Xw`\n  (verificada el 2026-12-01 en la propia máquina). Sin esa\n  huella no hay SSH: es la que Igor comprueba antes de\n  conectar (`IGOR_SSH_HUELLA`).\n- **Último-visto:** LAN 192.168.1.72 (fija), Tailscale\n  100.107.192.57.\n- **Discos:** SN7100 de 1 TB (sistema y datos) y el G-DRIVE\n  (WD40EMRX de 4 TB: fotos y media). Sin batería: trabaja\n  siempre enchufada, con Wake-on-LAN activado.\n- **Servicios:**\n  - Jellyfin — `:8096` (las películas y los animados de la\n    familia).\n  - poste — `:8080` y `:8443`, el correo de penabarro.com.\n  - Immich — `:2283`, el respaldo de fotos de los teléfonos.\n  - llama.cpp — `:8081`, el cerebro principal de Igor:\n    Qwen3-4B-Instruct-2507 Q4_K_M sobre Vulkan.\n  - Samba — el `smbd` nativo de OpenMediaVault.\n  - El recolector — las manos deterministas: instantánea\n    corta cada 5 días y larga mensual, por temporizadores\n    systemd, en `/Igor/instantaneas`.\n\n## mx — la MSI, la mesa de Igor\n\nLa caja de trabajo de Esequiel y la residencia de Igor.\n\n- **Identidad:** hostname `mx`; MX Linux 25.3 KDE (Debian 13);\n  usuario de trabajo `hatch`.\n- **Igor:** corre como el usuario `igor`, servicio systemd\n  `igor`, con su base en `/Igor` — un disco mecánico de 1 TB\n  en ext4, montado fijo por UUID. Su API escucha en\n  `127.0.0.1:8471` y solo se llega por la tailnet.\n- **La RTX 3050** queda para cómputo (la pantalla va por la\n  gráfica integrada).\n- **Cerebro suplente:** llama.cpp con el mismo modelo,\n  previsto en `127.0.0.1:8080` — **aún no instalado**: hoy el\n  principal es el único cerebro en pie.\n\n## muse — el ayudante de fuera\n\n- **Identidad:** nodo `muse` en la tailnet (100.116.62.80).\n- Es la máquina de Muse, el ayudante externo de la casa.\n  Igor lo reconoce como interlocutor por su propia llave de\n  API, distinta de la de Esequiel, y le encarga trabajo por\n  la misma puerta: la decisión de ejecutar sigue siendo de\n  Esequiel.\n\n## Los televisores y los teléfonos\n\nLos dos TV de la casa miran a Jellyfin en la Legion. Los\nteléfonos de Esequiel y de Yolaymis son miembros de la tailnet\ny respaldan sus fotos en Immich, en la Legion.\n',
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
    print("\nHOUSE aplicada: la plantilla quedó llena.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
