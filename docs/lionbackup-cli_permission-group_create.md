## lionbackup-cli permission-group create

Creates a permission group

### Synopsis

Creates an empty permission group in an organization. Add members with "permission-group member add".
Without --bound-project-id the group is org-wide and grants no project role; with it, the group grants its level on that project.
Nobody creates a group above their own role.

```
lionbackup-cli permission-group create [flags]
```

### Examples

```
  Create a group "Office writers" with the level writer on the project with ID yyy in the organization with ID xxx
  $ lionbackup-cli permission-group create --organization-id xxx --name "Office writers" --level writer --bound-project-id yyy

  Create an org-wide group "Auditors" in the organization with ID xxx
  $ lionbackup-cli permission-group create --organization-id xxx --name Auditors --level auditor
```

### Options

```
      --bound-project-id string   ID of a project of the organization to bind the group to. If unset, the group is org-wide
  -h, --help[=true|false]         Help for "lionbackup-cli permission-group create"
      --level string              Project role the group's members hold on the projects it is bound to (one of: [owner, admin, writer, reader, billing, auditor, network])
      --name string               Group name (at most 100 characters)
      --organization-id string    Organization ID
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

