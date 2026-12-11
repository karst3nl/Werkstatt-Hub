# Architektur

## Überblick

Werkstatt-Hub ist ein einzelner Go-Prozess. Er liefert statische Dateien aus
`web/` aus und bietet JSON-Endpunkte für die Oberfläche. Alle Webdateien und
SQL-Migrationen werden in das Binary eingebettet. Zur Laufzeit werden nur die
SQLite-Datei und lokale Betriebsdateien benötigt.

```text
Browser
  │  HTML/CSS/JS von web/
  │  JSON von /api/*
  ▼
net/http (main.go)
  ├─ internal/handlers     HTTP-Routen, JSON, statische Auslieferung
  ├─ internal/database     SQLite öffnen, Migrationen, Sicherungen
  ├─ internal/system       Datenverzeichnis, Umgebung, Betriebspfade
  └─ migrations/*.sql      versioniertes Schema
        │
        ▼
     SQLite (WAL) im Datenverzeichnis
```

## Einstiegspunkt

`main.go` liest die Flags, ermittelt das Datenverzeichnis, öffnet die Datenbank,
registriert die Routen und startet den HTTP-Server. Bei `SIGINT` oder `SIGTERM`
werden laufende Anfragen mit einem Zeitlimit abgeschlossen.

Die Webdateien werden über `//go:embed web` eingebettet. Der Unterbaum wird mit
`fs.Sub` auf `web/` reduziert und an `handlers.StaticSite` übergeben.

## Schichten

### `internal/system`

Kennt keine Datenbank und keine HTTP-Routen. Verantwortlich für das
Datenverzeichnis: Flag, Umgebungsvariable oder Standardwert, Pfadprüfung und
Anlegen mit restriktiven Rechten.

### `internal/database`

Öffnet SQLite mit:

- `foreign_keys=on`
- `journal_mode=WAL`
- `synchronous=NORMAL`
- `busy_timeout=5000`
- `_txlock=immediate`

Während der Migration bleibt der Verbindungspool auf eine Verbindung begrenzt,
damit PRAGMAs und Transaktion dieselbe Verbindung nutzen. Danach sind vier
Verbindungen erlaubt.

`OpenWithMigration` prüft die vorhandene Schemaversion, legt bei einem Upgrade
eine Sicherung per `VACUUM INTO` an und wendet fehlende Migrationen in einer
Transaktion an. Jede Migration wird mit Version, Dateiname und SHA-256-Prüfsumme
in `schema_migrations` festgehalten. Eine veränderte Migration oder eine Lücke
in der Historie führt zu einem Startfehler statt zu stillen Änderungen.

### `internal/handlers`

Enthält den gemeinsamen `Handler` mit Datenbank, Version, Datenbankpfad und
Startzeit. Neue Fachmodule hängen ihre Routen in `Handler.Register` ein oder
bekommen einen eigenen Handler, der denselben Mux ergänzt.

Die JSON-Antworten setzen `Cache-Control: no-store`. Fehler werden mit einem
passenden HTTP-Status und einer kurzen deutschen Meldung geliefert.

### `web/`

Statische Oberfläche ohne Framework:

- `index.html` – Dashboard
- `404.html` – eigene Fehlerseite
- `css/app.css` – gemeinsame Gestaltung
- `js/app.js` – Dashboard-Logik
- `favicon.svg`

Neue Seiten erhalten eine eigene HTML-Datei, binden `/css/app.css` und ihre
eigenen Skripte ein und werden direkt über ihren Pfad aufgerufen. Es gibt keinen
SPA-Fallback: Unbekannte Pfade liefern die 404-Seite.

## Migrationen

Migrationen liegen im Root-Ordner `migrations/` und werden über
`migrations/embed.go` eingebettet. Der Dateiname beginnt mit einer lückenlosen
Nummer:

```text
001_initial.sql
002_users_auth.sql
003_ideas.sql
```

Regeln:

- Bestehende Migrationen niemals ändern. Immer eine neue Datei anlegen.
- Jede Datei muss für sich in einer Transaktion laufen können.
- Fremdschlüssel werden am Ende der Migration geprüft.
- `internal/database/database.go` erhöht `CurrentSchema`, sobald eine neue
  Migration hinzukommt.

## Frontend-Entscheidungen

- **Kein Build-Schritt:** Dateien werden so ausgeliefert, wie sie im Repository
  liegen.
- **Keine externen Ressourcen:** Systemschriften, lokale SVGs und eigenes CSS.
- **Progressive Verbesserung:** Inhalte stehen in HTML; JavaScript ergänzt
  Daten und Interaktion.
- **Große Bedienelemente:** mindestens 44 Pixel hohe Schaltflächen, sichtbare
  Fokuszustände, Unterstützung für `prefers-reduced-motion`.
- **Deutsche Oberfläche:** Alle sichtbaren Texte und Fehlermeldungen sind
  deutsch.

## Erweiterung um ein Modul

Ein Modul soll ohne Umbau des Kerns ergänzbar sein:

1. Eigenes Paket unter `internal/<modul>/` für Modelle und Regeln.
2. Datenbankzugriffe entweder im Modulpaket oder in `internal/database/`.
3. HTTP-Routen in `internal/handlers/<modul>.go` registrieren.
4. Neue Seiten unter `web/` und Skripte unter `web/js/`.
5. Migration im Root-Ordner `migrations/` ergänzen und `CurrentSchema` erhöhen.
6. Tests für Rechte, Statusregeln, Audit und Migration.
