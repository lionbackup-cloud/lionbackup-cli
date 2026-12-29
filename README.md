# lionbackup-cli

[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE.md)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8.svg)](go.mod)

Die Kommandozeile für die Verwaltung von lionbackup: Organisationen und ihre
Mitglieder, Berechtigungsgruppen, Projekte, Backup-Tokens, Installationscodes,
IP-Freigabelisten und das Partnerprogramm, alles über die öffentliche API.
Gesichert wird weiterhin mit `lionbackup-client` oder dem lionbackup Wizard; die
CLI richtet nur ein, wohin und womit.

Aufbau, Befehlsmuster und Gerüst stammen aus der
[STACKIT CLI](https://github.com/stackitcloud/stackit-cli) (Apache-2.0), siehe
[NOTICE.txt](NOTICE.txt).

```text
lionbackup-cli <Gruppe> [<Untergruppe>] <Verb> [Argumente] [Flags]
```

| Gruppe             | Wofür                                                                                   |
| ------------------ | --------------------------------------------------------------------------------------- |
| `auth`             | Anmelden mit dem API-Key eines Service-Accounts, `whoami`, Access-Token ausgeben        |
| `config`           | Standardwerte (z. B. `--project-id`) und Profile für mehrere Konten oder Umgebungen     |
| `organization`     | Organisationen, Mitglieder und Rollen, Partner der Organisation, API-Freigabeliste      |
| `permission-group` | Berechtigungsgruppen, optional an ein Projekt gebunden, und ihre Mitglieder             |
| `project`          | Projekte anlegen, ändern, schließen; Backup-Freigabeliste je Projekt                    |
| `token`            | Lese- und Schreib-Tokens; `create` wartet, bis die Speicherzone das Token kennt         |
| `install-code`     | Installationscodes für die Einrichtung neuer Rechner                                    |
| `zone`             | Verfügbare Speicherzonen                                                                |
| `partner`          | Für Partner: Profil, Einladungen, Kunden, Konditionen, Alarme, Dokumente, Wizard-Pakete |
| `curl`             | Beliebige Anfrage an die API mit der aktuellen Anmeldung                                |

`lionbackup-cli <Gruppe> --help` zeigt Befehle, Flags und Beispiele. Die
vollständige Befehlsreferenz wird aus dem Code erzeugt und liegt unter
[`docs/`](docs/lionbackup-cli.md).

Globale Flags: `--project-id`, `-o/--output-format` (`pretty`, `json`, `yaml`,
`none`), `-y/--assume-yes` (Rückfragen überspringen), `--async` (nicht auf die
Speicherzone warten) und `--verbosity` (`debug`, `info`, `warning`, `error`).
Bei `debug` werden Anfragen und Antworten protokolliert; Token-Secrets,
Installations- und Einladungscodes, ihre Links, Webhook-Daten sowie Header und
Daten von `curl` erscheinen dabei nur als `<hidden>`.

## Installation

Die Linux-Pakete (amd64) liegen in denselben Paketquellen wie
`lionbackup-client`. Wer die Quelle für den Client schon eingerichtet hat,
braucht nur die letzte Zeile.

**Debian, Ubuntu:**

```bash
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://pkg.lionbackup.cloud/debian/repository.key | sudo tee /etc/apt/keyrings/lionbackup.asc >/dev/null
printf 'Types: deb\nURIs: https://pkg.lionbackup.cloud/debian\nSuites: stable\nComponents: main\nSigned-By: /etc/apt/keyrings/lionbackup.asc\n' | sudo tee /etc/apt/sources.list.d/lionbackup.sources >/dev/null
sudo apt update && sudo apt install lionbackup-cli
```

**Fedora, RHEL und Abkömmlinge, Amazon Linux 2023 (dnf):**

```bash
curl -fsSL -o /tmp/lionbackup-rpm.key https://pkg.lionbackup.cloud/rpm/repository.key
sudo rpm --import /tmp/lionbackup-rpm.key
sudo curl -fsSL -o /etc/yum.repos.d/lionbackup.repo https://pkg.lionbackup.cloud/rpm/lionbackup.repo
sudo dnf install lionbackup-cli
```

**openSUSE, SLES (zypper):**

```bash
sudo zypper addrepo https://pkg.lionbackup.cloud/rpm/lionbackup.repo
sudo zypper refresh lionbackup
sudo zypper install lionbackup-cli
```

**Alpine** (als root):

```sh
apk add curl
(cd /etc/apk/keys && curl -fsSLOJ https://pkg.lionbackup.cloud/alpine/key)
echo https://pkg.lionbackup.cloud/alpine/stable/main >> /etc/apk/repositories
apk update && apk add lionbackup-cli
```

**Arch Linux:**

```bash
curl -fsSL -o /tmp/lionbackup-arch.key https://pkg.lionbackup.cloud/arch/repository.key
sudo pacman-key --add /tmp/lionbackup-arch.key
sudo pacman-key --lsign-key "$(gpg --with-colons --show-keys /tmp/lionbackup-arch.key | awk -F: '$1 == "fpr" { print $10; exit }')"
printf '\n[lionbackup]\nSigLevel = Required\nServer = https://pkg.lionbackup.cloud/arch/stable/$arch\n' | sudo tee -a /etc/pacman.conf >/dev/null
sudo pacman -Syu lionbackup-cli
```

Die Pakete installieren `/usr/bin/lionbackup-cli`, die Shell-Vervollständigung
für bash, zsh und fish sowie die Lizenzdateien.

**Linux arm64, Windows, macOS:** einzelne Binaries unter
<https://git.lionbackup.cloud/lionbackup/lionbackup-cli/releases>, mit
`SHA256SUMS`. Die Vervollständigung erzeugt dort
`lionbackup-cli completion bash|zsh|fish|powershell`.

## Anmelden

Die API nimmt die Tokens von Service-Accounts an. Den API-Key erzeugt das Portal
im Entwicklerbereich. Am besten über die Standardeingabe übergeben, damit er
nicht in der Shell-Historie landet:

```bash
lionbackup-cli auth activate-service-account --api-key -
lionbackup-cli auth whoami
```

`--api-key @datei` liest ihn aus einer Datei. Die CLI legt den Key im
Schlüsselbund des Systems ab; gibt es keinen, in einer Datei mit Modus 0600 im
Profilordner unter `~/.config/lionbackup-cli/` und warnt dabei. In CI und
Skripten reicht die Umgebungsvariable `LIONBACKUP_API_KEY`, ohne Anmeldung
vorab. Das daraus geholte Access-Token gilt 15 Minuten und wird bei Bedarf neu
geholt.

Eigene Endpunkte (`api_custom_endpoint`, `token_custom_endpoint`) bekommen den
Key oder das Token. Sie müssen deshalb `https` verwenden und zur erlaubten Domain
gehören (`allowed_url_domain`, Vorgabe `lionbackup.cloud`), egal ob sie aus
`config set`, einem importierten Profil oder einer Umgebungsvariable stammen.

Eine Anmeldung im Browser mit dem eigenen Benutzerkonto gibt es noch nicht
(Phase 2 im Konzept).

## Beispiele

```bash
# Standardprojekt setzen, danach entfällt --project-id
lionbackup-cli config set --project-id 3f0c…

# Projekt mit Immutable Storage in der Zone de01-1 anlegen
lionbackup-cli project create --organization-id 7f6f… --name "Praxis Nord" \
  --zone de01-1 --immutable-storage --retention-days 30

# Schreib-Token für einen Windows-Server; wartet, bis die Zone es kennt
lionbackup-cli token create --type write --os windows

# Alle Tokens als JSON
lionbackup-cli token list -o json

# Backups nur noch aus dem Büronetz annehmen (ersetzt die ganze Liste)
lionbackup-cli project backup-allowlist set --enforced --network "198.51.100.0/24=Büro"
```

Die `set`-Befehle der Freigabelisten ersetzen die ganze Liste. Ohne
`--enforced` bleibt der bisherige Schalter, wie er ist; `--enforced=false`
schaltet die Prüfung ab. Vor dem Durchsetzen der API-Freigabeliste zeigt
`auth whoami` unter CLIENT IP die eigene Adresse: Fehlt sie in der Liste, sperrt
sich die CLI sofort selbst aus.

## Fehler melden

Fehler und Wünsche nehmen wir in den
[Issues auf GitHub](https://github.com/lionbackup-cloud/lionbackup-cli/issues)
entgegen, Sicherheitslücken nur vertraulich, siehe [SECURITY.md](SECURITY.md).

Das GitHub-Repository ist ein Spiegel ohne Pull Requests. Maßgeblich ist
[git.lionbackup.cloud](https://git.lionbackup.cloud/lionbackup/lionbackup-cli),
dort liegen auch die Releases.

## Entwicklung

```bash
make build          # bin/lionbackup-cli
make test           # mit eigenem, leerem HOME
make generate-docs  # docs/ aus den Befehlen neu erzeugen
make check-docs     # bricht ab, wenn docs/ nicht zum Code passt
```

Das Muster je Befehl stammt aus der STACKIT CLI: `NewCmd`, `parseInput`,
`buildPayload`, `outputResult`, dazu Tabellentests mit `fixtureFlagValues` und
`fixtureInputModel`. Der API-Client liegt in [`sdk/`](sdk/); unsere interne CI
prüft, dass jede Operation der öffentlichen API eine SDK-Methode hat oder bewusst
ausgenommen ist.

Eine Änderung an `cli/` ist ein Release: `VERSION` erhöhen und einen Eintrag in
[CHANGELOG.md](CHANGELOG.md) schreiben, sonst schlägt `cli_version_bump_check`
fehl.

## Releases

Versionierung nach SemVer. Ein Tag `vX.Y.Z` startet
[`.forgejo/workflows/release.yml`](.forgejo/workflows/release.yml): Prüfungen,
zwei Builds von Grund auf, die Byte für Byte gleich sein müssen, dann der
Installationstest der Linux-Pakete auf jeder unterstützten Distribution und erst
danach das Release: die Binaries für **Linux (amd64, arm64)**,
**Windows (amd64)** und **macOS (arm64, amd64)** samt `SHA256SUMS`, dazu die
Linux-Pakete samt `SHA256SUMS-packages`, die zugleich in die Paketquellen gehen.
Releases sind unveränderlich; die Tags setzt nur die Synchronisation der
Maintainer.

### Reproducible builds

Jedes Release nennt in seinen Notizen das Toolchain-Image (`…@sha256:…`), in dem
es gebaut wurde. Damit lässt es sich nachbauen und vergleichen:

```bash
git clone --branch vX.Y.Z https://git.lionbackup.cloud/lionbackup/lionbackup-cli
cd lionbackup-cli && mkdir dist
docker run --rm -v "$PWD:/build/src:ro" -v "$PWD/dist:/build/out" \
  <Toolchain-Image aus den Release-Notizen> sh /build/src/scripts/build-release.sh
diff dist/SHA256SUMS <(curl -fsSL https://git.lionbackup.cloud/lionbackup/lionbackup-cli/releases/download/vX.Y.Z/SHA256SUMS.unsigned)
diff dist/SHA256SUMS-packages <(curl -fsSL https://git.lionbackup.cloud/lionbackup/lionbackup-cli/releases/download/vX.Y.Z/SHA256SUMS-packages)
```

`SHA256SUMS.unsigned` enthält die Prüfsummen der Dateien, wie sie gebaut wurden,
`SHA256SUMS` die der veröffentlichten. Sie unterscheiden sich nur, wenn die
Windows-`.exe` signiert ist; wie sich die Signatur abtrennen und vergleichen
lässt, beschreibt das README von `lionbackup-client`.

`lionbackup-cli --version` gibt Version und Build-Zeitpunkt aus.

## Lizenz

[Apache-2.0](LICENSE.md) © 2026 72IT GmbH. Teile stammen aus der STACKIT CLI
(Apache-2.0); [NOTICE.txt](NOTICE.txt) nennt Herkunft und Copyright.

Die Binaries enthalten Go-Bibliotheken unter Apache-2.0-, MIT- und
BSD-Lizenzen. Deren Lizenzhinweise stehen im Release in
`THIRD-PARTY-LICENSES.txt` und in den Paketen neben `LICENSE.md`.
