## lionbackup-cli auth get-access-token

Prints a short-lived access token.

### Synopsis

Prints a short-lived access token which can be used e.g. for API calls. It is valid for 15 minutes.

```
lionbackup-cli auth get-access-token [flags]
```

### Examples

```
  Print a short-lived access token
  $ lionbackup-cli auth get-access-token
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli auth get-access-token"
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

* [lionbackup-cli auth](./lionbackup-cli_auth.md)	 - Authenticates the lionbackup CLI

