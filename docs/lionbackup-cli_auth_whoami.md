## lionbackup-cli auth whoami

Shows the authenticated service account

### Synopsis

Shows the authenticated service account, its owner, the owner's role in each organization and the address the API sees the request from (the address an API allowlist has to hold).

```
lionbackup-cli auth whoami [flags]
```

### Examples

```
  Show the authenticated service account
  $ lionbackup-cli auth whoami

  Show the authenticated service account in JSON format
  $ lionbackup-cli auth whoami --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli auth whoami"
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

