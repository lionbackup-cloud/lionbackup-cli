## lionbackup-cli organization partner member list

Lists the partner's technicians in an organization

### Synopsis

Lists the technicians of the organization's partner that are in the organization's partner group. Readable by the organization's owners and admins.

```
lionbackup-cli organization partner member list [flags]
```

### Examples

```
  List the partner's technicians in the organization with ID xxx
  $ lionbackup-cli organization partner member list --organization-id xxx

  List them in JSON format
  $ lionbackup-cli organization partner member list --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner member list"
      --limit int                Maximum number of entries to list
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

* [lionbackup-cli organization partner member](./lionbackup-cli_organization_partner_member.md)	 - Manages the partner's technicians in an organization

