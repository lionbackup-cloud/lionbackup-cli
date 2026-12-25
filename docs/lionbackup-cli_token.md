## lionbackup-cli token

Manages backup tokens

### Synopsis

Provides functionality for the backup tokens of a project.
A write token lets a computer back up into the project, a read token lets it restore from it.

```
lionbackup-cli token [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli token"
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
* [lionbackup-cli token create](./lionbackup-cli_token_create.md)	 - Creates a backup token
* [lionbackup-cli token delete](./lionbackup-cli_token_delete.md)	 - Deletes a backup token
* [lionbackup-cli token list](./lionbackup-cli_token_list.md)	 - Lists all backup tokens of a project

