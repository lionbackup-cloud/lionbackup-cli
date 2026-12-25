## lionbackup-cli token delete

Deletes a backup token

### Synopsis

Deletes (revokes) a backup token of a project. Computers that use it can no longer back up or restore with it.
The deletion is published to the project's storage zone, which refuses the token only once it has applied it: normally within seconds, later if the zone cannot be reached. Do not rely on the token being refused at once.

```
lionbackup-cli token delete TOKEN_ID [flags]
```

### Examples

```
  Delete the token with ID xxx of the configured project
  $ lionbackup-cli token delete xxx

  Delete the token with ID xxx of the project with ID yyy
  $ lionbackup-cli token delete xxx --project-id yyy
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli token delete"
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

* [lionbackup-cli token](./lionbackup-cli_token.md)	 - Manages backup tokens

