## lionbackup-cli permission-group member

Manages the members of a permission group

### Synopsis

Adds members of the organization to a permission group and removes them from it. A user is given by the numeric user ID the organization's member list shows.

```
lionbackup-cli permission-group member [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli permission-group member"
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
* [lionbackup-cli permission-group member add](./lionbackup-cli_permission-group_member_add.md)	 - Adds a member to a permission group
* [lionbackup-cli permission-group member remove](./lionbackup-cli_permission-group_member_remove.md)	 - Removes a member from a permission group

