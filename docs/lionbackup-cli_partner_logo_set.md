## lionbackup-cli partner logo set

Sets the partner logo

### Synopsis

Uploads the logo the lionbackup Wizard shows next to the partner's name: a PNG or JPEG file of at most 750 KB.
The portal stores it as a new PNG of at most 512 x 512 pixels, without metadata. Packages already handed out keep their old logo.
The upload records that you hold the rights to the logo, so --confirm-rights is required.

```
lionbackup-cli partner logo set [flags]
```

### Examples

```
  Set the logo of the partner organization with ID xxx from the file logo.png
  $ lionbackup-cli partner logo set --organization-id xxx --file ./logo.png --confirm-rights
```

### Options

```
      --confirm-rights[=true|false]   Confirm that you hold the rights to the logo; required
      --file string                   Path of the logo, a PNG or JPEG file of at most 750 KB
  -h, --help[=true|false]             Help for "lionbackup-cli partner logo set"
      --organization-id string        ID of the partner organization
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

