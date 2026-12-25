## lionbackup-cli permission-group update

Updates a permission group

### Synopsis

Renames a permission group and/or changes its level.
Name and level are two writes, in that order: if the new level is refused, the new name is already applied.
A project's owner group keeps its name and level, and nobody raises a group above their own role.

```
lionbackup-cli permission-group update GROUP_ID [flags]
```

### Examples

```
  Rename the permission group with ID xxx in the organization with ID yyy
  $ lionbackup-cli permission-group update xxx --organization-id yyy --name "Office readers"

  Change the level of the permission group with ID xxx to reader
  $ lionbackup-cli permission-group update xxx --organization-id yyy --level reader
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group update"
      --level string             Project role the group's members hold on the projects it is bound to (one of: [owner, admin, writer, reader, billing, auditor, network])
      --name string              Group name (at most 100 characters)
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

* [lionbackup-cli permission-group](./lionbackup-cli_permission-group.md)	 - Manages permission groups

