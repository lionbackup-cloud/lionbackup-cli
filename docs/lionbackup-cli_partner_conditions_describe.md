## lionbackup-cli partner conditions describe

Shows the partner conditions

### Synopsis

Shows the rate in force this month and since when, the rates already set for later months, and since when the organization is a partner.
For the partner organization's owners, admins and billing role. Read only: the conditions follow the partner agreement and only lionbackup changes them.

```
lionbackup-cli partner conditions describe [flags]
```

### Examples

```
  Show the conditions of the partner organization with ID xxx
  $ lionbackup-cli partner conditions describe --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner conditions describe"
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

* [lionbackup-cli partner conditions](./lionbackup-cli_partner_conditions.md)	 - Shows the partner conditions

