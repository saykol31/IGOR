# Instalación de Igor en la Legion

Igor se construye en la MSI y se sirve en la Legion.

1. En la MSI: `go build -o bin/igor ./cmd/igor`
2. En la Legion se instala además el recolector (`go build -o bin/recolector ./cmd/recolector`),
   con su temporizador: corrida corta cada 5 días, corrida larga mensual.
3. Las plantillas de `memory/` se copian a `/Igor/memory/` en el disco de Igor.
4. Copiar a la Legion: el binario (`bin/igor`), `config.json`, `models/model-config.json`,
   el adaptador (`models/adapters/`) y el libro de la casa (`knowledge/`).
5. El disco de Igor se monta como `/Igor` en la Legion; ahí viven la base de datos,
   el modelo base y los respaldos.
6. Instalar la unidad: `sudo cp deploy/igor.service /etc/systemd/system/`
   y `sudo systemctl enable --now igor`.
7. La API escucha solo en local: al teléfono se llega por el túnel WireGuard,
   nunca expuesta a la red abierta.
