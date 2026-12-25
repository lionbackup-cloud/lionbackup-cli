## lionbackup-cli config profile

Manage the CLI configuration profiles

### Synopsis

Manage the CLI configuration profiles.
The profile to be used can be managed via the "LIONBACKUP_CLI_PROFILE" environment variable or using the "lionbackup-cli config profile set PROFILE" and "lionbackup-cli config profile unset" commands.
The environment variable takes precedence over what is set via the commands.
When no profile is set, the default profile is used.

```
lionbackup-cli config profile [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config profile"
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

* [lionbackup-cli config](./lionbackup-cli_config.md)	 - Provides functionality for CLI configuration options
* [lionbackup-cli config profile create](./lionbackup-cli_config_profile_create.md)	 - Creates a CLI configuration profile
* [lionbackup-cli config profile delete](./lionbackup-cli_config_profile_delete.md)	 - Delete a CLI configuration profile
* [lionbackup-cli config profile export](./lionbackup-cli_config_profile_export.md)	 - Exports a CLI configuration profile
* [lionbackup-cli config profile import](./lionbackup-cli_config_profile_import.md)	 - Imports a CLI configuration profile
* [lionbackup-cli config profile list](./lionbackup-cli_config_profile_list.md)	 - Lists all CLI configuration profiles
* [lionbackup-cli config profile set](./lionbackup-cli_config_profile_set.md)	 - Set a CLI configuration profile
* [lionbackup-cli config profile unset](./lionbackup-cli_config_profile_unset.md)	 - Unset the current active CLI configuration profile

