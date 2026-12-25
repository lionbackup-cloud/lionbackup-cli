## lionbackup-cli install-code describe

Shows details of an installation code

### Synopsis

Shows the state and the last four characters of an installation code, never the code itself. Times are UTC.

```
lionbackup-cli install-code describe CODE_ID [flags]
```

### Examples

```
  Get the details of the installation code with ID xxx of the configured project
  $ lionbackup-cli install-code describe xxx

  Get the details of the installation code with ID xxx of the project with ID yyy in JSON format
  $ lionbackup-cli install-code describe xxx --project-id yyy --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli install-code describe"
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

