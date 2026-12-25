## lionbackup-cli organization

Manages organizations

### Synopsis

Manages organizations.
An organization holds the projects, the members and their roles, the partner link and the API allowlist.

```
lionbackup-cli organization [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli organization"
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
* [lionbackup-cli organization api-allowlist](./lionbackup-cli_organization_api-allowlist.md)	 - Manages the API allowlist of an organization
* [lionbackup-cli organization describe](./lionbackup-cli_organization_describe.md)	 - Shows details of an organization
* [lionbackup-cli organization list](./lionbackup-cli_organization_list.md)	 - Lists the organizations
* [lionbackup-cli organization member](./lionbackup-cli_organization_member.md)	 - Manages organization members
* [lionbackup-cli organization partner](./lionbackup-cli_organization_partner.md)	 - Manages the partner of an organization

