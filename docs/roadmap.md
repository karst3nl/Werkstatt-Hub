# Roadmap

Das frühere Repository wurde auf Wunsch vollständig verworfen und durch ein neues
Grundgerüst ersetzt. Die Fachmodule werden in dieser Reihenfolge neu aufgebaut.
Die fachlichen Details stehen in [AGENTS.md](../AGENTS.md).

## 0. Grundgerüst – erledigt

- Root-`main.go` mit Flags und sauberem Shutdown
- eingebettetes statisches `web/`
- SQLite mit WAL, Fremdschlüsseln, Migrationsprüfsummen und Sicherung
- gemeinsame Tabellen `users` und `audit_log`
- Dashboard, Health- und Dashboard-API
- Tests, CI, Makefile, Docs und Deploy-Vorlagen

## 1. Benutzer, Rollen und Anmeldung – erledigt

**Ziel:** Admin-Passwort, optionale Namenssitzung und Rollenprüfungen.

- ✅ Admin-Konto beim ersten Start mit einmaligem Startpasswort
- ✅ verpflichtender Passwortwechsel
- ✅ PBKDF2-SHA256 mit Salt und 600.000 Runden
- ✅ Sitzungen mit Ablaufzeit und Widerruf bei Passwort- oder Rollenwechsel
- ✅ Benutzerverwaltung nur durch vollständig angemeldete Admins
- ✅ Mitarbeiterarten Azubi, Geselle und Büro (Büro = Vorgesetzter)
- ✅ Löschen erhält historische Datensätze
- ✅ letzter aktiver Admin und eigenes Konto sind geschützt
- ✅ optionale Namenssitzung für Mitarbeiter/Vorgesetzte

**Abnahme:** Admin kann sich anmelden, Passwort wechseln, Nutzer anlegen und
deaktivieren; geschützte Routen weisen fehlende Rechte ab. ✅

Die Bedienung steht in [Benutzer und Anmeldung](benutzer-und-anmeldung.md).

## 2. Gemeinsame Beitragsbasis – erledigt

**Ziel:** Einheitliche Grundlage für alle Fachmodule.

- ✅ Signaturen mit Nutzer, Name und Serverzeit
- ✅ Audit-Log mit Akteur, Aktion, altem und neuem Stand
- ✅ Kommentare
- ✅ zwei Prioritäten mit konfigurierbarer Skala
- ✅ starke Abweichung sichtbar markieren
- ✅ Versionsprüfung gegen veraltete Formulare
- ✅ optionale Namenssitzung für Mitarbeiter und Vorgesetzte

**Abnahme:** Ein Testbeitrag kann signiert, kommentiert, priorisiert und
auditiert werden; veraltete Formulare werden abgewiesen. ✅

## 3. Ideenboard – erledigt

- ✅ Titel, Beschreibung, Kategorie und Status
- ✅ Status: Neu, In Prüfung, Geplant, Umgesetzt, Abgelehnt
- ✅ Filter und Sortierung nach beiden Prioritäten
- ✅ Erstellerwahl ohne Sitzungswechsel
- ✅ Kommentare, Prioritätsrechte und Detailseite

Bedienung: [Ideenboard](ideenboard.md).

## 4. Aufgabenboard – erledigt

- ✅ Kanban: Offen, In Arbeit, Zur Kontrolle, Erledigt
- ✅ Fälligkeit und Erinnerungen auf dem Dashboard
- ✅ Zuweisung durch Vorgesetzte/Admins
- ✅ Abnahme durch Vorgesetzte/Admins
- ✅ persönliche Ansicht „Meine Aufgaben“
- ✅ beide Prioritäten, Kommentare, Audit und Versionsprüfung

Bedienung: [Aufgabenboard](aufgabenboard.md).

## 5. Werkzeugbestand – als Nächstes

- Werkzeug mit Kategorie, Standort und Zustand
- signierte Zustandsmeldungen
- Anschaffungswünsche mit Beschaffungsstatus
- Historie pro Werkzeug

## 6. Verbrauchsmaterialien

- Stammdaten durch Admins
- exakte Mengen in Tausendsteln
- signierte Bestandsprüfungen
- Warnungszyklus mit Abhaken
- Dashboard-Warnungen

## 7. Kummerkasten

- signierte Einträge mit Kategorie und Status
- Sichtbarkeit und Rechte konfigurierbar
- Standard: sichtbar für Vorgesetzte und Admins

## 8. Werkstattwartung

- Wartungsobjekte mit Intervall und Vorwarnzeit
- Kalenderfälligkeit in der Werkstatt-Zeitzone
- unveränderliche Durchführungshistorie
- Abzeichnung durch Vorgesetzte/Admins
- Dashboard-Block für bald fällige und überfällige Objekte

## 9. Pi-Betrieb und Feinschliff

- systemd-Autostart und Umgebungsdatei
- Backup-Ablauf und Wiederherstellung
- Healthcheck und Update-Hinweise
- Browserdurchlauf auf Desktop, Tablet und Mobil
- Builds für AMD64 und ARM64
