# HOUSE.md — PLANTILLA

La infraestructura que conoce: máquinas y servicios de la casa.

(Se instala en /Igor/memory/HOUSE.md; la copia viva solo la escribe el sistema de memoria.)

## La ley de los nombres

Las máquinas se reconocen por su identidad — su nombre en la
tailnet y la huella de su llave SSH —, nunca por una IP escrita
en el código. La IP es solo el último-visto: si cambia, el
nombre manda. Nada de la casa se expone a la red abierta: a
todo se llega por la tailnet (dominio `tail7e6858.ts.net`).

La red local es 192.168.1.0/24, con el gateway de AT&T en
192.168.1.254.

## omv — la Legion, el servidor

La caja de los servicios y de las manos de Igor: ahí corren el
cerebro principal y el recolector.

- **Identidad:** hostname `omv`; nombre tailnet
  `omv.tail7e6858.ts.net`; OpenMediaVault 8.7.1 sobre Debian.
- **SSH:** huella ED25519 de su llave —
  `SHA256:A3Eo95Vl22PdpnFidobWbl9U+kwIP7Sd9P+w/wiM9Xw`
  (verificada el 2026-12-01 en la propia máquina). Sin esa
  huella no hay SSH: es la que Igor comprueba antes de
  conectar (`IGOR_SSH_HUELLA`).
- **Último-visto:** LAN 192.168.1.72 (fija), Tailscale
  100.107.192.57.
- **Discos:** SN7100 de 1 TB (sistema y datos) y el G-DRIVE
  (WD40EMRX de 4 TB: fotos y media). Sin batería: trabaja
  siempre enchufada, con Wake-on-LAN activado.
- **Servicios:**
  - Jellyfin — `:8096` (las películas y los animados de la
    familia).
  - poste — `:8080` y `:8443`, el correo de penabarro.com.
  - Immich — `:2283`, el respaldo de fotos de los teléfonos.
  - llama.cpp — `:8081`, el cerebro principal de Igor:
    Qwen3-4B-Instruct-2507 Q4_K_M sobre Vulkan.
  - Samba — el `smbd` nativo de OpenMediaVault.
  - El recolector — las manos deterministas: instantánea
    corta cada 5 días y larga mensual, por temporizadores
    systemd, en `/Igor/instantaneas`.

## mx — la MSI, la mesa de Igor

La caja de trabajo de Esequiel y la residencia de Igor.

- **Identidad:** hostname `mx`; MX Linux 25.3 KDE (Debian 13);
  usuario de trabajo `hatch`.
- **Igor:** corre como el usuario `igor`, servicio systemd
  `igor`, con su base en `/Igor` — un disco mecánico de 1 TB
  en ext4, montado fijo por UUID. Su API escucha en
  `127.0.0.1:8471` y solo se llega por la tailnet.
- **La RTX 3050** queda para cómputo (la pantalla va por la
  gráfica integrada).
- **Cerebro suplente:** llama.cpp con el mismo modelo,
  previsto en `127.0.0.1:8080` — **aún no instalado**: hoy el
  principal es el único cerebro en pie.

## muse — el ayudante de fuera

- **Identidad:** nodo `muse` en la tailnet (100.116.62.80).
- Es la máquina de Muse, el ayudante externo de la casa.
  Igor lo reconoce como interlocutor por su propia llave de
  API, distinta de la de Esequiel, y le encarga trabajo por
  la misma puerta: la decisión de ejecutar sigue siendo de
  Esequiel.

## Los televisores y los teléfonos

Los dos TV de la casa miran a Jellyfin en la Legion. Los
teléfonos de Esequiel y de Yolaymis son miembros de la tailnet
y respaldan sus fotos en Immich, en la Legion.

## La ley de los nombres

Las máquinas se reconocen por su identidad — su nombre en la
tailnet y la huella de su llave SSH —, nunca por una IP escrita
en el código. La IP es solo el último-visto: si cambia, el
nombre manda. Nada de la casa se expone a la red abierta: a
todo se llega por la tailnet (dominio `tail7e6858.ts.net`).

La red local es 192.168.1.0/24, con el gateway de AT&T en
192.168.1.254.

## omv — la Legion, el servidor

La caja de los servicios y de las manos de Igor: ahí corren el
cerebro principal y el recolector.

- **Identidad:** hostname `omv`; nombre tailnet
  `omv.tail7e6858.ts.net`; OpenMediaVault 8.7.1 sobre Debian.
- **SSH:** huella ED25519 de su llave —
  `SHA256:A3Eo95Vl22PdpnFidobWbl9U+kwIP7Sd9P+w/wiM9Xw`
  (verificada el 2026-12-01 en la propia máquina). Sin esa
  huella no hay SSH: es la que Igor comprueba antes de
  conectar (`IGOR_SSH_HUELLA`).
- **Último-visto:** LAN 192.168.1.72 (fija), Tailscale
  100.107.192.57.
- **Discos:** SN7100 de 1 TB (sistema y datos) y el G-DRIVE
  (WD40EMRX de 4 TB: fotos y media). Sin batería: trabaja
  siempre enchufada, con Wake-on-LAN activado.
- **Servicios:**
  - Jellyfin — `:8096` (las películas y los animados de la
    familia).
  - poste — `:8080` y `:8443`, el correo de penabarro.com.
  - Immich — `:2283`, el respaldo de fotos de los teléfonos.
  - llama.cpp — `:8081`, el cerebro principal de Igor:
    Qwen3-4B-Instruct-2507 Q4_K_M sobre Vulkan.
  - Samba — el `smbd` nativo de OpenMediaVault.
  - El recolector — las manos deterministas: instantánea
    corta cada 5 días y larga mensual, por temporizadores
    systemd, en `/Igor/instantaneas`.

## mx — la MSI, la mesa de Igor

La caja de trabajo de Esequiel y la residencia de Igor.

- **Identidad:** hostname `mx`; MX Linux 25.3 KDE (Debian 13);
  usuario de trabajo `hatch`.
- **Igor:** corre como el usuario `igor`, servicio systemd
  `igor`, con su base en `/Igor` — un disco mecánico de 1 TB
  en ext4, montado fijo por UUID. Su API escucha en
  `127.0.0.1:8471` y solo se llega por la tailnet.
- **La RTX 3050** queda para cómputo (la pantalla va por la
  gráfica integrada).
- **Cerebro suplente:** llama.cpp con el mismo modelo,
  previsto en `127.0.0.1:8080` — **aún no instalado**: hoy el
  principal es el único cerebro en pie.

## muse — el ayudante de fuera

- **Identidad:** nodo `muse` en la tailnet (100.116.62.80).
- Es la máquina de Muse, el ayudante externo de la casa.
  Igor lo reconoce como interlocutor por su propia llave de
  API, distinta de la de Esequiel, y le encarga trabajo por
  la misma puerta: la decisión de ejecutar sigue siendo de
  Esequiel.

## Los televisores y los teléfonos

Los dos TV de la casa miran a Jellyfin en la Legion. Los
teléfonos de Esequiel y de Yolaymis son miembros de la tailnet
y respaldan sus fotos en Immich, en la Legion.
