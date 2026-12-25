## lionbackup-cli auth logout

Logs the service account out of the lionbackup CLI

### Synopsis

Logs the service account out of the lionbackup CLI: removes its API key and access token from the keyring or the fallback file of the active profile. The key itself stays valid until it is revoked in the portal.

```
lionbackup-cli auth logout [flags]
```

### Examples

```
  Log out of the lionbackup CLI.
  $ lionbackup-cli auth logout
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli auth logout"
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

* [lionbackup-cli auth](./lionbackup-cli_auth.md)	 - Authenticates the lionbackup CLI

