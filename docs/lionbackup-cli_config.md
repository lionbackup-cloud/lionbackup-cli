## lionbackup-cli config

Provides functionality for CLI configuration options

### Synopsis

Provides functionality for CLI configuration options.
You can set and unset different configuration options via the "lionbackup-cli config set" and "lionbackup-cli config unset" commands.

Additionally, you can configure the CLI to use different profiles, each with its own configuration.
Additional profiles can be configured via the "LIONBACKUP_CLI_PROFILE" environment variable or using the "lionbackup-cli config profile set PROFILE" and "lionbackup-cli config profile unset" commands.
The environment variable takes precedence over what is set via the commands.

```
lionbackup-cli config [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config"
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
* [lionbackup-cli config list](./lionbackup-cli_config_list.md)	 - Lists the current CLI configuration values
* [lionbackup-cli config profile](./lionbackup-cli_config_profile.md)	 - Manage the CLI configuration profiles
* [lionbackup-cli config set](./lionbackup-cli_config_set.md)	 - Sets CLI configuration options
* [lionbackup-cli config unset](./lionbackup-cli_config_unset.md)	 - Unsets CLI configuration options

