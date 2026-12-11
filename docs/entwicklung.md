# Entwicklung

## Voraussetzungen

- Linux, macOS oder Windows mit Go **1.26 oder neuer**
- Git und ein Terminal
- Optional: Node.js 22 für `node --check` der JavaScript-Dateien
- Kein C-Compiler und kein Frontend-Build erforderlich

Die SQLite-Anbindung nutzt `modernc.org/sqlite` (reines Go). Builds funktionieren
deshalb mit `CGO_ENABLED=0` auch für ARM64.

## Lokal starten

```sh
go mod download
go run .
```

Der Server läuft auf <http://127.0.0.1:8080>. Die Datenbank wird standardmäßig
unter `../werkstatt-hub-data/werkstatt-hub.sqlite` angelegt.

Für einen eigenen Datenordner:

```sh
go run . -data-dir /tmp/werkstatt-hub-dev
```

Für das lokale Netz:

```sh
go run . -addr 0.0.0.0:8080
```

## Tests und Prüfungen

```sh
go test ./...
go test -race ./...
go vet ./...
bash scripts/check-docs.sh
for file in web/js/*.js; do node --check "$file"; done
```

Oder gebündelt:

```sh
make test
make race
make vet
make check
make build
make build-arm64
```

Tests verwenden ausschließlich `t.TempDir()`. Es werden keine Datenbanken im
Repository angelegt.

## Konventionen

- Deutsche Oberfläche, deutsche Fehlermeldungen, deutsche Dokumentation.
- Paketnamen und Code-Kommentare auf Englisch, soweit sie nicht Teil der
  Benutzeroberfläche sind.
- Fehler mit Kontext zurückgeben: `fmt.Errorf("...: %w", err)`.
- Keine externen HTTP-Aufrufe zur Laufzeit.
- Keine neuen JavaScript- oder CSS-Bibliotheken ohne ausdrückliche Freigabe.
- Änderungen am Schema nur über eine neue Migrationsdatei.

## Eine Migration hinzufügen

1. Neue Datei `migrations/NNN_kurzer_name.sql` mit der nächsten Nummer anlegen.
2. SQL so schreiben, dass es in einer Transaktion läuft.
3. `CurrentSchema` in `internal/database/database.go` auf die neue Nummer
   erhöhen.
4. Test ergänzen, der das neue Schema und die Datenhaltung prüft.
5. Bestehende Datenbanken werden beim nächsten Start gesichert und migriert.

## Eine Seite hinzufügen

1. HTML-Datei unter `web/` anlegen.
2. Gemeinsame Gestaltung aus `/css/app.css` einbinden.
3. Seitenskript unter `web/js/` anlegen und mit `defer` einbinden.
4. Daten über einen JSON-Endpunkt in `internal/handlers/` bereitstellen.
5. Route im `Handler.Register` registrieren.
6. Test für den Endpunkt und die statische Auslieferung ergänzen.

## Screenshots und Wiki

Screenshots liegen unter `docs/images/` und zeigen ausschließlich fiktive Daten
oder eine leere Datenbank. Aufnahmedaten und Befehle stehen in
[docs/screenshots.md](screenshots.md). Nach sichtbaren UI-Änderungen die Bilder
aktualisieren.

Die Dateien unter `docs/` sind die Quelle für das GitHub-Wiki. Der Abgleich läuft
lokal:

```sh
./scripts/sync-wiki.sh --dry-run   # Vorschau
./scripts/sync-wiki.sh             # lokal committen
./scripts/sync-wiki.sh --push      # veröffentlichen
```

Details und das Seiten-Mapping: [Wiki-Abgleich](wiki-sync.md). CI und Release
pushen keine Wiki-Seiten.

## Datenregeln

- Datenbanken, Backups, Logs und lokale Konfigurationen niemals committen.
- Tests und Screenshots nur mit fiktiven Namen, Fahrzeugen und Kennzeichen.
- Das Datenverzeichnis liegt außerhalb des Checkouts. `.gitignore` schützt
  zusätzlich die üblichen Pfade.

## Git

- Keine Commits oder Pushes ohne Freigabe.
- Im aktuell ausgecheckten Branch arbeiten.
- Kleine, thematische Änderungen mit klarer Nachricht.
- Vor einer Freigabe `go test ./...`, `go vet ./...` und `make check` ausführen.
