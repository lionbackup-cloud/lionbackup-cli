## lionbackup-cli project describe

Shows details of a project

### Synopsis

Shows details of a project.

```
lionbackup-cli project describe [flags]
```

### Examples

```
  Get the details of the configured project
  $ lionbackup-cli project describe

  Get the details of a project by explicitly providing the project ID
  $ lionbackup-cli project describe xxx
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli project describe"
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

* [lionbackup-cli project](./lionbackup-cli_project.md)	 - Manages projects

