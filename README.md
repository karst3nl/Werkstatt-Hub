# Werkstatt-Hub

**Der lokale Werkstattalltag. Auf einem Rechner. Ohne Cloud.**

Werkstatt-Hub bündelt Ideen, Aufgaben, Werkzeug, Verbrauchsmaterial und Wartung
in einer Web-App für Kfz-Werkstätten. Die Anwendung läuft als einzelner
Go-Prozess mit SQLite im lokalen Werkstattnetz – auf einem normalen Linux-Rechner
oder einem Raspberry Pi.

> **Stand 0.1.0:** Das Grundgerüst steht. Dashboard, Gesundheitsschnittstelle,
> SQLite-Basis und die Projektstruktur sind umgesetzt. Die Fachmodule werden
> jetzt Schritt für Schritt neu aufgebaut.

## Schnellstart

Voraussetzung: **Go 1.26 oder neuer**. Für das erste Laden der Abhängigkeiten
wird Internet benötigt. Die fertige Anwendung läuft offline.

```sh
git clone https://github.com/karst3nl/Werkstatt-Hub.git
cd Werkstatt-Hub
go mod download
go run .
```

Öffnen: **http://127.0.0.1:8080**

Standardmäßig liegen Datenbank und Laufzeitdaten **außerhalb des Checkouts**
unter `../werkstatt-hub-data/`. Beim ersten Start wird das Verzeichnis angelegt
und die Datenbank migriert.

## Startoptionen

| Flag | Umgebung | Standard | Bedeutung |
| --- | --- | --- | --- |
| `-addr` | `WERKSTATT_HUB_ADDR` | `127.0.0.1:8080` | Listenadresse; für das Werkstattnetz z. B. `0.0.0.0:8080` |
| `-data-dir` | `WERKSTATT_HUB_DATA_DIR` | `../werkstatt-hub-data` | Datenverzeichnis für SQLite und lokale Dateien |
| `-migrate-only` | – | `false` | Migrationen anwenden und ohne HTTP-Server beenden |
| `-version` | – | – | Build-Version ausgeben und beenden |

Beispiel für das Werkstattnetz:

```sh
go run . -addr 0.0.0.0:8080 -data-dir ~/werkstatt-hub-data
```

## Was bereits funktioniert

- **Dashboard** mit Modulübersicht, Systemstatus und lokalem Health-Check.
- **JSON-API** unter `/api/health` und `/api/dashboard`.
- **SQLite-Basis** mit WAL-Modus, Fremdschlüsseln und versionierten Migrationen
  aus `migrations/`; vor einem Upgrade einer bestehenden Datei wird automatisch
  eine Sicherung angelegt.
- **Gemeinsame Basis** mit `users` und `audit_log` für die kommenden Module.
- **Statisches Frontend** unter `web/` ohne Build-Schritt, ohne CDN und ohne
  externe Schriftarten oder Bibliotheken.
- **Tests** für Datenbank, Migrationen, HTTP-Routen und statische Auslieferung.
- **CI** für Tests, Vet, JavaScript-Syntax und AMD64-/ARM64-Builds.

## Projektstruktur

```text
main.go              Start, Flags, HTTP-Routen, Einbetten der Webdateien
startup.go           Datenverzeichnis und lokale Betriebspfade
static_cache.go      Cache-Regeln für CSS, JavaScript und HTML
internal/database/   SQLite öffnen, PRAGMAs, Migrationen, Sicherungen
internal/handlers/   JSON-API und statische Auslieferung
internal/system/     Datenverzeichnis, Umgebungsvariablen, Betriebsstatus
migrations/          Versionierte SQL-Migrationen und embed.go
web/                 HTML, CSS, JavaScript und Favicon
docs/                Architektur, Entwicklung, Betrieb und Roadmap
deploy/              systemd- und Umgebungsvorlagen
scripts/             Prüfskripte für Dokumentation und lokalen Start
```

## Architektur

**Go + SQLite + statisches HTML/CSS/JavaScript.** Ein einzelnes Binary enthält
den HTTP-Server, die Webdateien und alle Migrationen. SQLite benötigt keinen
eigenen Datenbankdienst. Der reine Go-Treiber `modernc.org/sqlite` erlaubt
Builds für Raspberry Pi ohne C-Toolchain und ohne CGO.

Das Frontend wird ohne Framework und ohne Build-Schritt ausgeliefert. Jede Seite
ist eine eigene HTML-Datei; gemeinsame Logik liegt unter `web/js/`, Gestaltung
unter `web/css/`. Der Server liefert Daten über JSON-Endpunkte, die Oberfläche
rendert sie im Browser.

Alle Daten bleiben auf dem Gerät. Es gibt keine externen Dienste, CDNs,
Telemetrie oder Benachrichtigungsdienste.

## Entwicklung

```sh
make test          # go test ./...
make race          # go test -race ./...
make vet           # go vet ./...
make check         # Vet, Doku-Links und JavaScript-Syntax
make build         # bin/werkstatt-hub (AMD64)
make build-arm64   # bin/werkstatt-hub-linux-arm64 (ARM64)
```

Ohne Makefile:

```sh
go test ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -o bin/werkstatt-hub .
```

Tests verwenden ausschließlich temporäre Verzeichnisse. Datenbanken, Backups,
Logs und lokale Konfiguration dürfen nicht versioniert werden; `.gitignore`
schützt die üblichen Pfade.

## Dokumentation

| Dokument | Inhalt |
| --- | --- |
| [Dokumentationsübersicht](docs/README.md) | Einstieg in alle Anleitungen |
| [Architektur](docs/architektur.md) | Aufbau, Datenbank, Migrationen und Frontend |
| [Entwicklung](docs/entwicklung.md) | Lokales Setup, Tests und Arbeitsweise |
| [Betrieb und HTTP-API](docs/betrieb-und-api.md) | Start, Datenverzeichnis, Endpunkte und Migrationen |
| [Roadmap](docs/roadmap.md) | Reihenfolge der Module und offene Punkte |

## Roadmap

1. **Grundgerüst** – erledigt.
2. Benutzerverwaltung, Rollen und Admin-Anmeldung.
3. Gemeinsame Beitragsbasis mit Signaturen, Audit, Kommentaren und Prioritäten.
4. Ideenboard.
5. Aufgabenboard mit Erinnerungen und Abnahme.
6. Werkzeugbestand, Meldungen und Anschaffungen.
7. Verbrauchsmaterialien mit Bestandswarnungen.
8. Kummerkasten.
9. Werkstattwartung.
10. Pi-Deployment, Backups und Feinschliff.

Die fachlichen Regeln und der vollständige Anforderungsumfang stehen in
[AGENTS.md](AGENTS.md).

## Lizenz

[MIT-Lizenz](LICENSE) – kommerzielle Nutzung, Änderung und Weitergabe erlaubt.
