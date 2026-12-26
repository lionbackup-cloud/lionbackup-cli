## lionbackup-cli config set

Sets CLI configuration options

### Synopsis

Sets CLI configuration options.
Every flag given to this command is saved in the active profile, --assume-yes included. Values from environment variables are not.
All of the configuration options can be set using an environment variable, which takes precedence over what is configured using this command.
The environment variable is the name of the flag, with underscores ("_") instead of dashes ("-") and the "LIONBACKUP_" prefix.
Example: to set the project ID you can set the environment variable LIONBACKUP_PROJECT_ID.

```
lionbackup-cli config set [flags]
```

### Examples

```
  Set a project ID in your active configuration. This project ID will be used by every command (unless overridden by the "LIONBACKUP_PROJECT_ID" environment variable)
  $ lionbackup-cli config set --project-id xxx

  Use the API and the token endpoint of another environment in the active configuration profile
  $ lionbackup-cli config set --api-custom-endpoint https://api.dev.lionbackup.cloud/api/v1 --token-custom-endpoint https://authentik.dev.lionbackup.cloud/application/o/token/
```

### Options

```
      --allowed-url-domain string      Domain name, used for the verification of the custom endpoints and of the URLs given to the "lionbackup-cli curl" command
      --api-custom-endpoint string     lionbackup API base URL, used in calls to this API (default https://api.lionbackup.cloud/api/v1)
  -h, --help[=true|false]              Help for "lionbackup-cli config set"
      --token-custom-endpoint string   Custom token endpoint, which is used to exchange the service account's API key for access tokens (default https://authentik.prod.lionbackup.cloud/application/o/token/)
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

