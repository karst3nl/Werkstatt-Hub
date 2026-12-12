# AGENTS.md – Werkstatt-Hub

Repo: https://github.com/karst3nl/Werkstatt-Hub

## 1. Ziel

Web-App für eine Kfz-Werkstatt. Sie bündelt:

1. **Ideenboard / Vorschläge** zum Arbeitsablauf
2. **Werkzeugverwaltung** (Zustand, Defekte, Neuanschaffungen)
3. **Kummerkasten**
4. **Aufgabenboard** mit Erinnerungen und Abnahme
5. **Verbrauchsmaterialien** mit Bestandsprüfung und Startseiten-Warnung
6. **Werkstattwartung** mit regelmäßigen Intervallen, Fälligkeiten und Historie

Nutzer: Mitarbeiter, Azubis und Vorgesetzte. Sprache der Oberfläche: **Deutsch**.

## 2. Arbeitsregeln (Git)

- `main` enthält immer eine lauffähige Version. Keine Commits oder Pushes ohne
  ausdrückliche Freigabe durch den Nutzer.
- Im aktuell ausgecheckten Branch arbeiten. Keine neuen Branches oder Merges
  ohne Zustimmung.
- Kleine, thematisch saubere Commits mit klaren Nachrichten.
- `README.md`, `CHANGELOG.md` und diese `AGENTS.md` bei Änderungen pflegen.
- Dokumentation unter `docs/` pflegen. Sie ist die Quelle für das GitHub-Wiki;
  Abgleich über `scripts/sync-wiki.sh`.
- Screenshots unter `docs/images/` nur mit fiktiven Daten oder leerer
  Testdatenbank erstellen und bei sichtbaren UI-Änderungen aktualisieren.
- **Keine Daten im Repo:** Datenbanken, Uploads, Backups, Logs und geheime
  Konfigurationen gehören in `.gitignore`. Beispielkonfiguration nur als
  `*.example.*`.
- Datenbankschema ausschließlich über versionierte Migrationen ändern.
- Tests für Kernlogik: Rechte, Prioritäten, Audit-Log, Bestandswarnungen,
  Kalenderfälligkeiten und Migrationen.

## 3. Technische Rahmenbedingungen

- Läuft auf einem **Raspberry Pi** im **lokalen Werkstattnetz**. Kein
  Internetzugriff im Betrieb, kein Zugriff von außen.
- **Daten verlassen das Gerät nicht.** Keine externen Dienste, CDNs,
  Telemetrie, externen Fonts oder JavaScript-Abhängigkeiten.
- Datenbank: **SQLite** im WAL-Modus, versionierte SQL-Migrationen,
  Fremdschlüssel und transaktionale Vorgänge.
- Backend: **Go ≥ 1.26** mit `net/http`, ohne Web-Framework.
- SQLite-Treiber: **`modernc.org/sqlite`** (reines Go). Builds mit
  `CGO_ENABLED=0` für AMD64 und ARM64.
- Einstieg im Repository-Stamm: `main.go`. Fachpakete unter `internal/`,
  Migrationen unter `migrations/`, statisches Frontend unter `web/`.
- Frontend: eingebettete HTML-, CSS- und JavaScript-Dateien, **kein
  Build-Schritt** und kein SPA-Framework. Daten kommen über JSON-Endpunkte.
- Ressourcenschonend für den Pi, Start als systemd-Service.
- Oberfläche: mobil-, tablet- und desktoptauglich, große Bedienelemente,
  Tastatur- und ARIA-Unterstützung.
- Größe: etwa **12 Nutzer** plus **1 Admin-Zugang**.

## 4. Rollen und Anmeldung

- Rollen: **Mitarbeiter** (inkl. Azubis), **Vorgesetzter**, **Admin**.
- **Mitarbeiterarten:** Jeder Benutzer trägt zusätzlich die Art **Azubi**,
  **Geselle** oder **Büro**. Büro-Mitarbeiter entsprechen der Rolle
  Vorgesetzter und entscheiden über Prioritäten und Aufgaben. Vorgesetzte und
  Admins sind immer Büro; Mitarbeiter sind Azubi oder Geselle. Die Art wird in
  der Benutzerverwaltung angezeigt und gepflegt.
- **Startseite ohne Anmeldung:** Die App öffnet direkt das Dashboard.
  Ideenboard, Aufgabenboard, Werkzeugbestand, Zustandsmeldungen,
  Anschaffungswünsche, deren Detailansichten und Kommentare sind im
  Werkstattnetz ohne Namenssitzung lesbar.
- **Erstellerwahl pro neuem Beitrag:** Beim Erstellen einer Idee, Werkzeugmeldung
  oder eines Anschaffungswunsches wird ein aktiver Ersteller ausdrücklich
  gewählt. Die Auswahl gilt nur für diesen Beitrag, erzeugt keine Sitzung und
  wechselt keine vorhandene Sitzung. Sie bestimmt Autor, Signatur und
  Audit-Akteur der Neuanlage.
- **Aufgabenzuweisung:** Neue Aufgaben benötigen eine aktive Vorgesetzten- oder
  Admin-Sitzung. Der gewählte Ersteller muss ebenfalls ein aktiver Vorgesetzter
  oder Admin sein. Er signiert den Eintrag; Audit-Akteur bleibt der tatsächliche
  Sitzungsnutzer.
- **Werkzeugbestand:** Neue Werkzeuge benötigen eine aktive Vorgesetzten- oder
  Admin-Sitzung und einen aktiven Vorgesetzten/Admin als Ersteller. Bestand,
  offizieller Zustand und Beschaffungsstatus werden nur von Vorgesetzten/Admins
  gepflegt.
- **Werkstattwartung:** Objekte und Historien sind ohne Sitzung lesbar.
  Durchführungen werden mit ausdrücklich gewähltem aktivem Ersteller erfasst.
  Abzeichnen benötigt eine Vorgesetzten-/Admin-Sitzung; Objektverwaltung und
  globale Vorwarnzeit benötigen eine vollständig angemeldete Admin-Sitzung.
- **Verbrauchsmaterialien:** Übersicht, Bestandsprüfungen und Warnungshistorie
  sind ohne Sitzung lesbar. Prüfungen benötigen eine ausdrückliche
  Erstellerwahl. Materialstammdaten und Mindestbestand verwalten nur
  vollständig angemeldete Admins. Bestellwarnungen hakt ausschließlich eine
  Vorgesetzten-/Admin-Sitzung signiert ab.
- **Admin-Zugang mit Passwort:** Beim ersten Serverstart wird das Konto „Admin“
  automatisch angelegt und ein zufälliges Startpasswort einmalig in der lokalen
  Serverkonsole ausgegeben. Vor geschützten Aktionen muss ein neues Passwort
  festgelegt werden. Es gibt kein universelles Passwort im Repository.
- **Optionale Namenssitzung:** Mitarbeiter und Vorgesetzte wählen zum
  Kommentieren, Bewerten und Bearbeiten den eigenen Namen aus einer Liste, ohne
  Passwort. Umsetzung: Ideenboard (`werkstatt_hub_name`). Admins benötigen eine
  Passwortanmeldung. Eine Namensauswahl oder Erstellerwahl gewährt keine
  Admin-Rechte.
- Den Auth-Teil so kapseln, dass später PIN oder Passwort ergänzt werden kann,
  ohne den Rest umzubauen.
- Nutzer dürfen ausschließlich von einem vollständig angemeldeten Admin erstellt,
  geändert, deaktiviert und gelöscht werden. Der letzte aktive Admin kann weder
  gelöscht noch deaktiviert oder heruntergestuft werden. Gelöschte Nutzer
  verschwinden aus aktuellen Listen; historische IDs, Signaturen und
  Audit-Verweise bleiben erhalten.

## 5. Gemeinsame Basis aller Einträge

Jeder Eintrag (Idee, Werkzeugmeldung, Kummerkasten, Aufgabe,
Verbrauchsmaterial-Prüfung) hat:

- Autor, Erstellzeitpunkt, Status und Kommentare
- **Signatur:** Name und Zeitpunkt des Absenders, serverseitig aus dem gewählten
  Nutzer erzeugt, nicht manuell änderbar
- **Audit-Log:** jede Änderung (Status, Priorität, Text) mit Wer und Wann;
  nichts wird still überschrieben
- **Zwei Prioritäten**, siehe Abschnitt 6

Keine Anonymität, auch nicht im Kummerkasten (erste Version).

Werkstattwartung nutzt eigene Wartungsobjekte und unveränderliche
Durchführungseinträge mit Signatur und Audit. Kommentare und die beiden
Prioritäten werden dafür zunächst nicht eingeführt; maßgeblich sind Intervall,
Kalenderfälligkeit und Befund.

## 6. Prioritätssystem

- `prio_mitarbeiter`: vom Ersteller bzw. Mitarbeitern auf einer Skala gesetzt.
- `prio_vorgesetzter`: unabhängig davon von Vorgesetzten gesetzt, gleiche Skala.
- **Beide Prioritäten sind für alle Nutzergruppen sichtbar.**
- Skala standardmäßig 1 bis 5, konfigurierbar; beide Seiten verwenden dieselbe
  Skala.
- Sortierung und Filter nach beiden Prioritäten. Eine starke Abweichung zwischen
  beiden Werten wird sichtbar markiert.
- Jede Prioritätsänderung wird im Audit-Log protokolliert.
- Darstellung mit fünf lokalen SVG-Schraubenschlüsseln: gesetzte Stufen von
  Grün über Gelb/Orange bis Rot, übrige Symbole grau umrandet. Andere Skalen
  werden nur für die Anzeige auf fünf Stufen abgebildet; gespeicherte Werte
  bleiben unverändert.

## 7. Module

### 7.1 Ideenboard

Titel, Beschreibung, Kategorie, Status (Neu, In Prüfung, Geplant, Umgesetzt,
Abgelehnt), Kommentare, beide Prioritäten.

### 7.2 Werkzeugverwaltung

Fokus auf **Zustand und Neuanschaffung**, nicht auf Ausleihe.

- Werkzeug: Name, Kategorie, Standort, Zustand (OK, Verschleißt, Defekt,
  Ersetzt).
- Meldung, zum Beispiel „Schraubenschlüssel ist kaputt“, mit Signatur.
- Anschaffungswunsch mit Status (Gewünscht, Genehmigt, Bestellt, Geliefert)
  und beiden Prioritäten.
- Historie pro Werkzeug.
- Später optional: Etikettendruck mit QR-Code.

### 7.3 Kummerkasten

Eintrag mit Titel, Text, Kategorie, Status, signiert. Sichtbarkeit und Rechte als
konfigurierbare Einstellung vorbereiten (Standard: sichtbar für Vorgesetzte und
Admin).

### 7.4 Aufgabenboard

- Aufgaben pro Mitarbeiter bzw. Azubi, zugewiesen von Vorgesetzten.
- Kanban-Status: Offen, In Arbeit, Zur Kontrolle, Erledigt.
- Fälligkeitsdatum und **Erinnerungen** auf dem Dashboard und in der eigenen
  Aufgabenansicht (überfällig, heute fällig, bald fällig). Keine E-Mail- oder
  Push-Benachrichtigungen in der ersten Version.
- Abnahme durch Vorgesetzte oder Admins.

### 7.5 Verbrauchsmaterialien

- Material: Name, Einheit, aktueller Bestand, **Mindestbestand**, Lagerort.
- **Bestandsprüfung:** Der tatsächlich gezählte Bestand wird signiert mit
  Serverzeitpunkt erfasst. Korrekturen erfolgen durch neue Prüfungen; alte
  Messwerte werden nicht überschrieben.
- Fällt der Bestand auf oder unter den Mindestbestand, erscheint auf dem
  Dashboard eine Warnung („Scheibenklar sollte bestellt werden“).
- Die Warnung muss von einem Vorgesetzten oder Admin signiert **abgehakt**
  werden. Erst dann verschwindet sie. Sinkt der Bestand später erneut unter das
  Minimum, entsteht ein neuer Warnungszyklus.
- Stammdaten sind Admins vorbehalten; die Einheit bleibt nach der Anlage
  unveränderlich.
- Mengen von 0 bis 999999999,999 werden exakt in Tausendsteln gespeichert.
  Komma oder Punkt ist als Eingabe zulässig.
- Höchstens eine offene Warnung je Material. Eine Auffüllung beendet keine
  offene Warnung automatisch. Deaktivierung erhält Historie und Warnungen,
  sperrt neue Prüfungen und entfernt das Material aus den Dashboard-Warnungen.
- Optional vorbereiten: wiederkehrende Prüfintervalle als Aufgabe.

### 7.6 Werkstattwartung

- Admins pflegen Wartungsobjekte mit Name, Kategorie, Standort,
  Beschreibung/Hinweisen, Intervall und Vorwarnzeit; Objekte werden deaktiviert
  statt gelöscht.
- Intervalle in Tagen, Wochen, Monaten oder Jahren. Die nächste Fälligkeit folgt
  dem neuesten Datum aus Startwert und Durchführungen plus aktuellem Intervall.
  Monats-/Jahreswechsel begrenzen ungültige Tage auf das Monatsende;
  Tagesgrenzen folgen der Werkstatt-Zeitzone.
- Globale Vorwarnzeit zunächst sieben Kalendertage, vom Admin einstellbar.
  Leere Objektvorwarnzeit übernimmt den globalen Wert; eigener Wert 0–365 Tage.
  Heute gilt als bald fällig, ab dem Folgetag als überfällig.
- Durchführung mit ausdrücklich gewähltem aktivem Nutzer, Datum bis einschließlich
  heute, optionaler Notiz und Befund. Rückwirkende Nachträge bleiben erhalten
  und drehen neuere Termine nicht zurück. Der Startwert bleibt unveränderlich.
- Vorgesetzte/Admins können Durchführungseinträge einmalig signiert abzeichnen.
  Historie und Abzeichnungen sind unveränderlich, auch bei
  Nutzerumbenennung/-löschung und Objektdeaktivierung.
- Öffentliche Übersicht/Details mit Filtern und deutschen Datumswerten;
  Wartungsblock und hervorgehobene Überfälligkeiten oben im Dashboard.
- Keine automatische Aufgabenanlage, Foto-Anzeige, Benachrichtigungen oder
  externen Dienste in dieser Stufe.

## 8. Startseite (Dashboard)

- Offene Materialwarnungen ganz oben, mit Abhaken-Funktion für Vorgesetzte.
- Wartungsblock mit Anzahl bald fälliger und überfälliger aktiver Objekte;
  überfällige Wartungen hervorheben.
- Meine Aufgaben und Erinnerungen.
- Neueste und höchstpriorisierte Einträge pro Bereich.
- Auf breiten Bildschirmen übersichtlich nebeneinander, auf schmalen Geräten in
  derselben Reihenfolge untereinander.

## 9. Admin-Bereich

- Benutzerverwaltung ausschließlich durch vollständig angemeldete Admins
  (anlegen, ändern, deaktivieren, löschen, Rollen setzen).
- Stammdaten: Kategorien, Prioritätsskala, Materialien, Mindestbestände.
- **Grundstein für Foto-Uploads:** Datenmodell, Speicherort und Upload-Mechanik
  vorbereiten, aber in der Oberfläche der ersten Version noch nicht ausspielen.
  Uploads liegen lokal auf dem Pi, außerhalb des Repos.

## 10. Datenschutz und Daten

- Alle Daten bleiben auf dem Pi.
- Nie Daten oder Backups ins Repo pushen.
- Regelmäßige Sicherung der SQLite-Datei vorsehen (Ziel konfigurierbar, lokal
  oder NAS im Werkstattnetz).
- In Tests, Screenshots und Fehlerberichten nur fiktive Daten verwenden.

## 11. Umsetzungsstand

- **0.1.0 – Grundgerüst:** Root-`main.go`, statisches `web/`, `internal/database`
  mit Migrationen und Sicherung, `internal/handlers` mit Health- und
  Dashboard-API, `internal/system`, eingebettete Assets, Tests, CI, Makefile,
  Docs, Deploy-Vorlagen.
- **0.1.1 – Repo-Politur:** README im Reifenapp-Stil mit Badges und Screenshots,
  GitHub-Issue-/PR-Vorlagen, Dependabot, Release-Workflow, Wiki-Abgleich,
  Screenshot-Doku und Hinweise zu Drittkomponenten. Das Dashboard rendert die
  Modulübersicht sofort und aktualisiert sie anschließend über die API.
- **0.2.0 – Administration und Ideenboard:** Admin-Anmeldung und
  Benutzerverwaltung, optionale Namenssitzung, gemeinsame Beitragsbasis mit
  Signaturen, Audit, Kommentaren und zwei Prioritäten sowie das Ideenboard mit
  Filtern, Detailseite, Rechten und Versionsprüfung. Migrationen 002 und 003.
- **0.2.1 – AGPLv3:** Projektlizenz von MIT auf die GNU Affero General Public
  License v3.0 geändert. Die Lizenzen der Drittkomponenten bleiben unverändert.
- **Setup-Vereinfachung:** `scripts/test-local.sh` baut und startet direkt aus
  dem lokalen Checkout, `scripts/test-werkstatt-hub.sh` startet eine löschbare
  Testumgebung aus dem Release und `scripts/install-werkstatt-hub.sh`
  installiert den systemd-Dienst. Der Standard-Datenordner liegt unter
  `~/werkstatt-hub-data`.
- **Benutzerverwaltung und Admin-Anmeldung umgesetzt:** Admin-Konto mit
  einmaligem Startpasswort, Pflicht-Passwortwechsel, PBKDF2-SHA256, signierte
  Sitzungen mit Ablaufzeit, CSRF-Schutz und geschützte Benutzerverwaltung mit
  Rollen, Deaktivierung, Löschung und Schutz des letzten aktiven Admins.
  Migration 002 ergänzt Passwortfelder und die Sitzungstabelle.
- **Gemeinsame Beitragsbasis und Ideenboard umgesetzt:** unveränderliche
  Signaturen, Audit-Log, Kommentare, zwei Prioritäten mit fünf
  Schraubenschlüsseln, starke Abweichung, Filter, Sortierung,
  Versionsprüfung und vollständige Ideen-Detailseite.
- **Optionale Namenssitzung umgesetzt:** Mitarbeiter und Vorgesetzte wählen auf
  dem Ideenboard ihren Namen ohne Passwort. Die Sitzung gilt für Kommentare,
  Bewertungen und Bearbeitungen, gewährt aber keine Admin-Rechte.
- **Neuaufbau:** Das frühere Repository wurde auf Wunsch vollständig verworfen.
  Die noch offenen Fachmodule (Werkzeug, Material, Kummerkasten, Wartung) sind
  **nicht** implementiert; sie werden in der Reihenfolge aus
  `docs/roadmap.md` neu aufgebaut.
- **Mitarbeiterarten umgesetzt:** Migration 004 ergänzt `employee_type` mit
  Azubi, Geselle und Büro. Die Benutzerverwaltung zeigt und pflegt die Art;
  bestehende Vorgesetzte/Admins wurden zu Büro, Mitarbeiter zu Geselle.
- **Aufgabenboard umgesetzt:** Migration 005 legt Aufgaben mit Zuweisung,
  Fälligkeit, beiden Prioritäten, Kanban-Status, signierter Abnahme und
  Versionsprüfung an. Vorgesetzte/Admins erstellen und übernehmen; Mitarbeiter
  bearbeiten ihre eigenen Aufgaben. Dashboard und Aufgabenboard zeigen
  überfällige, heute und bald fällige Aufgaben. Kommentare und Audit sind
  angebunden.
- Nächster Schritt: **Werkzeugbestand**.

## 12. Erweiterbarkeit

Jedes Modul wird ein eigenes Paket unter `internal/` mit eigenem Datenmodell,
nutzt aber gemeinsam Benutzer-, Prioritäts-, Audit- und Kommentarlogik. Neue
Bereiche sollen ohne Umbau des Kerns ergänzbar sein.

## 13. Bewusst noch nicht in Version 1

PIN oder Passwort für Mitarbeiter und Vorgesetzte (Admin-Passwörter sind
vorgesehen), Benachrichtigungen per Mail oder Push, Foto-Anzeige in der
Oberfläche, Anonymität, Zugriff von außen, Ausleihsystem für Werkzeuge.
