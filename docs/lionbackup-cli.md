## lionbackup-cli

Manage lionbackup resources using the command line

### Synopsis

Manage lionbackup organizations, projects, tokens and partner resources using the command line.
To back up a computer, use the lionbackup client or the lionbackup Wizard instead.

```
lionbackup-cli [flags]
```

### Options

```
  -y, --assume-yes[=true|false]   If set, skips all confirmation prompts
      --async[=true|false]        If set, runs the command asynchronously
  -h, --help[=true|false]         Help for "lionbackup-cli"
  -o, --output-format string      Output format, (one of: [json, pretty, none, yaml])
  -p, --project-id string         Project ID
      --verbosity string          Verbosity of the CLI, (one of: [debug, info, warning, error]) (default "info")
  -v, --version[=true|false]      Show "lionbackup-cli" version
```

### SEE ALSO

* [lionbackup-cli auth](./lionbackup-cli_auth.md)	 - Authenticates the lionbackup CLI
* [lionbackup-cli config](./lionbackup-cli_config.md)	 - Provides functionality for CLI configuration options
* [lionbackup-cli curl](./lionbackup-cli_curl.md)	 - Executes an authenticated HTTP request to an endpoint
* [lionbackup-cli install-code](./lionbackup-cli_install-code.md)	 - Manages installation codes
* [lionbackup-cli organization](./lionbackup-cli_organization.md)	 - Manages organizations
* [lionbackup-cli partner](./lionbackup-cli_partner.md)	 - Manages a partner organization
* [lionbackup-cli permission-group](./lionbackup-cli_permission-group.md)	 - Manages permission groups
* [lionbackup-cli project](./lionbackup-cli_project.md)	 - Manages projects
* [lionbackup-cli token](./lionbackup-cli_token.md)	 - Manages backup tokens
* [lionbackup-cli zone](./lionbackup-cli_zone.md)	 - Provides information about zones

