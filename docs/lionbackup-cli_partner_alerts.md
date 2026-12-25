## lionbackup-cli partner alerts

Manages where the partner's alerts go

### Synopsis

Provides functionality for the partner's alert targets.
An alert that opens or resolves on a project a technician of the partner has a release for goes as a mail to the alert addresses and as a signed POST to the webhook.

```
lionbackup-cli partner alerts [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli partner alerts"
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

* [lionbackup-cli partner](./lionbackup-cli_partner.md)	 - Manages a partner organization
* [lionbackup-cli partner alerts delivery](./lionbackup-cli_partner_alerts_delivery.md)	 - Shows how the partner's alerts were delivered
* [lionbackup-cli partner alerts describe](./lionbackup-cli_partner_alerts_describe.md)	 - Shows where the partner's alerts go
* [lionbackup-cli partner alerts test](./lionbackup-cli_partner_alerts_test.md)	 - Sends a test alert
* [lionbackup-cli partner alerts update](./lionbackup-cli_partner_alerts_update.md)	 - Updates where the partner's alerts go

