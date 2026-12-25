## lionbackup-cli project

Manages projects

### Synopsis

Provides functionality for projects.
A project belongs to an organization and keeps the backups of its computers in one zone.

```
lionbackup-cli project [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli project"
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

* [lionbackup-cli](./lionbackup-cli.md)	 - Manage lionbackup resources using the command line
* [lionbackup-cli project backup-allowlist](./lionbackup-cli_project_backup-allowlist.md)	 - Manages the backup allowlist of a project
* [lionbackup-cli project close](./lionbackup-cli_project_close.md)	 - Closes a project
* [lionbackup-cli project create](./lionbackup-cli_project_create.md)	 - Creates a project
* [lionbackup-cli project describe](./lionbackup-cli_project_describe.md)	 - Shows details of a project
* [lionbackup-cli project list](./lionbackup-cli_project_list.md)	 - Lists the projects of an organization
* [lionbackup-cli project update](./lionbackup-cli_project_update.md)	 - Updates a project

