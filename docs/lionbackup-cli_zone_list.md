## lionbackup-cli zone list

Lists all zones

### Synopsis

Lists all zones a project's backups can be stored in. A zone is given to "project create" by its name or its ID.

```
lionbackup-cli zone list [flags]
```

### Examples

```
  List all zones
  $ lionbackup-cli zone list

  List all zones in JSON format
  $ lionbackup-cli zone list --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli zone list"
      --limit int           Maximum number of entries to list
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

* [lionbackup-cli zone](./lionbackup-cli_zone.md)	 - Provides information about zones

