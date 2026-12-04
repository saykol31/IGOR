# Instantáneas de la casa

## Qué hace
Procesa las instantáneas que el recolector deja en la Legion:
evalúa los umbrales duros, aprende los hechos, avisa las alertas
y, si el cerebro vive, le pide la interpretación.

## Qué la dispara
El ciclo de procesamiento (POST /instantaneas/procesar) y la
revisión de la casa, que lista las que están por procesar. Lo ya
procesado no se reprocesa: la marca vive en la memoria y
sobrevive al proceso (C-01).

## Qué lee y qué toca
Lee la instantánea por el brazo (SSH) y la anterior que guarda el
coordinador. Escribe hechos en la memoria («instantaneas»,
«alertas») y alertas en el difusor. No toca las máquinas.

## Qué devuelve
El informe: primero la diferencia contra la corrida anterior,
después lo que importa y por qué — con los números de la
observación, nunca inventados. Sin cerebro, el informe básico
con el resumen y las alertas.

## Cuándo calla y cuándo avisa
Avisa cada alerta que los umbrales producen; una instantánea sin
alertas no hace ruido.

## Límites y leyes que la gobiernan
Los umbrales duros (§14): volumen >90% actuar, ≥85% vigilar;
SMART FAILED actuar; sectores pendientes vigilar, y actuar si
suben entre corridas; reasignados al alza vigilar; disco a más de
50 °C vigilar; servicio caído vigilar. Primero la diferencia,
después el número.
