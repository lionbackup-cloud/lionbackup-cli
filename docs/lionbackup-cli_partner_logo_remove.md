## lionbackup-cli partner logo remove

Removes the partner logo

### Synopsis

Removes the partner logo. The lionbackup Wizard shows the partner without a logo from the next package on; packages already handed out keep it.
Without a logo, nothing changes.

```
lionbackup-cli partner logo remove [flags]
```

### Examples

```
  Remove the logo of the partner organization with ID xxx
  $ lionbackup-cli partner logo remove --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner logo remove"
      --organization-id string   ID of the partner organization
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

* [lionbackup-cli partner logo](./lionbackup-cli_partner_logo.md)	 - Manages the partner logo

