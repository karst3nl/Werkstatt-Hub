# Hinweise zu Drittkomponenten

Die Projektlizenz in [LICENSE](LICENSE) gilt für die eigenen Beiträge zu
Werkstatt-Hub. Drittkomponenten behalten ihre jeweiligen Lizenzen und
Urhebervermerke. Bei Weitergabe sind die jeweiligen Lizenztexte beizubehalten.

## Übersicht

| Komponente | Version | Lizenz |
| --- | --- | --- |
| `modernc.org/sqlite` | v1.62.0 | BSD-3-Clause |
| `modernc.org/libc` | v1.80.1 | BSD-3-Clause |
| `modernc.org/memory` | v1.12.1 | BSD-3-Clause |
| `modernc.org/mathutil` | v1.7.1 | BSD-3-Clause |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause |
| `github.com/remyoudompheng/bigfft` | Commit `20230129092748` | BSD-3-Clause |
| `golang.org/x/sys` | v0.49.0 | BSD-3-Clause |
| `github.com/mattn/go-isatty` | v0.0.24 | MIT |
| `github.com/dustin/go-humanize` | v1.1.0 | MIT |
| `github.com/ncruces/go-strftime` | v1.1.0 | MIT |
| SQLite | eingebettet in `modernc.org/sqlite` | Public Domain |

Die SQLite-Engine selbst steht unter der
[Public-Domain-Lizenz](https://www.sqlite.org/copyright.html). Der Go-Treiber
`modernc.org/sqlite` übersetzt die C-Quellen nach Go und wird unter
BSD-3-Clause verteilt.

## BSD-3-Clause

Gilt für die oben genannten BSD-3-Clause-Komponenten. Nachfolgend steht der
Lizenztext am Beispiel von `modernc.org/sqlite`; für die übrigen Komponenten
gelten dieselben Bedingungen mit dem jeweiligen Copyright aus der LICENSE-Datei
des Moduls.

```text
Copyright (c) 2017 The Sqlite Authors. All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice,
   this list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

3. Neither the name of the copyright holder nor the names of its contributors
   may be used to endorse or promote products derived from this software
   without specific prior written permission.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE
FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR
SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER
CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY,
OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE
OF THIS SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

## MIT

Gilt für `github.com/mattn/go-isatty`, `github.com/dustin/go-humanize` und
`github.com/ncruces/go-strftime`.

```text
MIT License

Copyright (c) Yasuhiro MATSUMOTO <mattn.jp@gmail.com>
Copyright (c) 2005-2008 Dustin Sallings <dustin@spy.net>
Copyright (c) 2022 Nuno Cruces

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Hinweis zur Dokumentation

Die vollständigen Lizenzdateien der Module liegen im Go-Modul-Cache unter
`$(go env GOMODCACHE)`. Die obige Übersicht ist für die Weitergabe der
Binärdateien maßgeblich; bei Unsicherheiten die LICENSE-Datei des jeweiligen
Moduls prüfen.
