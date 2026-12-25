## lionbackup-cli organization member add

Adds a member to an organization

### Synopsis

Adds a registered lionbackup user to an organization. The user joins as "member", which grants nothing until a permission group or another organization role does; there is no invitation e-mail.
With --role the role is set right after the invitation; only an organization owner may set roles. If setting the role fails, the user is removed from the organization again.
Organization owners and admins may add members.

```
lionbackup-cli organization member add [flags]
```

### Examples

```
  Add the user anna@example.com to the organization with ID xxx
  $ lionbackup-cli organization member add --organization-id xxx --email anna@example.com

  Add the user anna@example.com to the organization with ID xxx as admin
  $ lionbackup-cli organization member add --organization-id xxx --email anna@example.com --role admin
```

### Options

```
      --email string             E-mail address of the registered lionbackup user
  -h, --help[=true|false]        Help for "lionbackup-cli organization member add"
      --organization-id string   Organization ID
      --role string              Organization role to set right away. If unset, the user stays "member" (one of: [owner, admin, writer, reader, billing, auditor, network])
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

* [lionbackup-cli organization member](./lionbackup-cli_organization_member.md)	 - Manages organization members

