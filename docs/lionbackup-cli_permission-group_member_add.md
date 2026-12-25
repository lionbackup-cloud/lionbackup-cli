## lionbackup-cli permission-group member add

Adds a member to a permission group

### Synopsis

Adds a member of the organization to a permission group. Only members of the organization join its groups: invite the user first.
A user already in the group stays in it, and nothing changes.

```
lionbackup-cli permission-group member add USER_ID [flags]
```

### Examples

```
  Add the user with ID 42 to the permission group with ID xxx in the organization with ID yyy
  $ lionbackup-cli permission-group member add 42 --group-id xxx --organization-id yyy
```

### Options

```
      --group-id string          Permission group ID
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group member add"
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

* [lionbackup-cli permission-group member](./lionbackup-cli_permission-group_member.md)	 - Manages the members of a permission group

