## lionbackup-cli config profile set

Set a CLI configuration profile

### Synopsis

Set a CLI configuration profile as the active profile.
The profile to be used can be managed via the LIONBACKUP_CLI_PROFILE environment variable or using the "lionbackup-cli config profile set PROFILE" and "lionbackup-cli config profile unset" commands.
The environment variable takes precedence over what is set via the commands.
When no profile is set, the default profile is used.

```
lionbackup-cli config profile set PROFILE [flags]
```

### Examples

```
  Set the configuration profile "my-profile" as the active profile
  $ lionbackup-cli config profile set my-profile
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config profile set"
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

* [lionbackup-cli config profile](./lionbackup-cli_config_profile.md)	 - Manage the CLI configuration profiles

