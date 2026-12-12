# Ideenboard

Das Ideenboard sammelt Verbesserungsvorschläge aus der Werkstatt. Es ist die
erste Fachanwendung auf der gemeinsamen Beitragsbasis mit Signatur, Audit-Log,
Kommentaren und zwei Prioritäten.

**Aufruf:** `http://127.0.0.1:8080/ideas.html`

![Ideenboard mit fiktiven Testdaten](images/ideenboard.png)

## Neue Idee anlegen

1. **Neue Idee** öffnen.
2. Titel, Kategorie und Beschreibung ausfüllen.
3. Unter **Ersteller** die Person auswählen, die den Vorschlag einreicht.
4. Optional direkt die **Mitarbeiter-Priorität** setzen.
5. **Idee anlegen**.

Die Mitarbeiter-Priorität kann bereits bei der Anlage gesetzt werden. Die
Vorgesetzten-Priorität folgt auf der Detailseite durch eine berechtigte Person.

Die Priorität wird als Leiste aus fünf Schraubenschlüsseln gewählt. Beim
Darüberfahren füllen sich die Symbole als Vorschau; ein Klick übernimmt die
Stufe. Über **Noch nicht gesetzt** lässt sich die Auswahl wieder entfernen.

![Neue Idee mit Schraubenschlüssel-Priorität](images/idee-neu.png)

Die Erstellerwahl gilt nur für diesen Beitrag. Sie erzeugt keine Anmeldung und
wechselt keine bestehende Namenssitzung. Name und Zeitpunkt der Einreichung
werden serverseitig als unveränderliche Signatur gespeichert. Das Audit der
Neuanlage nennt den gewählten Ersteller.

Kategorien sind frei benennbare Pflichtfelder mit höchstens 100 Zeichen. Bereits
verwendete Kategorien werden beim Anlegen vorgeschlagen.

## Namenssitzung

Mitarbeiter und Vorgesetzte wählen oben auf der Seite unter **Name wählen** ihren
eigenen Namen. Diese Sitzung gilt für Kommentare, Bewertungen und Bearbeitungen.
Sie benötigt kein Passwort und ist keine Admin-Anmeldung.

- Die Namenssitzung kann jederzeit über **Abmelden** beendet werden.
- Admins nutzen ihre Passwortanmeldung und erhalten alle Admin-Rechte.
- Eine Namenssitzung gewährt keine Admin-Rechte, auch nicht bei einem
  ausgewählten Admin-Namen.
- Admins werden in der Namensauswahl nicht angeboten.

## Status

| Status | Bedeutung |
| --- | --- |
| **Neu** | Vorschlag ist eingereicht |
| **In Prüfung** | wird gerade besprochen |
| **Geplant** | soll umgesetzt werden |
| **Umgesetzt** | ist erledigt |
| **Abgelehnt** | wird nicht weiterverfolgt |

Den Status ändern Vorgesetzte und Admins. Mitarbeiter können ihre eigenen Ideen
bearbeiten, aber nicht den Status setzen.

## Zwei Prioritäten

Jede Idee hat zwei unabhängige Werte:

- **Mitarbeiter-Priorität**
- **Vorgesetzten-Priorität**

Beide Werte sind für alle sichtbar. Größere Zahlen bedeuten eine höhere
Priorität. Die Skala ist standardmäßig 1 bis 5 und über
`WERKSTATT_HUB_PRIORITY_MIN` und `WERKSTATT_HUB_PRIORITY_MAX` einstellbar.

Die Oberfläche zeigt immer fünf lokale Schraubenschlüssel:

- gesetzte Stufen von Grün über Gelb und Orange bis Rot
- nicht gesetzte Stufen als graue Umrisse
- den ursprünglichen Wert und die Skala als zugängliche Beschriftung

Bei einer starken Abweichung erscheint zusätzlich ein Hinweis. Die Schwelle ist
`(Max − Min) / 2 + 1`, bei der Standardskala 1–5 also mindestens drei Stufen.

### Rechte an den Prioritäten

| Aktion | Mitarbeiter | Vorgesetzter | Admin |
| --- | --- | --- | --- |
| Mitarbeiter-Priorität bei allen Ideen | ja | nein | nein |
| Mitarbeiter-Priorität bei eigenen Ideen | ja | ja | ja |
| Vorgesetzten-Priorität bei allen Ideen | nein | ja | ja |

Vorgesetzte und Admins dürfen den Mitarbeiterwert anderer Ersteller nicht
überschreiben. Ein Ersteller darf den Mitarbeiterwert der eigenen Idee immer
setzen.

## Kommentare

Jede Person mit Namens- oder Admin-Sitzung kann kommentieren. Kommentare tragen
den Namen und den Serverzeitpunkt der schreibenden Person. Sie werden nicht
nachträglich verändert.

## Bearbeiten und Versionsprüfung

- Mitarbeiter bearbeiten ihre eigenen Ideen.
- Vorgesetzte und Admins bearbeiten alle Ideen.
- Titel, Beschreibung, Kategorie, Status und Prioritäten verwenden eine
  Versionsprüfung. Ein veraltetes Formular erhält einen Konflikt und muss neu
  geladen werden.
- Unverändertes Speichern erzeugt keinen zusätzlichen Audit-Eintrag.
- Die ursprüngliche Signatur bleibt bei allen Änderungen erhalten.

## Anzeige

Das Board zeigt alle Ideen, zuletzt geänderte zuerst. Über der Liste stehen die
Anzahl der Ideen und der Button **Neue Idee**. Die API unterstützt weiterhin
Filter und andere Sortierungen; die Oberfläche nutzt derzeit die
Standardsortierung.

Auswahlfelder verwenden ein eigenes, lokal gestaltetes Menü statt des
Browser-Popups. Das native Select bleibt dabei die Datenquelle für Formular,
Tastaturbedienung und Barrierefreiheit.

## Detailseite

![Idee mit Prioritäten und Bearbeitung](images/idee.png)

Die Detailseite zeigt:

- Titel, Kategorie, Status und Signatur
- Beschreibung
- beide Prioritäten und eine mögliche starke Abweichung
- Kommentare
- Bearbeitungsformular und Prioritätsauswahl, sofern die Person berechtigt ist

## Audit und Historie

Jede tatsächliche Änderung wird zusammen mit Akteur, Zeitpunkt und
vorherigem/neuem Stand im Audit-Log gespeichert. Dazu gehören:

- Anlage der Idee
- Text-, Kategorie- und Statusänderungen
- Änderungen beider Prioritäten
- neue Kommentare

Passwörter und Sitzungstokens erscheinen nie im Audit-Log.

## Grenzen

- Noch kein Löschen oder Archivieren von Ideen
- Keine Dateianhänge oder Fotos
- Keine E-Mail- oder Push-Benachrichtigungen
- Keine zentrale Kategorienverwaltung
- Keine Abstimmung pro Nutzer; die beiden Prioritäten sind gemeinsam gepflegte
  Werte

## HTTP-Endpunkte

| Methode | Pfad | Zweck |
| --- | --- | --- |
| `GET` | `/api/ideas` | Liste; Filter und Sortierung optional |
| `POST` | `/api/ideas` | Idee mit ausgewähltem Ersteller anlegen |
| `GET` | `/api/ideas/{id}` | Detail, Kommentare und eigene Rechte |
| `PUT` | `/api/ideas/{id}` | Titel, Beschreibung, Kategorie und Status ändern |
| `PUT` | `/api/ideas/{id}/employee-priority` | Mitarbeiter-Priorität setzen oder löschen |
| `PUT` | `/api/ideas/{id}/supervisor-priority` | Vorgesetzten-Priorität setzen oder löschen |
| `POST` | `/api/ideas/{id}/comments` | Kommentar anlegen |

Details und Fehlercodes: [Betrieb und HTTP-API](betrieb-und-api.md).
