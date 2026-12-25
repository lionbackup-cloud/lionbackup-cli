## lionbackup-cli permission-group

Manages permission groups

### Synopsis

Provides functionality for the permission groups of an organization.
A permission group grants its members a project role (its level) on the projects it is bound to.
An org-wide group is bound to no project and grants no project role.

```
lionbackup-cli permission-group [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli permission-group"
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

* [lionbackup-cli](./lionbackup-cli.md)	 - Manage lionbackup resources using the command line
* [lionbackup-cli permission-group create](./lionbackup-cli_permission-group_create.md)	 - Creates a permission group
* [lionbackup-cli permission-group delete](./lionbackup-cli_permission-group_delete.md)	 - Deletes a permission group
* [lionbackup-cli permission-group describe](./lionbackup-cli_permission-group_describe.md)	 - Shows details of a permission group
* [lionbackup-cli permission-group list](./lionbackup-cli_permission-group_list.md)	 - Lists all permission groups of an organization
* [lionbackup-cli permission-group member](./lionbackup-cli_permission-group_member.md)	 - Manages the members of a permission group
* [lionbackup-cli permission-group update](./lionbackup-cli_permission-group_update.md)	 - Updates a permission group

