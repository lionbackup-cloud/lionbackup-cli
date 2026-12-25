## lionbackup-cli project backup-allowlist describe

Shows the backup allowlist of a project

### Synopsis

Shows the backup allowlist of a project: its networks, whether it is enforced, and its revision.
ZONE READY tells whether the project's storage zone checks this revision yet; n/a means the zone has never confirmed anything.

```
lionbackup-cli project backup-allowlist describe [flags]
```

### Examples

```
  Show the backup allowlist of the configured project
  $ lionbackup-cli project backup-allowlist describe

  Show the backup allowlist of the project with ID xxx in JSON format
  $ lionbackup-cli project backup-allowlist describe --project-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli project backup-allowlist describe"
```

### Options inherited from parent commands

```
  -y, --assume-yes[=true|false]   If set, skips all confirmation prompts
      --async[=true|false]        If set, runs the command asynchronously
  -o, --output-format string      Output format, (one of: [json, pretty, none, yaml])
  -p, --project-id string         Project ID
      --verbosity string          Verbosity of the CLI, (one of: [debug, info, warning, error]) (default "info")
```

### SEE ALSO

* [lionbackup-cli project backup-allowlist](./lionbackup-cli_project_backup-allowlist.md)	 - Manages the backup allowlist of a project

