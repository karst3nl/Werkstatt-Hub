# Changelog

Alle nennenswerten Änderungen an Werkstatt-Hub. Format orientiert sich an
[Keep a Changelog](https://keepachangelog.com/de/1.1.0/), Versionen folgen
[Semantic Versioning](https://semver.org/lang/de/).

## [Unreleased]

### Hinzugefügt

- **Mitarbeiterarten:** Benutzer tragen zusätzlich zu ihrer Rolle die Art
  **Azubi**, **Geselle** oder **Büro**. Büro-Mitarbeiter entsprechen der Rolle
  Vorgesetzter und verwalten Aufgaben sowie die Vorgesetzten-Priorität.
  Migration 004 ergänzt bestehende Benutzer (Admins und Vorgesetzte werden zu
  Büro, Mitarbeiter zu Geselle).
- **Aufgabenboard:** Aufgaben mit Titel, Beschreibung, Fälligkeit, Zuweisung,
  beiden Prioritäten, Kommentaren und Kanban-Status (Offen, In Arbeit, Zur
  Kontrolle, Erledigt). Vorgesetzte und Admins erstellen, bearbeiten und
  übernehmen Aufgaben; Mitarbeiter bearbeiten ihre eigenen Aufgaben und setzen
  die Mitarbeiter-Priorität. Migration 005 legt die Aufgabentabelle an.
- **Erinnerungen:** Dashboard und Aufgabenboard markieren überfällige, heute
  fällige und bald fällige Aufgaben. Vorlauf und Werkstatt-Zeitzone sind über
  Umgebungsvariablen einstellbar.
- **Abnahme:** Erledigt wird eine Aufgabe erst durch eine signierte Abnahme
  einer vorgesetzten oder administrativen Sitzung. Erledigte Aufgaben lassen
  sich wieder öffnen; alle Änderungen landen im Audit-Log.
- **Aufgabendetailseite** mit Statusaktionen, Prioritätsleisten, Kommentaren,
  Bearbeitungsformular und Versionsprüfung.
- Dokumentation für [Aufgabenboard](docs/aufgabenboard.md) und erweiterte
  Benutzerarten.

### Geplant

- Werkzeugbestand, Verbrauchsmaterialien, Kummerkasten und Werkstattwartung
- Weitere Fachmodule gemäß [Roadmap](docs/roadmap.md)

## [0.2.1] – 2026-12-12

### Geändert

- Startseite als Übersichts-Dashboard neu aufgebaut: Kennzahlen, Bereiche,
  letzte Ideen und Systemstatus auf einen Blick. Die Hero-Fläche und die
  große Dashboard-Überschrift entfallen.
- Modulnavigation als Buttonleiste in die Taskleiste verlagert; der
  Breadcrumb-Pfad entfällt.
- Mitarbeiter-Priorität kann direkt beim Anlegen einer Idee gewählt werden.
  Die Auswahl ist eine Leiste aus fünf Schraubenschlüsseln mit Hover-Vorschau
  und Klick-Auswahl; die Detailseite nutzt dieselbe Leiste.
- Filterleiste im Ideenboard entfernt. Das Board zeigt alle Ideen nach letzter
  Änderung; die API unterstützt Filter und andere Sortierungen weiterhin.
- Auswahlfelder auf Ideenboard, Ideendetail und Administration verwenden ein
  eigenes App-Menü statt des Browser-Popups. Das native Select bleibt die
  Datenquelle für Formular, Tastatur und Barrierefreiheit.
- Projektlizenz von MIT auf die GNU Affero General Public License v3.0
  geändert. Drittkomponenten behalten ihre jeweiligen Lizenzen.

## [0.2.0] – 2026-12-11

### Geändert

- Standard-Datenverzeichnis ist jetzt `~/werkstatt-hub-data` statt eines
  relativen Pfads neben dem Checkout.
- README und Direktstart führen zuerst den Ein-Befehl-Teststart und die
  Pi-Installation; die Quellcode-Variante folgt danach.
- Taskleiste zeigt den aktuellen Ort als Breadcrumb-Pfad. Redundante
  Seitenbeschreibungen im Dashboard- und Admin-Inhalt entfallen.

### Hinzugefügt

- **Benutzerverwaltung und Admin-Anmeldung:** Admin-Konto mit einmaligem
  Startpasswort, Pflicht-Passwortwechsel, PBKDF2-SHA256, Sitzungen mit
  Ablaufzeit, CSRF-Schutz und geschützte Benutzerverwaltung mit Rollen,
  Deaktivierung, Löschung und Schutz des letzten aktiven Admins.
- **Gemeinsame Beitragsbasis und Ideenboard:** optionale Namenssitzung für
  Mitarbeiter und Vorgesetzte, unveränderliche Signaturen, Audit-Log,
  Kommentare, zwei Prioritäten mit fünf Schraubenschlüsseln, starke
  Abweichung, Filter, Sortierung und Versionsprüfung.
- Ideen können mit ausdrücklich gewähltem Ersteller ohne Sitzung angelegt
  werden. Statusänderungen bleiben Vorgesetzten und Admins vorbehalten;
  Mitarbeiter bearbeiten eigene Ideen und setzen die Mitarbeiter-Priorität.
- Admin-Oberfläche unter `/admin` mit Login, Passwortwechsel, Benutzerliste,
  Anlage, Bearbeitung und Löschung.
- Migration 002 mit Passwortfeldern, Sitzungstabelle und
  case-insensitiver Namenseindeutigkeit.
- Migration 003 mit Ideen, Kommentaren und Sitzungsart für Admin- und
  Namenssitzungen.
- Tests für Passwort-Hashing, Bootstrap, Benutzerregeln, Sitzungsablauf,
  Migration, Login, CSRF, Admin-API, Ideenrechte, Prioritäten, Kommentare,
  Filter und Versionskonflikte.
- `scripts/test-werkstatt-hub.sh` lädt das aktuelle Release und startet eine
  löschbare Testumgebung.
- `scripts/install-werkstatt-hub.sh` installiert Werkstatt-Hub als
  systemd-Dienst inklusive Dienstbenutzer, Datenordner und Healthcheck.
- [Lokaler Test ohne GitHub](docs/lokal-testen.md) mit Schritt-für-Schritt-
  Anleitung, `--reset`, `--offline` und eigenem Datenordner.

## [0.1.1] – 2026-12-11

### Geändert

- README im Stil von Reifenapp 2.0 mit Badges, Screenshot, Status, Schnellstart,
  Projektstruktur und Dokumentationstabelle.
- Dashboard zeigt Module und Systemstatus sofort an, bevor die API antwortet.
- Dokumentation um Direktstart, Raspberry Pi, Screenshots und Wiki-Abgleich
  erweitert.
- `scripts/check-docs.sh` prüft zusätzlich das Wiki-Mapping.

### Hinzugefügt

- GitHub-Issue-Vorlagen, Pull-Request-Vorlage und Dependabot.
- Release-Workflow für Tags `v*` mit AMD64-/ARM64-Binaries und Prüfsummen.
- Screenshots unter `docs/images/`.
- Wiki-Quelldateien, Seiten-Mapping und `scripts/sync-wiki.sh`.
- Hinweise zu Drittkomponenten in `THIRD_PARTY_NOTICES.md`.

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
