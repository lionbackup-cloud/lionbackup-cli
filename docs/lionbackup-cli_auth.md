## lionbackup-cli auth

Authenticates the lionbackup CLI

### Synopsis

Authenticates in the lionbackup CLI.

```
lionbackup-cli auth [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli auth"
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
* [lionbackup-cli auth activate-service-account](./lionbackup-cli_auth_activate-service-account.md)	 - Authenticates using a service account
* [lionbackup-cli auth get-access-token](./lionbackup-cli_auth_get-access-token.md)	 - Prints a short-lived access token.
* [lionbackup-cli auth logout](./lionbackup-cli_auth_logout.md)	 - Logs the service account out of the lionbackup CLI
* [lionbackup-cli auth whoami](./lionbackup-cli_auth_whoami.md)	 - Shows the authenticated service account

