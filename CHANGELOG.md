# Changelog

All notable changes to lionbackup-cli are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project
aims to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.3] - 2026-12-26

### Changed

- UUIDs come from Go's standard library (`uuid`, new in Go 1.27) instead of
  `github.com/google/uuid`, one dependency less. An invalid ID is now always
  reported as `invalid uuid`, without a reason such as its length.

## [0.1.2] - 2026-12-25

After the update, look at `lionbackup-cli config list` once: until 0.1.1,
`config set` also saved what environment variables and `-y` had set at that
moment. `lionbackup-cli config unset --assume-yes` brings the confirmations
back, and the other settings have a flag there too.

### Security

- Custom endpoints are checked before every use, not only by `config set`: they
  need https and the allowed domain, also when they come from an environment
  variable or a profile file. `config profile import` refuses a file that sends
  the API key elsewhere or allows itself another domain.
- `--verbosity debug` no longer shows invitation codes and links, webhook URLs,
  and the headers and data of `curl`. It names the flags that were given, not
  their values.
- `auth logout` no longer reports success when the keyring did not remove the
  key.
- A Wizard package with an installation code is saved readable only by its owner.
- The cached access token is only used for the key and the token endpoint it was
  made with, so no longer for another environment.

### Changed

- YAML output has the same structure as JSON: `organization describe`,
  `organization partner describe` and the `partner customer` commands no longer
  nest most fields under `organization` or `partnerlink`. Scripts that read those
  keys have to be adjusted.
- `config set` saves only the flags it is given. It warns when `-y` is one of
  them, because no command of the profile asks for confirmation from then on.
- `curl -H` takes one header per flag. A comma no longer starts another header.
- An invalid output format or verbosity from the environment or the
  configuration is an error, no longer ignored.
- `project close`, `partner invitation revoke` and `partner logo remove` print
  their result with `--output-format json` or `yaml`.

### Fixed

- The service account activated last is used, also when an older key is still in
  a keyring that was out of reach at the activation.
- Commands running at the same time no longer damage the credentials file or lose
  parts of it, and a damaged file no longer blocks `auth logout` and a new
  activation.
- `token create`: Ctrl-C while waiting for the storage zone ends the wait and
  still shows the secret. Press it twice to stop without it.
- A refused access token is renewed once while the key is valid, instead of
  failing with `invalid_token` for up to 15 minutes.
- A failed connection is no longer reported as wrong or missing credentials, and
  a locked keyring no longer as "not authenticated".
- `--zone-ready-timeout` limits the whole wait, not only its pauses.
- Deleting a profile no longer drops or breaks the selection of another one when
  `LIONBACKUP_CLI_PROFILE` is set, and an empty `LIONBACKUP_CLI_PROFILE` counts as
  not set.
- Exporting a profile without settings no longer writes those of the active
  profile.
- Names of projects and permission groups may have 100 characters, not 100 bytes.
- Profile names of one letter are accepted.
- `curl -H` accepts commas, quotes and `Name:value`.
- `PAGER` may contain arguments, such as `less -R`.
- A confirmation without any input fails at once and names `--assume-yes`; `y`
  without a line break is accepted.
- `%` signs no longer garble the debug output.

### Added

- A line on stderr for every wait before a retry (429, 503).
- Explanations for 28 more error codes of the API, and a correct one for
  `forbidden`: it comes from the firewall, not from the service account.
- Without a terminal, waiting prints two lines instead of an animation.

## [0.1.1] - 2026-12-24

### Fixed

- Answers of the API larger than 4 MiB were cut off and failed with
  `unexpected end of JSON input`, for example `project list` of an organization
  with thousands of closed projects. The CLI now reads answers of up to 64 MiB
  and reports a larger one as `response too large` with the request it made,
  instead of decoding a truncated body. A download (a document PDF, the Wizard
  package) over its 512 MiB bound is reported the same way, not saved cut off.
- A read error in the middle of an answer is reported as such, not as a JSON
  error.

## [0.1.0] - 2026-12-22

### Added

- First release of `lionbackup-cli`, the command-line interface for the
  lionbackup control plane through the lionbackup public API: organizations,
  their members and partner, permission groups, projects, backup tokens,
  install codes, zones, the API and backup IP allowlists and the partner
  programme. Backups themselves stay with `lionbackup-client`.
- Commands follow `lionbackup-cli <resource> [<subresource>] <verb>` with the
  verbs `list`, `describe`, `create`, `update` and `delete`, plus
  `project close`, `install-code revoke` and the allowlists' `set`. Writing
  commands ask for confirmation; `-y` skips it.
- `token create` and `project backup-allowlist set` wait until the storage zone
  has applied the change (`--async` skips, `--zone-ready-timeout` limits).
- At `--verbosity debug` request and response bodies are logged with token
  secrets, install codes, download links and webhook data hidden.
- Login with a service account key (`auth activate-service-account`, or
  `LIONBACKUP_API_KEY`), kept in the system keyring where there is one;
  `auth whoami` shows the account and its roles, `auth get-access-token` prints
  the current token for scripts.
- Configuration profiles (`config profile`), so one installation can work
  against several accounts or environments.
- Output as `pretty` tables, `json`, `yaml` or `none` (`-o`).
- `curl` sends any request to the public API with the current credentials.
- Shell completion for bash, zsh, fish and PowerShell
  (`lionbackup-cli completion`); the Linux packages install the first three.
- Releases for Linux (amd64, arm64), Windows (amd64) and macOS (amd64, arm64),
  built twice and compared byte for byte, with `SHA256SUMS`. Linux packages
  (deb, rpm, apk, Arch Linux; amd64) come from the same package repositories as
  `lionbackup-client`. `THIRD-PARTY-LICENSES.txt` lists the licences of the
  libraries in the binaries.
- Derived from the STACKIT CLI under Apache-2.0; `NOTICE.txt` carries its
  notice.
