# Plantilla de página del libro de la casa

*Esta plantilla NO vive en `knowledge/`: el indexador mete todo
.md de esa carpeta en el índice, y una plantilla con huecos se
recuperaría como si fuera conocimiento. Vive fuera del libro y
se usa al escribir cada página.*

```
# <nombre del script>

## Qué hace
## Qué la dispara (y qué frase o evento la llama)
## Qué lee y qué toca (archivos, máquinas, permisos)
## Qué devuelve
## Cuándo calla y cuándo avisa
## Límites y leyes que la gobiernan
```

Reglas de la página:

- Sale del código real y de las pruebas que pasaron, nunca de
  memoria de nadie.
- Corta a propósito: es para que un motor nuevo opere la casa
  el primer día. Lo que no quepa en una página, sobra o va a
  otra página.
- Los umbrales y las claves se escriben con su número exacto.
- Si el script cambia, su página cambia en el mismo commit.
