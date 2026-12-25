## lionbackup-cli project backup-allowlist set

Replaces the backup allowlist of a project

### Synopsis

Replaces the whole backup allowlist of a project and its switch in one step: networks not given are removed. Without --enforced the current switch is kept; --enforced=false switches the check off.
While the list is enforced, the project's storage zone takes backups only from a listed network. Mind the computers that back up: a list without their addresses refuses their next backup.
A network is public, given in CIDR notation or as a single address, optionally followed by =DESCRIPTION.
The change is made only on the revision read before (--revision, or the current one); a list changed in the meantime is refused.
The storage zone applies the change, usually within a second. The command waits for that, at most --zone-ready-timeout; with --async it does not wait.

```
lionbackup-cli project backup-allowlist set [flags]
```

### Examples

```
  Allow backups of the configured project only from the office network and a branch address
  $ lionbackup-cli project backup-allowlist set --enforced --network "198.51.100.0/24=Office" --network "203.0.113.7=Branch"

  Switch the check off, keeping the office network on the list
  $ lionbackup-cli project backup-allowlist set --network "198.51.100.0/24=Office" --enforced=false

  Clear the list of the project with ID xxx, only if it is still at revision 4
  $ lionbackup-cli project backup-allowlist set --project-id xxx --enforced=false --revision 4
```

### Options

```
      --enforced[=true|false]         Enforce the list: the storage zone takes backups only from a listed network. If unset, the current switch is kept; --enforced=false switches the check off
  -h, --help[=true|false]             Help for "lionbackup-cli project backup-allowlist set"
      --network stringArray           Network allowed to back up, as CIDR or single address, optionally with =DESCRIPTION (repeatable)
      --revision int                  Revision the change is meant for, as "backup-allowlist describe" shows it. If unset, the current revision is read first
      --zone-ready-timeout duration   How long to wait for the storage zone to apply the list (default 1m0s)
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

* [lionbackup-cli project backup-allowlist](./lionbackup-cli_project_backup-allowlist.md)	 - Manages the backup allowlist of a project

