## lionbackup-cli project backup-allowlist

Manages the backup allowlist of a project

### Synopsis

Provides functionality for the backup allowlist of a project: the networks its computers may back up from.
While the list is enforced, the project's storage zone takes backups only from a listed network, and the lionbackup Wizard redeems installation codes only there.
It does not restrict the API; that is the organization's API allowlist.

```
lionbackup-cli project backup-allowlist [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli project backup-allowlist"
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

* [lionbackup-cli project](./lionbackup-cli_project.md)	 - Manages projects
* [lionbackup-cli project backup-allowlist describe](./lionbackup-cli_project_backup-allowlist_describe.md)	 - Shows the backup allowlist of a project
* [lionbackup-cli project backup-allowlist set](./lionbackup-cli_project_backup-allowlist_set.md)	 - Replaces the backup allowlist of a project

