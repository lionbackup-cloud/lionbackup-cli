## lionbackup-cli auth activate-service-account

Authenticates using a service account

### Synopsis

Authenticates to the CLI using the API key of a service account.
Subsequent commands will be authenticated using the service account. Create the service account and its API key in the portal under Developer.
Without --api-key, the key is taken from the environment variable LIONBACKUP_API_KEY or from the credentials file ~/.lionbackup-cli/credentials.json (another path in LIONBACKUP_CREDENTIALS_PATH).

```
lionbackup-cli auth activate-service-account [flags]
```

### Examples

```
  Activate service account authentication with the API key read from a file
  $ lionbackup-cli auth activate-service-account --api-key @./api-key.txt

  Activate service account authentication and type the API key (hidden input on a terminal)
  $ lionbackup-cli auth activate-service-account --api-key -

  Only print an access token for the API key in LIONBACKUP_API_KEY. The access token can be stored in the environment variable LIONBACKUP_ACCESS_TOKEN to be used for all subsequent commands; it is valid for 15 minutes.
  $ lionbackup-cli auth activate-service-account --only-print-access-token
```

### Options

```
      --api-key secret                         Api-Key. Use @<file> to read from a file (example: @./secret.txt), or - to read from stdin (hidden input on a terminal). Literal values are not supported. The key is shown once, when the service account's key is created in the portal
  -h, --help[=true|false]                      Help for "lionbackup-cli auth activate-service-account"
      --only-print-access-token[=true|false]   If this is set to true the credentials are not stored in either the keyring or a file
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

