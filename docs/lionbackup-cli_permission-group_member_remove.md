## lionbackup-cli permission-group member remove

Removes a member from a permission group

### Synopsis

Removes a user from a permission group. A user who is not in the group is not found.
An owner group keeps at least one member (add the new owner first), and no project loses its last owner.

```
lionbackup-cli permission-group member remove USER_ID [flags]
```

### Examples

```
  Remove the user with ID 42 from the permission group with ID xxx in the organization with ID yyy
  $ lionbackup-cli permission-group member remove 42 --group-id xxx --organization-id yyy
```

### Options

```
      --group-id string          Permission group ID
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group member remove"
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

