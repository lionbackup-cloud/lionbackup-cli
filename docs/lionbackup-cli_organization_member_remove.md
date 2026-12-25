## lionbackup-cli organization member remove

Removes a member from an organization

### Synopsis

Removes a member from an organization: from every organization role and permission group of the organization, and their direct project grants are dropped.
Organization owners and admins may remove members; an admin cannot remove an owner. The last owner of the organization, or the sole owner of one of its projects, cannot be removed.
The user ID is the ID that "lionbackup-cli organization member list" shows.

```
lionbackup-cli organization member remove USER_ID [flags]
```

### Examples

```
  Remove the user with ID 42 from the organization with ID xxx
  $ lionbackup-cli organization member remove 42 --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization member remove"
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

* [lionbackup-cli organization member](./lionbackup-cli_organization_member.md)	 - Manages organization members

