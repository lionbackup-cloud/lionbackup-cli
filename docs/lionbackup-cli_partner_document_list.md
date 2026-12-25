## lionbackup-cli partner document list

Lists the partner documents you may download

### Synopsis

Lists the documents of the partner program you may download: the partner's own, and per active customer those about that customer.
The data processing agreements and the confidentiality undertaking are for owners and admins; a customer's documents need access inside that customer's organization.
A draft is a template not yet legally reviewed; its PDF is marked as a draft.

```
lionbackup-cli partner document list [flags]
```

### Examples

```
  List the documents of the partner organization with ID xxx
  $ lionbackup-cli partner document list --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner document list"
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

* [lionbackup-cli partner document](./lionbackup-cli_partner_document.md)	 - Lists and downloads partner documents

