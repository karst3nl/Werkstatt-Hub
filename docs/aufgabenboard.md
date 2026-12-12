# Aufgabenboard

Das Aufgabenboard verteilt Werkstattaufgaben an Azubis und Gesellen, hält
Fälligkeiten im Blick und dokumentiert die Abnahme durch das Büro.

![Aufgabenboard](images/aufgabenboard.png)

## Wer darf was

| Aktion | Azubi/Geselle | Büro/Vorgesetzter | Admin |
| --- | --- | --- | --- |
| Aufgaben sehen | ✅ | ✅ | ✅ |
| Aufgabe erstellen | – | ✅ | ✅ |
| Inhalt, Fälligkeit und Zuweisung ändern | – | ✅ | ✅ |
| Eigene Aufgabe bearbeiten | ✅ | ✅ | ✅ |
| Status der eigenen Aufgabe setzen | ✅ | ✅ | ✅ |
| Mitarbeiter-Priorität setzen | ✅ eigene Aufgabe | – | – |
| Vorgesetzten-Priorität setzen | – | ✅ | ✅ |
| Aufgabe abnehmen | – | ✅ | ✅ |
| Erledigte Aufgabe wieder öffnen | – | ✅ | ✅ |
| Kommentieren | ✅ | ✅ | ✅ |

Neue Aufgaben brauchen eine aktive Vorgesetzten- oder Admin-Sitzung. Der
gewählte **Ersteller** muss ebenfalls ein aktiver Vorgesetzter oder Admin sein.
Er signiert die Aufgabe; der Audit-Akteur bleibt die tatsächlich angemeldete
Person. Zugewiesen werden kann nur an aktive Mitarbeiter (Azubi oder Geselle).

## Aufgabe anlegen

1. Oben den eigenen Namen wählen oder als Admin anmelden.
2. **Neue Aufgabe** öffnen.
3. Titel, Beschreibung und Fälligkeitsdatum eintragen.
4. **Zuweisen an** und **Ersteller** wählen.
5. Optional die Vorgesetzten-Priorität über die Schraubenschlüssel-Leiste
   setzen.
6. **Aufgabe anlegen**.

Die Aufgabe erscheint sofort in der Spalte **Offen**.

## Kanban-Status

| Status | Bedeutung |
| --- | --- |
| **Offen** | Aufgabe ist zugewiesen und noch nicht begonnen |
| **In Arbeit** | Der Mitarbeiter bearbeitet sie |
| **Zur Kontrolle** | Der Mitarbeiter meldet sie zur Abnahme |
| **Erledigt** | Eine vorgesetzte oder administrative Sitzung hat sie abgenommen |

Der Mitarbeiter setzt Offen, In Arbeit und Zur Kontrolle. **Erledigt** entsteht
nur durch **Abnehmen** einer vorgesetzten oder administrativen Sitzung. Dabei
werden Name und Serverzeitpunkt der Abnahme unveränderlich gespeichert.
Erledigte Aufgaben lassen sich durch Vorgesetzte oder Admins wieder öffnen.

## Fälligkeiten und Erinnerungen

- Jede Aufgabe hat ein Fälligkeitsdatum im Format `TT.MM.JJJJ` in der
  Oberfläche.
- **Überfällig** sind Aufgaben mit einem Datum vor heute.
- **Heute fällig** markiert das heutige Datum.
- **Bald fällig** sind Aufgaben innerhalb des konfigurierten Vorlaufs
  (Standard: 3 Tage).
- Das Dashboard zeigt offene Aufgaben und hebt Überfälligkeiten hervor. Mit
  gewähltem Namen erscheinen dort die eigenen Aufgaben als **Meine Aufgaben**.
- Die Werkstatt-Zeitzone ist über `WERKSTATT_HUB_TIMEZONE` einstellbar
  (Standard `Europe/Berlin`), der Vorlauf über
  `WERKSTATT_HUB_REMINDER_DAYS` (1 bis 30 Tage).

Es gibt keine E-Mail- oder Push-Benachrichtigungen. Erinnerungen erscheinen
ausschließlich in der App.

## Prioritäten

Wie bei Ideen gibt es zwei unabhängige Prioritäten auf derselben Skala:

- **Mitarbeiter-Priorität:** setzt der zugewiesene Mitarbeiter.
- **Vorgesetzten-Priorität:** setzt das Büro oder ein Admin.

Beide Werte sind für alle sichtbar. Eine starke Abweichung wird markiert. Jede
Änderung landet im Audit-Log.

## Kommentare und Historie

Jede Aufgabe hat signierte Kommentare mit Name und Serverzeitpunkt. Änderungen
an Titel, Beschreibung, Fälligkeit, Zuweisung, Status und Prioritäten werden im
Audit-Log mit Akteur, Zeitpunkt sowie altem und neuem Stand festgehalten.
Formulare prüfen die Versionsnummer: Wurde die Aufgabe zwischenzeitlich
geändert, muss die Seite neu geladen werden.

## Eigene Aufgaben

Mitarbeiter können über **Meine Aufgaben** auf die ihnen zugewiesenen Aufgaben
filtern. Das Dashboard zeigt zusätzlich die nächsten offenen Aufgaben.

## Schnittstelle

Die JSON-Endpunkte stehen in [Betrieb und HTTP-API](betrieb-und-api.md).
