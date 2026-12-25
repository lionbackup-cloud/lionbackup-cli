## lionbackup-cli organization list

Lists the organizations

### Synopsis

Lists the organizations the service account's owner has a role in, with that role.
An organization whose enforced API allowlist does not contain the address of this request is left out.

```
lionbackup-cli organization list [flags]
```

### Examples

```
  List all organizations
  $ lionbackup-cli organization list

  List up to 10 organizations in JSON format
  $ lionbackup-cli organization list --limit 10 --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization list"
      --limit int           Maximum number of entries to list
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

* [lionbackup-cli organization](./lionbackup-cli_organization.md)	 - Manages organizations

