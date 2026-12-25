## lionbackup-cli permission-group delete

Deletes a permission group

### Synopsis

Deletes an empty permission group. Remove its members first with "permission-group member remove".
A project's owner group is permanent and cannot be deleted.

```
lionbackup-cli permission-group delete GROUP_ID [flags]
```

### Examples

```
  Delete the permission group with ID xxx in the organization with ID yyy
  $ lionbackup-cli permission-group delete xxx --organization-id yyy
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group delete"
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

