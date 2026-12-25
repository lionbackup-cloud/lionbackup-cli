## lionbackup-cli project close

Closes a project

### Synopsis

Closes a project, as the portal does: the project's write tokens are revoked at once, so no computer can back up into it any more.
Read tokens keep working while backups remain in their retention. A project cannot be deleted through the API.

```
lionbackup-cli project close [flags]
```

### Examples

```
  Close the configured project
  $ lionbackup-cli project close

  Close the project with ID xxx
  $ lionbackup-cli project close --project-id xxx
```

### Options

```
  -h, --help[=true|false]   Help for "lionbackup-cli project close"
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

