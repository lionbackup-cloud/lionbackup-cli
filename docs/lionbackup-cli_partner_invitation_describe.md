## lionbackup-cli partner invitation describe

Shows details of an invitation link

### Synopsis

Shows details of an invitation link of the partner. The code itself is never shown again, only its last four characters.

```
lionbackup-cli partner invitation describe INVITATION_ID [flags]
```

### Examples

```
  Get the details of the invitation with ID yyy of the partner organization with ID xxx
  $ lionbackup-cli partner invitation describe yyy --organization-id xxx
```

### Options

```
  -h, --help[=true|false]        Help for "lionbackup-cli partner invitation describe"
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

* [lionbackup-cli partner invitation](./lionbackup-cli_partner_invitation.md)	 - Manages partner invitation links

