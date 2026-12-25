## lionbackup-cli partner alerts delivery list

Lists the partner's recent alert deliveries

### Synopsis

Lists the latest deliveries of alerts and test alerts to the partner's targets, newest first: 20 unless --limit says otherwise.
A delivery is pending until the next delivery run (about every five minutes) and between retries, then sent, or failed after the last attempt; cancelled when the target was removed, or the release on the project ended, before it went out.

```
lionbackup-cli partner alerts delivery list [flags]
```

### Examples

```
  List the latest alert deliveries of the partner organization with ID xxx
  $ lionbackup-cli partner alerts delivery list --organization-id xxx

  List the latest 100 alert deliveries in JSON format
  $ lionbackup-cli partner alerts delivery list --organization-id xxx --limit 100 --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner alerts delivery list"
      --limit int                Number of deliveries to list, 1 to 100. If unset, 20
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

* [lionbackup-cli partner alerts delivery](./lionbackup-cli_partner_alerts_delivery.md)	 - Shows how the partner's alerts were delivered

