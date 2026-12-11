# Screenshots

Die Bilder unter [`docs/images/`](images/) zeigen ausschließlich die lokale
Oberfläche mit einer leeren, frisch angelegten Datenbank. Es sind keine echten
Kunden-, Fahrzeug- oder Zugangsdaten enthalten.

## Aufnahmestand

- App-Version: **v0.1.1**
- Desktop: **1440 × 1300**
- Mobil: **390 × 1100**
- Firefox im Headless-Modus, reduzierte Bewegung aktiviert

## Motive

| Datei | Zustand |
| --- | --- |
| `startseite.png` | Dashboard mit Hero, Modulübersicht und Systemstatus |
| `startseite-mobil.png` | Dashboard auf schmalem Bildschirm |

## Reproduktion

1. Server mit einem frischen Testdatenordner starten:

   ```sh
   go run . -addr 127.0.0.1:18081 -data-dir /tmp/werkstatt-hub-shot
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

4. Alt-Texte in README und Wiki prüfen.

Die Bilder sollen pro Datei unter etwa 300 KB bleiben. Bei sichtbaren
UI-Änderungen werden sie gemeinsam mit der Dokumentation aktualisiert.
