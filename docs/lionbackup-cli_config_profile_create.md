## lionbackup-cli config profile create

Creates a CLI configuration profile

### Synopsis

Creates a CLI configuration profile based on the currently active profile and sets it as active.
The profile name can be provided via the LIONBACKUP_CLI_PROFILE environment variable or as an argument in this command.
The environment variable takes precedence over the argument.
If you do not want to set the profile as active, use the --no-set flag.
If you want to create the new profile with the initial default configurations, use the --empty flag.
If you want to create the new profile and ignore the error for an already existing profile, use the --ignore-existing flag.

```
lionbackup-cli config profile create PROFILE [flags]
```

### Examples

```
  Create a new configuration profile "my-profile" with the current configuration, setting it as the active profile
  $ lionbackup-cli config profile create my-profile

  Create a new configuration profile "my-profile" with a default initial configuration and don't set it as the active profile
  $ lionbackup-cli config profile create my-profile --empty --no-set
```

### Options

```
      --empty[=true|false]             Create the profile with the initial default configurations
  -h, --help[=true|false]              Help for "lionbackup-cli config profile create"
      --ignore-existing[=true|false]   Suppress the error if the profile exists already. An existing profile will not be modified or overwritten
      --no-set[=true|false]            Do not set the profile as the active profile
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

