## lionbackup-cli partner profile describe

Shows the partner profile

### Synopsis

Shows the display name and the contact the partner's customers see, and whether a logo is set.

```
lionbackup-cli partner profile describe [flags]
```

### Examples

```
  Show the profile of the partner organization with ID xxx
  $ lionbackup-cli partner profile describe --organization-id xxx

  Show the profile in JSON format
  $ lionbackup-cli partner profile describe --organization-id xxx --output-format json
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner profile describe"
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

* [lionbackup-cli partner profile](./lionbackup-cli_partner_profile.md)	 - Manages the partner profile

