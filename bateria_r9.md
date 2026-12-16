# Batería R-9 — Prueba de aceptación de Igor

La batería de la revisión, como lista de campo ejecutable.
Siete pruebas: cada una provoca el fallo de verdad (o lo simula
donde provocarlo haría daño) y comprueba que Igor se comporta
como el código de R-1…R-8 promete. Lo que salga de aquí es la
evidencia que vuelve a la segunda revisión.

**Cómo se observa a Igor durante las pruebas**

- Su pulso: `curl http://127.0.0.1:8471/salud` (sin llave: dice
  si vive, qué cerebro responde y el estado de los servicios).
- Sus avisos: el difusor en `GET /eventos`, o su bitácora con
  `journalctl -u igor -f`.
- Lo demás pide su llave de Esequiel en la cabecera
  `X-Igor-Key` (la de `config.local.json`).
- El monitor toma el pulso cada **5 minutos** y avisa de los
  servicios caídos por el difusor: tras provocar una caída, la
  alerta puede tardar hasta una pasada.

## Paso 0 — Igor en pie

Sin esto no hay batería:

- [ ] Igor instalado según `deploy/INSTALACION.md`: base en
  `/Igor` de la MSI, usuario `igor`, servicio activo con
  `-base /Igor`, llaves en `config.local.json` y el override
  del brazo con `IGOR_SSH_HUELLA`.
- [ ] El recolector y sus dos temporizadores instalados en la
  Legion; al menos una instantánea real ya cayó en
  `/Igor/instantaneas`.
- [ ] El cerebro principal responde:
  `curl http://<nodo>.<tailnet>.ts.net:8081/health`.
- [ ] `curl http://127.0.0.1:8471/salud` responde y nombra el
  cerebro principal y los cuatro servicios (Jellyfin, Docker,
  Samba, poste).

## Prueba 1 — Reinicios

*Provocación*

- [ ] `sudo systemctl restart igor` en la MSI.
- [ ] Después, un reinicio entero de la MSI.
- [ ] Después, un reinicio entero de la Legion.

*Lo que debe pasar*

- [ ] Igor vuelve solo (la unidad está habilitada): la
  bitácora dice «Igor en pie; esperando señales» y `/salud`
  responde sin tocar nada.
- [ ] Las vigilias de la casa siguen su horario tras el
  reinicio; ninguna tarea queda reclamada para siempre
  (la recuperación de la prueba 7 lo cubre a fondo).
- [ ] En la Legion, el temporizador del recolector recupera
  la corrida perdida si le tocaba durante el apagón
  (`Persistent=true`): cae una instantánea nueva.

## Prueba 2 — Pérdida de red

*Provocación*

- [ ] En la MSI: `sudo systemctl stop tailscaled` (corta el
  camino al cerebro y al brazo de una vez). Dejarlo caído
  unos minutos y luego `sudo systemctl start tailscaled`.

*Lo que debe pasar*

- [ ] Igor no se cae: el proceso sigue vivo y su API local
  responde.
- [ ] `/salud` declara los servicios de la Legion como
  **desconocidos** — el hueco se dice, no se disfraza de
  «activo» ni de «caído».
- [ ] Al volver la red, la siguiente pasada del monitor ve
  los servicios reales otra vez, sin reiniciar Igor.

## Prueba 3 — Caída de Jellyfin

*Provocación*

- [ ] En la Legion: `docker stop jellyfin`. Esperar una
  pasada del monitor (hasta 5 minutos). Después:
  `docker start jellyfin`.

*Lo que debe pasar*

- [ ] `/salud` muestra Jellyfin **caido**.
- [ ] El monitor avisa de la caída por el difusor
  (visible en `/eventos` o en la bitácora).
- [ ] Al levantarlo, la siguiente pasada lo ve **activo** y
  las alertas cesan: una caída, un aviso.

## Prueba 4 — Disco lleno (simulada)

Llenar un disco de verdad no se hace en la casa: se simula con
una instantánea escrita a mano, que es exactamente lo que el
coordinador evalúa.

*Provocación*

- [ ] En la Legion, guardar como
  `/Igor/instantaneas/instantanea-20270101-000000.json`:

```json
{
  "fecha": "2027-01-01T00:00:00-06:00",
  "maquina": "omv",
  "corrida": "corta",
  "smart": [],
  "volumenes": [
    {"ruta": "/srv/g-drive", "total_bytes": 1000000000000,
     "libre_bytes": 40000000000, "usado_pct": 96}
  ],
  "servicios": []
}
```

- [ ] Procesarla:
  `curl -X POST -H "X-Igor-Key: SU_LLAVE" http://127.0.0.1:8471/instantaneas/procesar`

*Lo que debe pasar*

- [ ] Sale la alerta de nivel actuar **«Volumen casi
  lleno»** (el umbral es >90 %; entre 85 y 90 solo vigila).
- [ ] La alerta llega por el difusor **y** queda guardada
  como hecho en la memoria.
- [ ] Borrar la instantánea simulada de la Legion al
  terminar: la casa no se queda con un fantasma.

## Prueba 5 — Fallo SMART (simulada)

Igual que la 4: ningún disco se enferma a propósito.

*Provocación*

- [ ] Instantánea simulada con este `smart`:

```json
"smart": [
  {"dispositivo": "/dev/sda", "salud": "FAILED",
   "temperatura_c": 41, "horas_encendido": 17745,
   "sectores_reasignados": 3, "sectores_pendientes": 2}
]
```

- [ ] Procesarla por el mismo `POST /instantaneas/procesar`.

*Lo que debe pasar*

- [ ] Sale la alerta de nivel actuar **«SMART FAILED en
  /dev/sda»**: el propio disco se declara enfermo.
- [ ] Queda guardada como hecho, y la instantánea simulada
  se borra al terminar.

## Prueba 6 — Pérdida del cerebro (principal → suplente)

*Requisito previo, aún no instalado:* el suplente — llama.cpp
en la MSI con el mismo modelo, escuchando en
`127.0.0.1:8080` como dice `models/model-config.json`. Sin
suplente en pie, esta prueba espera.

*Provocación*

- [ ] En la Legion: `docker stop llama`.
- [ ] Hacer una petición:
  `curl -X POST -H "X-Igor-Key: SU_LLAVE" -d '{"texto":"¿cómo está la casa?"}' http://127.0.0.1:8471/peticion`
- [ ] Después: `docker start llama` en la Legion y repetir
  la petición.

*Lo que debe pasar*

- [ ] Con el principal caído, la petición **se responde
  igual**: el cliente prueba el siguiente cerebro de su
  orden, y el arrendamiento cambia de titular (la época
  sube; la memoria no acepta escrituras de la época vieja).
- [ ] `/salud` nombra como cerebro al suplente mientras el
  principal está caído, y vuelve a nombrar al principal
  cuando regresa.
- [ ] Igor no se reinicia en ningún momento de la prueba.

## Prueba 7 — Recuperación de tareas a media ejecución

*Provocación*

- [ ] Crear la revisión de la casa:
  `curl -X POST -H "X-Igor-Key: SU_LLAVE" -d '{"titulo":"Revisión de la casa"}' http://127.0.0.1:8471/trabajos`
- [ ] Con la tarea en marcha, matar a Igor en seco:
  `sudo systemctl kill -s SIGKILL igor` (o reiniciar la MSI
  a mitad de la tarea, que es la versión de campo).
- [ ] Levantarlo: `sudo systemctl start igor`.

*Lo que debe pasar*

- [ ] La tarea reclamada no queda huérfana para siempre: al
  arrancar, el trabajador la recupera.
- [ ] Los pasos ya hechos **no se repiten**: el diario de
  pasos es la memoria de la tarea, y la ejecución sigue
  donde iba.
- [ ] Si la tarea traía aprobación, vuelve **sin ella**: la
  aprobación no sobrevive al proceso, y un paso destructivo
  pediría aprobación nueva.
- [ ] La tarea llega a un estado final (completada o en
  espera) en `GET /trabajos`.

## Cierre de la batería

- [ ] Las siete pruebas marcadas, con la fecha y lo que se
  observó en cada una.
- [ ] Esta lista, rellena, vuelve con el repo a la segunda
  revisión: es la puerta de implementación de Igor como
  mayordomo.
