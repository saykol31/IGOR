# Los servicios, por instantánea: el sellado del grupo docker

## Qué hace
El pulso de los servicios de la Legion ya no lo toma
el brazo por SSH. Lo toma el **recolector en la propia
Legion, como root**, cada minuto: corre la sonda
compuesta de solo lectura (unidades systemd,
contenedores y su salud, sondas HTTP locales,
actualizaciones de apt) y deja su salida cruda en
`/Igor/instantaneas/servicios-vigente.json`. El brazo
solo lee ese archivo y lo interpreta — la misma
interpretación de siempre, otra fuente.

## Por qué se selló
Hasta el 2026-12-05, la cuenta SSH del brazo estaba
en el grupo `docker` para poder correr la sonda. La
revisión de esa noche lo nombró sin rebaja: el grupo
docker equivale a **root en todo el anfitrión** — con
el socket se monta el disco de la Legion en un
contenedor —, y la cuenta no estaba «limitada a leer
servicios»: era una puerta de root pagando unas
consultas de lectura. El documento de instalación lo
tenía por «residual aceptado»; el fallo de Esequiel
fue sellarlo, y por la vía del recolector, no por
sondas individuales con sudoers: para qué mantener
una superficie de privilegios que la arquitectura
puede evitar por completo, si la Legion ya se mira a
sí misma y el brazo ya sabe leer archivos.

## Las piezas
- **La sonda** (`remote.SondaServicios`): el mismo
  comando compuesto de siempre, palabra por palabra;
  lo que cambió es quién lo ejecuta y dónde.
- **El modo servicios del recolector**
  (`recolector -servicios`): corre la sonda local y
  escribe la instantánea vigente — un solo archivo,
  pisado en cada corrida, con su fecha y su máquina.
  Su temporizador (`igor-recolector-servicios.timer`)
  lo dispara cada minuto, como servicio de root.
- **La lectura del brazo** (`ServiciosRemotos`): lee
  la instantánea vigente y la interpreta. La cuenta
  `igor` queda con `_ssh` y nada más: leer archivos y
  lanzar el recolector.

## La frescura, declarada
El pulso es tan fresco como la última corrida de la
sonda — un minuto en el peor caso. Si la instantánea
falta, o su fecha pasa de **diez minutos**, el brazo
no sirve un pulso rancio como si fuera vivo: declara
los diez servicios **desconocidos**, con el motivo y
la edad a la vista (R-6: el hueco se registra, nunca
se disfraza). Una sonda muerta se nota en el tablero,
no se esconde.

## Límites y leyes que la gobiernan
La cuenta del brazo sigue teniendo su llave y su
jaula (la huella fijada, el `os.Root`): lo que perdió
es el privilegio que no necesitaba. El principio es
el de mínimo privilegio de la casa: ninguna cuenta
carga más poder del que su trabajo pide, y el trabajo
de leer un pulso no pide root — lo pide la sonda, y
la sonda vive donde vive root, en la propia máquina,
sin salir por SSH.

> 2026-12-15 (campo, despliegue del recolector): el parte del recolector nace 640 con el grupo del directorio de salida (igor en la Legion), no con grupo root — el recolector corre como root y el 640 de familia 1 dejaba al brazo igor@omv fuera, con /salud todo desconocido. Y la sonda etiqueta las unidades UNIDAD|docker|/UNIDAD|smbd|: un recolector viejo que manda «active» pelado deja docker y samba desconocidos en el Igor nuevo.
