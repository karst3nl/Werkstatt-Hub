# Changelog

Alle nennenswerten Änderungen an Werkstatt-Hub. Format orientiert sich an
[Keep a Changelog](https://keepachangelog.com/de/1.1.0/), Versionen folgen
[Semantic Versioning](https://semver.org/lang/de/).

## [Unreleased]

### Geplant

- Benutzerverwaltung, Rollen und Admin-Anmeldung
- Gemeinsame Beitragsbasis mit Signaturen, Audit, Kommentaren und Prioritäten
- Fachmodule gemäß [Roadmap](docs/roadmap.md)

## [0.1.0] – 2026-12-11

### Hinzugefügt

- Neues Grundgerüst nach dem Vorbild von Reifenapp 2.0: `main.go` im
  Repository-Stamm, statisches `web/`, Migrationen im Root-Ordner.
- Go 1.26 mit `net/http` und `modernc.org/sqlite` ohne CGO.
- SQLite-Basis im WAL-Modus mit Fremdschlüsseln, Integritätsprüfung,
  automatischer Sicherung vor Upgrades und versionierten Migrationen.
- Gemeinsame Tabellen `users` und `audit_log`.
- Dashboard mit Modulübersicht und Systemstatus.
- JSON-Endpunkte `/api/health` und `/api/dashboard`.
- Eingebettete, lokale Oberfläche ohne externe Abhängigkeiten.
- Tests für Datenbank, Migrationen, Handler und Cache-Regeln.
- Makefile, CI-Workflow, Doku, systemd-Vorlage und Sicherheitsrichtlinie.

### Entfernt

- Der frühere Stand inklusive Git-Historie wurde auf ausdrücklichen Wunsch
  verworfen und durch dieses Grundgerüst ersetzt.
