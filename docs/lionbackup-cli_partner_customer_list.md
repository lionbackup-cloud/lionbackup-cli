## lionbackup-cli partner customer list

Lists the partner's customers

### Synopsis

Lists every link the partner has or had, active ones first: its status, how it came about, the billing mode and the months billed through it. No amounts.

```
lionbackup-cli partner customer list [flags]
```

### Examples

```
  List the customers of the partner organization with ID xxx
  $ lionbackup-cli partner customer list --organization-id xxx

  List the customers in JSON format
  $ lionbackup-cli partner customer list --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner customer list"
      --limit int                Maximum number of entries to list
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

* [lionbackup-cli partner customer](./lionbackup-cli_partner_customer.md)	 - Manages the partner's customers

