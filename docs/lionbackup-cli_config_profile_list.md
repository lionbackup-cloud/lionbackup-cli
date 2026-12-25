## lionbackup-cli config profile list

Lists all CLI configuration profiles

### Synopsis

Lists all CLI configuration profiles.

```
lionbackup-cli config profile list [flags]
```

### Examples

```
  List the configuration profiles
  $ lionbackup-cli config profile list

  List the configuration profiles in a json format
  $ lionbackup-cli config profile list --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config profile list"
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

