## lionbackup-cli project create

Creates a project

### Synopsis

Creates a project in an organization. The zone, which keeps the project's backups, cannot be changed later, nor can immutable storage.

```
lionbackup-cli project create [flags]
```

### Examples

```
  Create a project "Office" in the zone de01-1 of the organization with ID xxx
  $ lionbackup-cli project create --organization-id xxx --name Office --zone de01-1

  Create a project with immutable storage and a retention of 30 days, alerting it@example.com
  $ lionbackup-cli project create --organization-id xxx --name Office --zone de01-1 --immutable-storage --retention-days 30 --alert-email it@example.com
```

### Options

```
      --alert-email string                         E-mail address that receives the project's alerts
      --anomaly-detection[=true|false]             Switch the backup anomaly detection on from the start
      --auto-delete-after-retention[=true|false]   Delete backups automatically once the retention has ended (default true)
      --billing-reference string                   Reference printed on the invoice, such as a cost center (at most 200 characters)
  -h, --help[=true|false]                          Help for "lionbackup-cli project create"
      --immutable-storage[=true|false]             Store the backups immutably, so that nobody can delete them before the retention ends
      --name string                                Project name (at most 100 characters)
      --organization-id string                     Organization ID
      --retention-days int                         Days the backups are kept with immutable storage. If unset, the platform default is used
      --zone string                                Zone that keeps the backups, by name (such as "de01-1") or ID, see "lionbackup-cli zone list"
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

