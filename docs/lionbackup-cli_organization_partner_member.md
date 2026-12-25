## lionbackup-cli organization partner member

Manages the partner's technicians in an organization

### Synopsis

Manages which technicians of the organization's partner are let into the organization (the partner group).
A technician holds the role "partner", which grants nothing on its own: release projects to them through a permission group.

```
lionbackup-cli organization partner member [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization partner member"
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
* [lionbackup-cli organization partner member add](./lionbackup-cli_organization_partner_member_add.md)	 - Lets a technician of the partner into an organization
* [lionbackup-cli organization partner member list](./lionbackup-cli_organization_partner_member_list.md)	 - Lists the partner's technicians in an organization
* [lionbackup-cli organization partner member remove](./lionbackup-cli_organization_partner_member_remove.md)	 - Removes a technician of the partner from an organization

