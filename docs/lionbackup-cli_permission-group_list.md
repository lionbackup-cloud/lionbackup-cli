## lionbackup-cli permission-group list

Lists all permission groups of an organization

### Synopsis

Lists the permission groups you manage in an organization, ordered by name.
An organization owner or admin sees every group; the owner of a project sees the groups bound only to projects they own.

```
lionbackup-cli permission-group list [flags]
```

### Examples

```
  List all permission groups of the organization with ID xxx
  $ lionbackup-cli permission-group list --organization-id xxx

  List all permission groups of the organization with ID xxx in JSON format
  $ lionbackup-cli permission-group list --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group list"
      --limit int                Maximum number of entries to list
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

