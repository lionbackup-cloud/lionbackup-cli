## lionbackup-cli install-code create

Creates an installation code

### Synopsis

Creates an installation code for a project. The lionbackup Wizard redeems it once for a write token with the limits given here.
The code and the download link of the Wizard, which carries the code, are shown only once, in the answer to this command.
A code a partner's technician created is revoked when that partner's access to the organization ends.

```
lionbackup-cli install-code create [flags]
```

### Examples

```
  Create an installation code for a Windows computer in the configured project
  $ lionbackup-cli install-code create --os windows

  Create an installation code for a Linux server in the project with ID xxx, valid for three days
  $ lionbackup-cli install-code create --project-id xxx --os linux --valid-days 3
```

### Options

```
  -h, --help[=true|false]           Help for "lionbackup-cli install-code create"
      --os string                   Operating system of the computer, case ignored (one of: [Windows, Linux])
      --rate-limit-per-hour int     Uses of the resulting token allowed per hour. If unset, there is no limit
      --rate-limit-per-minute int   Uses of the resulting token allowed per minute. If unset, there is no limit
      --usage-count-limit int       How often the resulting token may be used. If unset, there is no limit
      --valid-days int              Days the code can be redeemed (1 to 7) (default 1)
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

