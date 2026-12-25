## lionbackup-cli permission-group describe

Shows details of a permission group

### Synopsis

Shows details of a permission group: its level, the projects it is bound to and its members.

```
lionbackup-cli permission-group describe GROUP_ID [flags]
```

### Examples

```
  Get the details of the permission group with ID xxx in the organization with ID yyy
  $ lionbackup-cli permission-group describe xxx --organization-id yyy

  Get the details of the permission group with ID xxx in JSON format
  $ lionbackup-cli permission-group describe xxx --organization-id yyy --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli permission-group describe"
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

