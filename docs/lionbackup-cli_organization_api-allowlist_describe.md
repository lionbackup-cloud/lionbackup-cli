## lionbackup-cli organization api-allowlist describe

Shows the API allowlist of an organization

### Synopsis

Shows the API allowlist of an organization: whether it is enforced, its revision and its networks.
Readable by every organization role except "member" and "partner". While the list is enforced, this request too must come from a listed network.

```
lionbackup-cli organization api-allowlist describe [flags]
```

### Examples

```
  Show the API allowlist of the organization with ID xxx
  $ lionbackup-cli organization api-allowlist describe --organization-id xxx

  Show it in JSON format
  $ lionbackup-cli organization api-allowlist describe --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli organization api-allowlist describe"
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

* [lionbackup-cli organization api-allowlist](./lionbackup-cli_organization_api-allowlist.md)	 - Manages the API allowlist of an organization

