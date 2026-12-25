## lionbackup-cli project list

Lists the projects of an organization

### Synopsis

Lists the projects of an organization that the service account's owner may see.

```
lionbackup-cli project list [flags]
```

### Examples

```
  List all projects of the organization with ID xxx
  $ lionbackup-cli project list --organization-id xxx

  List up to 10 projects of the organization with ID xxx in JSON format
  $ lionbackup-cli project list --organization-id xxx --limit 10 --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli project list"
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

* [lionbackup-cli project](./lionbackup-cli_project.md)	 - Manages projects

