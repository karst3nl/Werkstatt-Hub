# Screenshots

Die Bilder unter [`docs/images/`](images/) zeigen ausschließlich die lokale
Oberfläche mit einer leeren, frisch angelegten Datenbank. Es sind keine echten
Kunden-, Fahrzeug- oder Zugangsdaten enthalten.

## Aufnahmestand

- App-Version: **v0.2.1**
- Desktop: **1440 × 1300**
- Mobil: **390 × 1100**
- Firefox im Headless-Modus, reduzierte Bewegung aktiviert

## Motive

| Datei | Zustand |
| --- | --- |
| `startseite.png` | Dashboard mit Hero, Modulübersicht und Systemstatus |
| `startseite-mobil.png` | Dashboard auf schmalem Bildschirm |
| `admin-login.png` | Admin-Anmeldung ohne aktive Sitzung |
| `ideenboard.png` | Ideenboard mit Namenssitzung, Filtern und zwei Ideen |
| `idee.png` | Ideendetail mit Prioritäten und Bearbeitungsformular |

## Reproduktion

1. Server mit einem frischen Testdatenordner starten:

   ```sh
   go build -trimpath -ldflags "-X main.version=v0.2.1" -o /tmp/werkstatt-hub-shot .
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

6. Alt-Texte in README und Wiki prüfen.

Die Bilder sollen pro Datei unter etwa 300 KB bleiben. Bei sichtbaren
UI-Änderungen werden sie gemeinsam mit der Dokumentation aktualisiert.
