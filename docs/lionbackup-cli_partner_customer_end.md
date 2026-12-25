## lionbackup-cli partner customer end

Ends the link to a customer

### Synopsis

Ends the partner's link to a customer organization. The partner's technicians lose access to it at once; billing through the link ends with the current month.
The customer organization stays: it is the customer's.
Not possible for an organization the partner created and still holds: its link ends once the customer has taken it over, or with the organization when it is closed.

```
lionbackup-cli partner customer end CUSTOMER_ORG_ID [flags]
```

### Examples

```
  End the link of the partner organization with ID xxx to the customer organization with ID yyy
  $ lionbackup-cli partner customer end yyy --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner customer end"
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

