## lionbackup-cli token list

Lists all backup tokens of a project

### Synopsis

Lists the backup tokens of a project, without their secrets.
PARTNER ORG ID names the partner organization whose technician created a token. Once that partner's access to the organization ended, PARTNER ACCESS ENDED is set:
a read token is then switched off, but a write token keeps working so that no backup fails.
Replace such a write token with one of your own and delete it.

```
lionbackup-cli token list [flags]
```

### Examples

```
  List all tokens of the configured project
  $ lionbackup-cli token list

  List all tokens of the project with ID xxx in JSON format
  $ lionbackup-cli token list --project-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli token list"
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

* [lionbackup-cli token](./lionbackup-cli_token.md)	 - Manages backup tokens

