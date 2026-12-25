## lionbackup-cli organization api-allowlist

Manages the API allowlist of an organization

### Synopsis

Manages the API allowlist of an organization: while it is enforced, the lionbackup API answers requests for the organization only from the listed networks.
The portal is not restricted by this list and stays reachable to correct it.

```
lionbackup-cli organization api-allowlist [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization api-allowlist"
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
* [lionbackup-cli organization api-allowlist describe](./lionbackup-cli_organization_api-allowlist_describe.md)	 - Shows the API allowlist of an organization
* [lionbackup-cli organization api-allowlist set](./lionbackup-cli_organization_api-allowlist_set.md)	 - Replaces the API allowlist of an organization

