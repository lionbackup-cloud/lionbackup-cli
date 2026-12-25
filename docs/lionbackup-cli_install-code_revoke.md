## lionbackup-cli install-code revoke

Revokes an installation code

### Synopsis

Revokes an open installation code, so that it can no longer be redeemed. A code that is redeemed, revoked or expired already stays as it is.
A token the code already became keeps working: delete it with "lionbackup-cli token delete".

```
lionbackup-cli install-code revoke CODE_ID [flags]
```

### Examples

```
  Revoke the installation code with ID xxx of the configured project
  $ lionbackup-cli install-code revoke xxx

  Revoke the installation code with ID xxx of the project with ID yyy
  $ lionbackup-cli install-code revoke xxx --project-id yyy
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli install-code revoke"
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

* [lionbackup-cli install-code](./lionbackup-cli_install-code.md)	 - Manages installation codes

