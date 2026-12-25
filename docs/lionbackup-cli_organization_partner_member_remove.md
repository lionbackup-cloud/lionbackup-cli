## lionbackup-cli organization partner member remove

Removes a technician of the partner from an organization

### Synopsis

Takes a technician of the partner out of every permission group of the organization first, then out of its partner group. This also works after the partner link has ended.
The user ID is the ID that "lionbackup-cli organization partner member list" shows. Organization owners and admins may remove technicians.

```
lionbackup-cli organization partner member remove USER_ID [flags]
```

### Examples

```
  Remove the partner's technician with user ID 7 from the organization with ID xxx
  $ lionbackup-cli organization partner member remove 7 --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner member remove"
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

