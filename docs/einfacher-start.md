# Direktstart ohne systemd

Zum Ausprobieren, Entwickeln oder für einen kleinen Rechner ohne festen Dienst.

Für den komplett lokalen Weg aus dem Projektordner ohne GitHub-Release:
[Lokaler Test ohne GitHub](lokal-testen.md).

## Ein Befehl

Für Linux und Raspberry Pi mit `curl`:

```sh
curl -fsSL https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/test-werkstatt-hub.sh | bash
```

Das Skript erkennt die Architektur, lädt das neueste Release nach
`./werkstatt-hub-test` und startet den Server auf
<http://127.0.0.1:8080>. Der Ordner enthält Programm und Daten und kann danach
komplett gelöscht werden.

Wer das Skript vorher prüfen möchte:

```sh
curl --fail --location \
  https://raw.githubusercontent.com/karst3nl/Werkstatt-Hub/main/scripts/test-werkstatt-hub.sh \
  --output test-werkstatt-hub.sh
chmod +x test-werkstatt-hub.sh
./test-werkstatt-hub.sh
```

Weitere Optionen:

```sh
./test-werkstatt-hub.sh --update        # neuestes Release laden
./test-werkstatt-hub.sh --reset         # Testordner löschen
./test-werkstatt-hub.sh --dir /pfad     # anderer Testordner
./test-werkstatt-hub.sh -- --addr 0.0.0.0:8080
```

## Release-Binary manuell

```sh
curl --fail --location \
  https://github.com/karst3nl/Werkstatt-Hub/releases/latest/download/werkstatt-hub-linux-amd64 \
  --output werkstatt-hub
chmod +x werkstatt-hub
./werkstatt-hub
```

Für einen Raspberry Pi die Datei `werkstatt-hub-linux-arm64` verwenden.

## Aus dem Quellcode

Voraussetzung: Go 1.26 oder neuer.

```sh
git clone https://github.com/karst3nl/Werkstatt-Hub.git
cd Werkstatt-Hub
go mod download
go run .
```

Der Server läuft auf <http://127.0.0.1:8080>. Die Datenbank wird beim ersten
Start angelegt. Das zufällige Admin-Startpasswort steht einmalig im Terminal;
die Administration liegt unter <http://127.0.0.1:8080/admin>.

## Lokales Testskript aus dem Quellcode

```sh
./scripts/test-local.sh
```

Das Skript baut die Anwendung nach `bin/werkstatt-hub` und startet sie mit einem
löschbaren Testdatenordner unter `${TMPDIR:-/tmp}/werkstatt-hub-test`.

## Datenordner

Ohne Angabe verwendet die Anwendung `~/werkstatt-hub-data`. Ein anderer Ordner
lässt sich direkt mitgeben:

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
