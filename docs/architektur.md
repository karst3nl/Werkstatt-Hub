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
  ├─ internal/handlers     HTTP-Routen, Admin-API, statische Auslieferung
  ├─ internal/database     SQLite, Benutzer, Sitzungen, Migrationen, Audit
  ├─ internal/auth         Passwort-Hashing, Tokens und Sitzungskryptografie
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

### `internal/auth`

Enthält keine Datenbank- und keine HTTP-Abhängigkeiten:

- PBKDF2-SHA256 mit 600.000 Runden und zufälligem Salt
- Passwortprüfung mit konstanter Vergleichszeit
- Prüfung der Passwortlänge und UTF-8-Grenzen
- zufällige Tokens für Admin- und Namenssitzungen sowie CSRF
- SHA-256-Hash für gespeicherte Sitzungstokens
- Sitzungsarten `admin` und `name` sind getrennt; eine Namenssitzung gewährt
  keine Admin-Rechte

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

Das `Store`-Objekt bündelt Benutzerverwaltung, Passwort-Hashes, Sitzungen,
Ideen, Aufgaben, Kommentare und Audit-Log. Änderungen an Rolle, Aktivstatus oder
Passwort laufen in einer Transaktion und beenden bestehende Sitzungen. Der
letzte aktive Admin und das eigene Konto sind geschützt.

Benutzer tragen neben der Rolle eine Mitarbeiterart (`azubi`, `geselle`,
`buero`). Vorgesetzte und Admins sind immer Büro; Mitarbeiter sind Azubi oder
Geselle.

Ideen speichern ihre unveränderliche Signatur getrennt vom aktuellen
Benutzernamen. Text-, Status- und Prioritätsänderungen prüfen die Version,
schreiben das Audit-Log und beenden bei Bedarf keine Sitzungen. Kommentare sind
über `entity_type` und `entity_id` für weitere Module vorbereitet.

Aufgaben speichern Zuweisung, Fälligkeit, beide Prioritäten sowie die signierte
Abnahme. Statuswechsel, Neuzuweisung und Prioritätsänderungen laufen
transaktional, prüfen die Version und schreiben das Audit-Log. Fälligkeits-
zustände werden in der Werkstatt-Zeitzone berechnet.

### `internal/handlers`

Enthält den gemeinsamen `Handler` mit Store, Version, Datenbankpfad und
Startzeit. Öffentliche Routen liefern Health, Dashboard, Benutzerliste,
Namenssitzung und Ideen; die Admin-Routen prüfen Sitzung,
Passwortwechselpflicht und CSRF-Token. Neue Fachmodule hängen ihre Routen in
`Handler.Register` ein.

Die JSON-Antworten setzen `Cache-Control: no-store`. Fehler werden mit einem
passenden HTTP-Status und einer kurzen deutschen Meldung geliefert.

### `web/`

Statische Oberfläche ohne Framework:

- `index.html` – Dashboard
- `admin.html` – Anmeldung und Benutzerverwaltung
- `ideas.html` – Ideenboard und neue Ideen
- `idea.html` – Ideendetail, Prioritäten und Kommentare
- `tasks.html` – Aufgabenboard, Erinnerungen und neue Aufgaben
- `task.html` – Aufgabendetail, Status, Prioritäten und Kommentare
- `404.html` – eigene Fehlerseite
- `css/app.css`, `css/admin.css`, `css/ideas.css`, `css/tasks.css` – Gestaltung
- `js/app.js`, `js/admin.js`, `js/ideas.js`, `js/idea.js`, `js/tasks.js`,
  `js/task.js` – Seitenlogik
- `js/name-session.js`, `js/priorities.js` – gemeinsame Namenssitzung und
  Prioritätsanzeige
- `css/select-menu.css`, `js/select-menu.js` – eigene App-Auswahlfelder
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
002_admin_auth.sql
003_ideas.sql
004_employee_types.sql
005_tasks.sql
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
