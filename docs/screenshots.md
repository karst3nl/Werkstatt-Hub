# Screenshots

Die Bilder unter [`docs/images/`](images/) zeigen ausschließlich die lokale
Oberfläche mit einer frisch angelegten Datenbank und fiktiven Beispieldaten.
Es sind keine echten Kunden-, Fahrzeug- oder Zugangsdaten enthalten.

## Aufnahmestand

- App-Version: **Arbeitsstand nach v0.2.1**
- Desktop: **1440 × 1214**
- Mobil: **500 × 1014** (schmalste WebDriver-Breite)
- Firefox im Headless-Modus, reduzierte Bewegung aktiviert

## Motive

| Datei | Zustand |
| --- | --- |
| `startseite.png` | Dashboard mit Kennzahlen, Bereichen, letzten Ideen, offenen Aufgaben und Systemstatus |
| `startseite-mobil.png` | Dashboard auf schmalem Bildschirm |
| `admin-login.png` | Admin-Anmeldung ohne aktive Sitzung |
| `ideenboard.png` | Ideenboard mit Namenssitzung und zwei Ideen |
| `idee-neu.png` | Neue Idee mit Schraubenschlüssel-Priorität und Hover-Vorschau |
| `idee.png` | Ideendetail mit Prioritäten und Bearbeitungsformular |
| `aufgabenboard.png` | Aufgabenboard mit offenen, laufenden, zur Kontrolle und erledigten Aufgaben |
| `aufgabe.png` | Aufgabendetail mit Prioritäten, Abnahme und Kommentar |

## Reproduktion

1. Server mit einem frischen Testdatenordner starten:

   ```sh
   go build -trimpath -ldflags "-X main.version=v0.3.0-dev" -o /tmp/werkstatt-hub-shot .
   /tmp/werkstatt-hub-shot -addr 127.0.0.1:18081 -data-dir /tmp/werkstatt-hub-shot-data
   ```

2. Firefox headless aufnehmen:

   ```sh
   mkdir -p /tmp/werkstatt-hub-ff /tmp/werkstatt-hub-ff-mobil
   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff \
     --window-size=1440,1300 \
     --screenshot docs/images/startseite.png \
     http://127.0.0.1:18081/
   ```

3. Mobile Ansicht:

   ```sh
   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-mobil \
     --window-size=390,1100 \
     --screenshot docs/images/startseite-mobil.png \
     http://127.0.0.1:18081/
   ```

4. Admin-Anmeldung:

   ```sh
   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-admin \
     --window-size=1440,1000 \
     --screenshot docs/images/admin-login.png \
     http://127.0.0.1:18081/admin.html
   ```

5. Ideenboard und Detailseite:

   Zuerst über die API fiktive Benutzer `Max` und `Meister`, zwei Ideen,
   Prioritäten und Kommentare anlegen. Danach die Namenssitzung im Browser
   wählen und aufnehmen:

   ```sh
   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-ideas \
     --window-size=1440,1300 \
     --screenshot docs/images/ideenboard.png \
     http://127.0.0.1:18081/ideas.html

   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-idea \
     --window-size=1440,1300 \
     --screenshot docs/images/idee.png \
     "http://127.0.0.1:18081/idea.html?id=1"
   ```

   Die Screenshots mit asynchron geladenen Inhalten werden mit einem
   Headless-WebDriver nach kurzer Wartezeit aufgenommen, damit Karten,
   Prioritäten und Kommentare vollständig sichtbar sind.

6. Aufgabenboard und Aufgabendetail:

   Zuerst als Vorgesetzter mehrere fiktive Aufgaben anlegen und in die
   Status **Offen**, **In Arbeit**, **Zur Kontrolle** und **Erledigt** bringen.
   Danach die Namenssitzung im Browser wählen und aufnehmen:

   ```sh
   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-tasks \
     --window-size=1440,1300 \
     --screenshot docs/images/aufgabenboard.png \
     http://127.0.0.1:18081/tasks.html

   firefox --headless --no-remote \
     --profile /tmp/werkstatt-hub-ff-task \
     --window-size=1440,1300 \
     --screenshot docs/images/aufgabe.png \
     "http://127.0.0.1:18081/task.html?id=1"
   ```

7. Alt-Texte in README und Wiki prüfen.

Die Bilder sollen pro Datei unter etwa 300 KB bleiben. Bei sichtbaren
UI-Änderungen werden sie gemeinsam mit der Dokumentation aktualisiert.
