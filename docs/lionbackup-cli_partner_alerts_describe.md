## lionbackup-cli partner alerts describe

Shows where the partner's alerts go

### Synopsis

Shows the alert mail addresses and the webhook, and whether the webhook has a secret. The secret itself is shown only once, by the update that creates it.

```
lionbackup-cli partner alerts describe [flags]
```

### Examples

```
  Show the alert targets of the partner organization with ID xxx
  $ lionbackup-cli partner alerts describe --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner alerts describe"
      --organization-id string   ID of the partner organization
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

* [lionbackup-cli partner alerts](./lionbackup-cli_partner_alerts.md)	 - Manages where the partner's alerts go

