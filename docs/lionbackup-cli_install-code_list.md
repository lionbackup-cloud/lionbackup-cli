## lionbackup-cli install-code list

Lists the installation codes of a project

### Synopsis

Lists the installation codes of a project, newest first and at most 100: open, redeemed, revoked and expired ones alike.
Only the last four characters of each code are shown; the code itself is shown only when it is created. Times are UTC.

```
lionbackup-cli install-code list [flags]
```

### Examples

```
  List the installation codes of the configured project
  $ lionbackup-cli install-code list

  List the installation codes of the project with ID xxx in JSON format
  $ lionbackup-cli install-code list --project-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli install-code list"
      --limit int           Maximum number of entries to list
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

