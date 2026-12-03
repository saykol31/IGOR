#!/usr/bin/env python3
# Parche T-04: la guía de instalación aprende la otra mitad
# de la ceremonia SSH — la llave DEL PROPIO Igor.
#
# INSTALACION.md documentaba el destino, la huella y el
# known_hosts (la identidad del servidor), pero no cómo el
# servidor llega a aceptar a Igor: generar su llave, dónde
# vive y con qué permisos, instalar la pública en el
# destino, declararla en la unidad (IGOR_SSH_LLAVE) y
# probar la conexión COMO el usuario del servicio. Sin esa
# mitad, una instalación fresca tenía identidad de host y
# ninguna autenticación de cliente.
#
# Solo documentación, escrita en forma general: quien clone
# el repo entiende el proceso entero sin conocer esta casa.
#
# Uso: python3 parche_t04_guia_llave.py [raiz]
# Base: b51d6cd (B-05).
import sys
from pathlib import Path

RAIZ = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent

PARES = {
    "deploy/INSTALACION.md": [
        (
            """Sembrar no es confiar: la línea es solo el transporte de una
llave pública. Antes de cada conexión, Igor calcula la huella
de esa llave y la compara con `IGOR_SSH_HUELLA`; si no casa, no
hay SSH. El nombre con el que se escanea debe ser el mismo que
va tras la `@` en `IGOR_SSH_DESTINO`.""",
            """Sembrar no es confiar: la línea es solo el transporte de una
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

La prueba se hace COMO el usuario del servicio, con las
mismas opciones estrictas que Igor usa al conectar (su
propio known_hosts, sin preguntas):

    sudo -u igor ssh -i /Igor/data/clave_igor -o IdentitiesOnly=yes -o UserKnownHostsFile=/Igor/data/known_hosts -o StrictHostKeyChecking=yes USUARIO@omv hostname

Si devuelve el nombre del destino sin pedir contraseña ni
preguntar por la llave del anfitrión, la ceremonia está
completa: destino, huella, known_hosts y llave casan.""",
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
print("\nParche aplicado. Es documentación: léela de vuelta y commitea.")
