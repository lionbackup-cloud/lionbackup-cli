## lionbackup-cli partner alerts test

Sends a test alert

### Synopsis

Queues one test alert per target: a mail to the alert addresses, and a signed POST (event alert.test) to the webhook if it has a secret.
The next delivery run sends them, about every five minutes; "lionbackup-cli partner alerts delivery list" shows how each went.
A target has one test waiting at a time. The mail addresses take ten tests in 24 hours.

```
lionbackup-cli partner alerts test [flags]
```

### Examples

```
  Send a test alert to the targets of the partner organization with ID xxx
  $ lionbackup-cli partner alerts test --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner alerts test"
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

