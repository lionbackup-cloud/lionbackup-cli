## lionbackup-cli config list

Lists the current CLI configuration values

### Synopsis

Lists the current CLI configuration values, based on the following sources (in order of precedence):
- Environment variable
  The environment variable is the name of the setting, with underscores ("_") instead of dashes ("-") and the "LIONBACKUP_" prefix.
  Example: you can set the project ID by setting the environment variable LIONBACKUP_PROJECT_ID.
- Configuration set in CLI
  These are set using the "lionbackup-cli config set" command
  Example: you can set the project ID by running "lionbackup-cli config set --project-id xxx"

```
lionbackup-cli config list [flags]
```

### Examples

```
  List your active configuration
  $ lionbackup-cli config list

  List your active configuration in a json format
  $ lionbackup-cli config list --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config list"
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

