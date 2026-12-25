## lionbackup-cli config profile unset

Unset the current active CLI configuration profile

### Synopsis

Unset the current active CLI configuration profile.
When no profile is set, the default profile will be used.

```
lionbackup-cli config profile unset [flags]
```

### Examples

```
  Unset the currently active configuration profile. The default profile will be used.
  $ lionbackup-cli config profile unset
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli config profile unset"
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

