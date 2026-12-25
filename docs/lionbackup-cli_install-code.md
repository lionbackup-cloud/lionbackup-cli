## lionbackup-cli install-code

Manages installation codes

### Synopsis

Provides functionality for the installation codes of a project.
The lionbackup Wizard redeems an installation code once for a write token, so nobody has to carry the token to the computer.

```
lionbackup-cli install-code [flags]
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli install-code"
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
* [lionbackup-cli install-code create](./lionbackup-cli_install-code_create.md)	 - Creates an installation code
* [lionbackup-cli install-code describe](./lionbackup-cli_install-code_describe.md)	 - Shows details of an installation code
* [lionbackup-cli install-code list](./lionbackup-cli_install-code_list.md)	 - Lists the installation codes of a project
* [lionbackup-cli install-code revoke](./lionbackup-cli_install-code_revoke.md)	 - Revokes an installation code

