# Direktstart ohne systemd

Zum Ausprobieren, Entwickeln oder für einen kleinen Rechner ohne festen Dienst.

## Voraussetzungen

- Linux mit Go 1.26 oder neuer, **oder** ein passendes Release-Binary
- Ein beschreibbarer Ordner für die Datenbank
- Optional: `curl` für den Health-Check

## Variante 1: Aus dem Quellcode

```sh
git clone https://github.com/karst3nl/Werkstatt-Hub.git
cd Werkstatt-Hub
go mod download
go run .
```

Der Server läuft auf <http://127.0.0.1:8080>. Die Datenbank wird beim ersten
Start angelegt.

## Variante 2: Release-Binary

```sh
curl --fail --location \
  https://github.com/karst3nl/Werkstatt-Hub/releases/latest/download/werkstatt-hub-linux-amd64 \
  --output werkstatt-hub
chmod +x werkstatt-hub
./werkstatt-hub
```

Für einen Raspberry Pi die Datei `werkstatt-hub-linux-arm64` verwenden.

## Variante 3: Lokales Testskript

```sh
./scripts/test-local.sh
```

Das Skript baut die Anwendung nach `bin/werkstatt-hub` und startet sie mit einem
löschbaren Testdatenordner unter `${TMPDIR:-/tmp}/werkstatt-hub-test`.

## Eigener Datenordner

```sh
./werkstatt-hub -data-dir ~/werkstatt-hub-data
```

Oder über die Umgebungsvariable:

```sh
WERKSTATT_HUB_DATA_DIR=~/werkstatt-hub-data ./werkstatt-hub
```

Das Verzeichnis wird mit restriktiven Rechten angelegt. Es enthält
`werkstatt-hub.sqlite` sowie bei laufendem Betrieb die SQLite-WAL-Dateien.

## Im lokalen Netz

```sh
./werkstatt-hub -addr 0.0.0.0:8080 -data-dir ~/werkstatt-hub-data
```

Die App ist dann unter `http://<IP-des-Rechners>:8080` erreichbar. Nur in einem
vertrauenswürdigen Werkstattnetz verwenden; kein Portforwarding und keine
öffentliche Erreichbarkeit.

## Beenden und neu starten

Mit `Strg+C` beenden. Beim nächsten Start wird dieselbe Datenbank geöffnet.
Vor einem Update die Anwendung stoppen und den Datenordner sichern.

## Health prüfen

```sh
curl -fsS http://127.0.0.1:8080/api/health
```

Nächster Schritt für den Dauerbetrieb: [Raspberry Pi und systemd](raspberry-pi.md).
