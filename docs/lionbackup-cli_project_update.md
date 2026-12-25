## lionbackup-cli project update

Updates a project

### Synopsis

Updates a project. An empty --alert-email or --billing-reference removes the value.

```
lionbackup-cli project update [flags]
```

### Examples

```
  Rename the configured project
  $ lionbackup-cli project update --name Office

  Switch the anomaly detection on and remove the billing reference of the project with ID xxx
  $ lionbackup-cli project update --project-id xxx --anomaly-detection --billing-reference ""
```

### Options

```
      --alert-email string               E-mail address that receives the project's alerts
      --anomaly-detection[=true|false]   Whether the backup anomaly detection is on
      --billing-reference string         Reference printed on the invoice (at most 200 characters)
  -h, --help[=true|false]                Help for "lionbackup-cli project update"
      --name string                      Project name (at most 100 characters)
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

