# Changelog

All notable changes to lionbackup-cli are documented here. The format is based
on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project
aims to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
