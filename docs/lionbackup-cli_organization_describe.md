## lionbackup-cli organization describe

Shows details of an organization

### Synopsis

Shows details of an organization: its status, your role, the payment method, the API allowlist in brief and the SEPA mandate, if one was ever granted.
The mandate is shown as the API gives it, with the IBAN masked. Mandates are granted and revoked in the portal only.

```
lionbackup-cli organization describe ORGANIZATION_ID [flags]
```

### Examples

```
  Get the details of the organization with ID xxx
  $ lionbackup-cli organization describe xxx

  Get the details of the organization with ID xxx in JSON format
  $ lionbackup-cli organization describe xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization describe"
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

* [lionbackup-cli organization](./lionbackup-cli_organization.md)	 - Manages organizations

