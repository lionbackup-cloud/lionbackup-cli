## lionbackup-cli token create

Creates a backup token

### Synopsis

Creates a backup token for a project. A write token lets a computer back up into the project, a read token lets it restore from it.
The secret is shown only once, in the answer to this command: store it right away, it cannot be shown again.
A new token only works once the project's storage zone has confirmed it, usually within a second. The command waits for that, at most --zone-ready-timeout; with --async it does not wait.
If --os is not set, the API records the token for Linux.

```
lionbackup-cli token create [flags]
```

### Examples

```
  Create a write token for a Windows computer in the configured project
  $ lionbackup-cli token create --type write --os windows

  Create a read token for restores in the project with ID xxx, usable at most 5 times
  $ lionbackup-cli token create --project-id xxx --type read --usage-count-limit 5

  Create a write token and store its secret from the JSON output
  $ lionbackup-cli token create --type write --os linux --assume-yes --output-format json | jq -r .secret
```

### Options

```
  -h, --help[=true|false]             Help for "lionbackup-cli token create"
      --os string                     Operating system of the computer that uses the token, case ignored. If unset, the API uses Linux (one of: [Linux, Windows, macOS])
      --rate-limit-per-hour int       Uses allowed per hour. If unset, there is no limit
      --rate-limit-per-minute int     Uses allowed per minute. If unset, there is no limit
      --type string                   Token type: write to back up, read to restore (one of: [read, write])
      --usage-count-limit int         How often the token may be used. If unset, there is no limit
      --zone-ready-timeout duration   How long to wait for the storage zone to confirm the token (default 1m0s)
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

