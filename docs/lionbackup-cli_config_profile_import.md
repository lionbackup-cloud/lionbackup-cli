## lionbackup-cli config profile import

Imports a CLI configuration profile

### Synopsis

Imports a CLI configuration profile.
Custom endpoints in it must belong to the default domain or to the allowed URL domain of the active profile, because they receive your credentials.

```
lionbackup-cli config profile import [flags]
```

### Examples

```
  Import a config with name "PROFILE_NAME" from file "./config.json"
  $ lionbackup-cli config profile import --name PROFILE_NAME --config `@./config.json`

  Import a config with name "PROFILE_NAME" from file "./config.json" and do not set as active
  $ lionbackup-cli config profile import --name PROFILE_NAME --config `@./config.json` --no-set
```

### Options

```
  -c, --config string         File where configuration will be imported from
  -h, --help[=true|false]     Help for "lionbackup-cli config profile import"
      --name string           Profile name
      --no-set[=true|false]   Set the imported profile not as active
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

