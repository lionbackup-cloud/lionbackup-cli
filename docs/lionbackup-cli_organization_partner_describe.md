## lionbackup-cli organization partner describe

Shows the partner of an organization

### Synopsis

Shows the organization's open link to a partner: its status, how to reach the partner, the billing mode and dates.
"Partner held" means the partner created the organization and its customer has not taken it over yet. Without a partner, nothing is shown (null in JSON).

```
lionbackup-cli organization partner describe [flags]
```

### Examples

```
  Show the partner of the organization with ID xxx
  $ lionbackup-cli organization partner describe --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner describe"
      --organization-id string   Organization ID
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

* [lionbackup-cli organization partner](./lionbackup-cli_organization_partner.md)	 - Manages the partner of an organization

