## lionbackup-cli organization partner end

Ends the link of an organization to its partner

### Synopsis

Ends the organization's link to its partner. Only the organization's owner may do this.
The partner's technicians lose their access to the organization at once; billing through the partner ends with the current month.
This is refused while the partner holds the organization (it created it and you have not taken it over yet): take the organization over in the portal first.

```
lionbackup-cli organization partner end [flags]
```

### Examples

```
  End the partner link of the organization with ID xxx
  $ lionbackup-cli organization partner end --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner end"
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

