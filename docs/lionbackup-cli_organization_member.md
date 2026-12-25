## lionbackup-cli organization member

Manages organization members

### Synopsis

Manages the members of an organization and their organization roles.
A member is a registered lionbackup user. The role "member" grants nothing until a permission group or another organization role does.

```
lionbackup-cli organization member [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization member"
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
* [lionbackup-cli organization member add](./lionbackup-cli_organization_member_add.md)	 - Adds a member to an organization
* [lionbackup-cli organization member list](./lionbackup-cli_organization_member_list.md)	 - Lists the members of an organization
* [lionbackup-cli organization member remove](./lionbackup-cli_organization_member_remove.md)	 - Removes a member from an organization
* [lionbackup-cli organization member update](./lionbackup-cli_organization_member_update.md)	 - Changes the organization role of a member

