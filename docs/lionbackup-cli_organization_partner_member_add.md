## lionbackup-cli organization partner member add

Lets a technician of the partner into an organization

### Synopsis

Puts a technician of the organization's partner into the organization's partner group. The address must belong to a member of the organization's active partner.
The technician then holds the role "partner", which grants nothing on its own: release projects to them through a permission group. Organization owners and admins may add technicians.

```
lionbackup-cli organization partner member add [flags]
```

### Examples

```
  Let the partner's technician tech@example.com into the organization with ID xxx
  $ lionbackup-cli organization partner member add --organization-id xxx --email tech@example.com
```

### Options

```
      --email string             E-mail address of the partner's technician
  -h, --help[=true|false]        Help for "lionbackup-cli organization partner member add"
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

