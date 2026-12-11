# Mitmachen

Werkstatt-Hub ist eine lokale Webanwendung in Go mit SQLite und Vanilla
JavaScript. Vor Änderungen bitte [AGENTS.md](AGENTS.md) lesen.

## Voraussetzungen

- Go 1.26 oder neuer
- Git und ein Terminal
- Optional: Node.js 22 für die JavaScript-Syntaxprüfung
- Kein C-Compiler nötig; SQLite läuft über `modernc.org/sqlite`

## Lokales Setup

```sh
git clone https://github.com/karst3nl/Werkstatt-Hub.git
cd Werkstatt-Hub
go mod download
go run .
```

Der Server läuft standardmäßig auf <http://127.0.0.1:8080>. Die Datenbank liegt
außerhalb des Checkouts unter `../werkstatt-hub-data/`.

## Tests und Prüfungen

```sh
go test ./...
go test -race ./...
go vet ./...
bash scripts/check-docs.sh
for file in web/js/*.js; do node --check "$file"; done
```

Alternativ über das Makefile:

```sh
make test
make race
make vet
make check
make build
make build-arm64
```

## Pull Requests

1. Im aktuell ausgecheckten Branch arbeiten; keine neuen Branches oder Merges
   ohne Zustimmung.
2. Änderung klein und nachvollziehbar halten.
3. Tests, Race-Test, Vet und Dokumentationsprüfung lokal ausführen.
4. Bei UI-Änderungen Screenshots mit fiktiven Daten ergänzen.
5. Dokumentation unter `docs/` aktualisieren, wenn sich Verhalten oder Bedienung
   ändert.
6. Keine Commits oder Pushes ohne Freigabe.

## Fiktive Daten

In Tests, Screenshots, Issues und Pull Requests ausschließlich fiktive Namen,
Fahrzeuge, Kennzeichen und Bestände verwenden. Keine echten Daten, keine
Zugangsdaten, keine Backups und keine lokalen Datenbanken einchecken.
